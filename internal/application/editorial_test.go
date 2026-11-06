package application_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"feedbacko/internal/adapters/memory"
	"feedbacko/internal/application"
	"feedbacko/internal/domain"
	"feedbacko/internal/identity"
)

func newEditorial() *application.Editorial {
	return application.NewEditorial(memory.NewEditorialRepository(), memory.NewEditorialRepository(), application.NewMedia(memory.NewBlobStore(), identity.New("uma-chave-de-teste-com-mais-de-32-caracteres", memory.NewIdentityRepository())))
}

type testUpload struct {
	ContentType string
	Data        []byte
}

func testMedia(store *memory.BlobStore) *application.Media {
	return application.NewMedia(store, identity.New("uma-chave-de-teste-com-mais-de-32-caracteres", memory.NewIdentityRepository()))
}

func stageMedia(t *testing.T, store *memory.BlobStore, tenantID string, files []testUpload) []application.UploadedMedia {
	t.Helper()
	intents := make([]application.UploadIntent, len(files))
	for index, file := range files {
		intents[index] = application.UploadIntent{ContentType: file.ContentType, Size: int64(len(file.Data))}
	}
	uploads, err := testMedia(store).PrepareUploads(context.Background(), tenantID, intents)
	if err != nil {
		t.Fatal(err)
	}
	images := make([]application.UploadedMedia, len(files))
	for index, upload := range uploads {
		if err := store.Put(context.Background(), upload.TemporaryKey, upload.ContentType, files[index].Data); err != nil {
			t.Fatal(err)
		}
		images[index] = application.UploadedMedia{TemporaryKey: upload.TemporaryKey, Ticket: upload.Ticket, ContentType: upload.ContentType, Size: upload.Size}
	}
	return images
}

func pieces(images []application.UploadedMedia) []application.NewPiece {
	result := make([]application.NewPiece, len(images))
	for index, image := range images {
		result[index] = application.NewPiece{Upload: image}
	}
	return result
}

func TestPostBelongsToClient(t *testing.T) {
	store := memory.NewBlobStore()
	editorial := application.NewEditorial(memory.NewEditorialRepository(), memory.NewEditorialRepository(), application.NewMedia(store, identity.New("uma-chave-de-teste-com-mais-de-32-caracteres", memory.NewIdentityRepository())))
	tenantID := "00000000-0000-4000-8000-000000000001"
	images := stageMedia(t, store, tenantID, []testUpload{{ContentType: "image/png", Data: []byte("imagem")}})
	post, err := editorial.CreatePost(context.Background(), tenantID, application.NewPost{ClientID: "cli_cafe", Title: "Post avulso", CategoryID: "cat_estatico", DeliveryAt: time.Now().AddDate(0, 0, 2), Pieces: pieces(images)})
	if err != nil {
		t.Fatal(err)
	}
	if post.ClientID != "cli_cafe" {
		t.Fatal("post deve pertencer ao cliente informado")
	}
}

func TestPostCannotUseClientFromAnotherTenant(t *testing.T) {
	_, err := newEditorial().CreatePost(context.Background(), "outro_tenant", application.NewPost{ClientID: "cli_casa", Title: "Relação inválida", CategoryID: "cat_estatico", DeliveryAt: time.Now().AddDate(0, 0, 2), Pieces: []application.NewPiece{{}}})
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatal("post atravessou o isolamento de tenant")
	}
}

func TestClientSummaryCountsOnlyItsPosts(t *testing.T) {
	client, err := newEditorial().Client(context.Background(), "00000000-0000-4000-8000-000000000001", "cli_cafe")
	if err != nil {
		t.Fatal(err)
	}
	if client.PostCount != 1 {
		t.Fatalf("quantidade de posts incorreta: %d", client.PostCount)
	}
}

func TestPostFiltersCreationAndDeliveryIndependently(t *testing.T) {
	editorial, now := newEditorial(), time.Now().UTC()
	deliveryFrom := now.AddDate(0, 0, 4)
	posts, err := editorial.Posts(context.Background(), "00000000-0000-4000-8000-000000000001", domain.PostFilter{DeliveryFrom: &deliveryFrom})
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 1 || posts[0].ID != "pos_03" {
		t.Fatalf("filtro de entrega incorreto: %#v", posts)
	}
	createdFrom := now.Add(-time.Hour)
	posts, err = editorial.Posts(context.Background(), "00000000-0000-4000-8000-000000000001", domain.PostFilter{CreatedFrom: &createdFrom})
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 1 || posts[0].ID != "pos_01" {
		t.Fatalf("filtro de criação incorreto: %#v", posts)
	}
}

func TestReviewDecisionDerivesPostStatus(t *testing.T) {
	editorial := newEditorial()
	review, err := editorial.Decide(context.Background(), "revisao-teste-casa", "pos_02_peca_1", "aprovado")
	if err != nil {
		t.Fatal(err)
	}
	if review.Status != "aprovado" {
		t.Fatalf("status derivado incorreto: %s", review.Status)
	}
}

func TestApprovingOnePieceApprovesTheWholePost(t *testing.T) {
	editorial := newEditorial()
	review, err := editorial.Decide(context.Background(), "revisao-teste-cafe", "pos_01_peca_1", "aprovado")
	if err != nil {
		t.Fatal(err)
	}
	if review.Status != "aprovado" {
		t.Fatalf("aprovar deve concluir o post, recebeu status %q", review.Status)
	}
	for _, piece := range review.Pieces {
		if piece.Decision != "aprovado" {
			t.Fatalf("a peça %s permaneceu com decisão %q", piece.ID, piece.Decision)
		}
	}
}

func TestApprovalCannotBeReversed(t *testing.T) {
	editorial := newEditorial()
	if _, err := editorial.Decide(context.Background(), "revisao-teste-casa", "pos_02_peca_1", "aprovado"); err != nil {
		t.Fatal(err)
	}
	if _, err := editorial.Decide(context.Background(), "revisao-teste-casa", "pos_02_peca_1", "ajustes"); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("esperava bloqueio ao reverter aprovação, recebeu %v", err)
	}
	review, err := editorial.Review(context.Background(), "revisao-teste-casa")
	if err != nil {
		t.Fatal(err)
	}
	if review.Status != "aprovado" || review.Pieces[0].Decision != "aprovado" {
		t.Fatalf("a aprovação foi alterada: status=%q decisão=%q", review.Status, review.Pieces[0].Decision)
	}
}

func TestCreatePostStoresUploadedMediaAsOrderedPieces(t *testing.T) {
	store := memory.NewBlobStore()
	editorial := application.NewEditorial(memory.NewEditorialRepository(), memory.NewEditorialRepository(), application.NewMedia(store, identity.New("uma-chave-de-teste-com-mais-de-32-caracteres", memory.NewIdentityRepository())))
	tenantID := "00000000-0000-4000-8000-000000000001"
	images := stageMedia(t, store, tenantID, []testUpload{
		{ContentType: "image/png", Data: []byte("primeira")},
		{ContentType: "image/webp", Data: []byte("segunda")},
	})
	post, err := editorial.CreatePost(context.Background(), "00000000-0000-4000-8000-000000000001", application.NewPost{
		ClientID: "cli_cafe", Title: "Carrossel enviado", CategoryID: "cat_carrossel", DeliveryAt: time.Now().AddDate(0, 0, 2),
		Pieces: pieces(images),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(post.Pieces) != 2 || post.Pieces[0].Position != 1 || post.Pieces[1].Position != 2 {
		t.Fatalf("peças fora de ordem: %#v", post.Pieces)
	}
	image, err := store.Get(context.Background(), post.Pieces[1].ObjectKey)
	if err != nil || string(image.Data) != "segunda" || image.ContentType != "image/webp" {
		t.Fatalf("imagem não armazenada: %#v %v", image, err)
	}
	if _, err := store.Get(context.Background(), images[0].TemporaryKey); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal("o objeto temporário deveria ser removido depois da finalização")
	}
}

func TestPrepareUploadsRejectsUnsupportedContentType(t *testing.T) {
	_, err := testMedia(memory.NewBlobStore()).PrepareUploads(context.Background(), "00000000-0000-4000-8000-000000000001", []application.UploadIntent{{ContentType: "image/svg+xml", Size: 100}})
	if !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("tipo de arquivo inseguro foi aceito: %v", err)
	}
}

func TestVideoCanBeUploadedAsDeliveryMedia(t *testing.T) {
	repository := memory.NewEditorialRepository()
	store := memory.NewBlobStore()
	editorial := application.NewEditorial(repository, repository, application.NewMedia(store, identity.New("uma-chave-de-teste-com-mais-de-32-caracteres", memory.NewIdentityRepository())))
	tenantID := "00000000-0000-4000-8000-000000000001"
	uploads := stageMedia(t, store, tenantID, []testUpload{{ContentType: "video/mp4", Data: []byte("video")}})
	post, err := editorial.CreatePost(context.Background(), tenantID, application.NewPost{
		ClientID: "cli_cafe", CategoryID: "cat_reels", Title: "Filme da campanha", DeliveryAt: time.Now().AddDate(0, 0, 2), Pieces: pieces(uploads),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(post.Pieces) != 1 || post.Pieces[0].MediaType != "video/mp4" || !strings.HasSuffix(post.Pieces[0].ObjectKey, ".mp4") {
		t.Fatalf("vídeo não foi persistido como mídia: %#v", post.Pieces)
	}
}

func TestVideoLargerThanLimitIsRejected(t *testing.T) {
	_, err := testMedia(memory.NewBlobStore()).PrepareUploads(context.Background(), "00000000-0000-4000-8000-000000000001", []application.UploadIntent{{ContentType: "video/mp4", Size: 500<<20 + 1}})
	if !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("vídeo acima do limite foi aceito: %v", err)
	}
}

func TestTenantCanCreateAndListCategory(t *testing.T) {
	repository := memory.NewEditorialRepository()
	categories := application.NewCategories(repository)
	tenantID := "00000000-0000-4000-8000-000000000001"
	created, err := categories.Create(context.Background(), tenantID, "Ensaio fotográfico")
	if err != nil {
		t.Fatal(err)
	}
	listed, err := categories.List(context.Background(), tenantID)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, category := range listed {
		found = found || category.ID == created.ID
	}
	if !found {
		t.Fatal("categoria criada não apareceu na listagem")
	}
	if _, err := categories.Create(context.Background(), tenantID, "ENSAIO FOTOGRÁFICO"); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("categoria duplicada deveria ser recusada: %v", err)
	}
}

func TestCreatePostRejectsTemporaryObjectFromAnotherTenant(t *testing.T) {
	store := memory.NewBlobStore()
	tickets := identity.New("uma-chave-de-teste-com-mais-de-32-caracteres", memory.NewIdentityRepository())
	editorial := application.NewEditorial(memory.NewEditorialRepository(), memory.NewEditorialRepository(), application.NewMedia(store, tickets))
	key := "upload--outro-tenant--arquivo.png"
	if err := store.Put(context.Background(), key, "image/png", []byte("imagem")); err != nil {
		t.Fatal(err)
	}
	ticket, err := tickets.IssueUploadTicket(application.UploadGrant{TenantID: "outro-tenant", TemporaryKey: key, ContentType: "image/png", Size: 6, ExpiresAt: time.Now().Add(time.Minute)})
	if err != nil {
		t.Fatal(err)
	}
	_, err = editorial.CreatePost(context.Background(), "00000000-0000-4000-8000-000000000001", application.NewPost{
		ClientID: "cli_cafe", Title: "Post inválido", CategoryID: "cat_carrossel", DeliveryAt: time.Now().AddDate(0, 0, 2),
		Pieces: []application.NewPiece{{Upload: application.UploadedMedia{TemporaryKey: key, Ticket: ticket, ContentType: "image/png", Size: 6}}},
	})
	if !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("objeto de outro tenant foi aceito: %v", err)
	}
}

func TestCreatePostChecksUploadedObjectMetadata(t *testing.T) {
	store := memory.NewBlobStore()
	editorial := application.NewEditorial(memory.NewEditorialRepository(), memory.NewEditorialRepository(), application.NewMedia(store, identity.New("uma-chave-de-teste-com-mais-de-32-caracteres", memory.NewIdentityRepository())))
	tenantID := "00000000-0000-4000-8000-000000000001"
	images := stageMedia(t, store, tenantID, []testUpload{{ContentType: "image/png", Data: []byte("imagem")}})
	images[0].Size++
	_, err := editorial.CreatePost(context.Background(), tenantID, application.NewPost{
		ClientID: "cli_cafe", Title: "Metadados inválidos", CategoryID: "cat_carrossel", DeliveryAt: time.Now().AddDate(0, 0, 2), Pieces: pieces(images),
	})
	if !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("metadados divergentes foram aceitos: %v", err)
	}
}

func TestDesignerRepliesAndResolvesReviewComment(t *testing.T) {
	editorial := newEditorial()
	review, err := editorial.AddComment(context.Background(), "revisao-teste-casa", "pos_02_peca_1", "Carla", "cliente", "", "", "Aumentar o título")
	if err != nil {
		t.Fatal(err)
	}
	original := review.Pieces[0].Comments[0]
	review, err = editorial.AddComment(context.Background(), "revisao-teste-casa", "pos_02_peca_1", "Marina", "designer", "00000000-0000-4000-8000-000000000001", original.ID, "Ajuste realizado")
	if err != nil {
		t.Fatal(err)
	}
	if got := review.Pieces[0].Comments[1]; got.ParentID != original.ID || got.AuthorRole != "designer" {
		t.Fatalf("resposta incorreta: %#v", got)
	}
	review, err = editorial.ResolveComment(context.Background(), "00000000-0000-4000-8000-000000000001", "revisao-teste-casa", "pos_02_peca_1", original.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	if !review.Pieces[0].Comments[0].Resolved {
		t.Fatal("comentário deveria estar resolvido")
	}
}

func TestPostsCanBeFilteredByStatus(t *testing.T) {
	posts, err := newEditorial().Posts(context.Background(), "00000000-0000-4000-8000-000000000001", domain.PostFilter{Status: "ajustes"})
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 1 || posts[0].Status != "ajustes" {
		t.Fatalf("filtro por status incorreto: %#v", posts)
	}
}

func TestDraftCanBeCreatedWithoutPiecesAndIsNotPublic(t *testing.T) {
	editorial := newEditorial()
	post, err := editorial.CreatePost(context.Background(), "00000000-0000-4000-8000-000000000001", application.NewPost{
		ClientID: "cli_cafe", Title: "Ideia em andamento", Description: "Contexto do post", CategoryID: "cat_carrossel", DeliveryAt: time.Now().AddDate(0, 0, 3),
	})
	if err != nil {
		t.Fatal(err)
	}
	if post.Status != "rascunho" || post.ReviewPath != "" || len(post.Pieces) != 0 || post.Description != "Contexto do post" {
		t.Fatalf("rascunho criado incorretamente: %#v", post)
	}
	newDelivery := time.Now().UTC().AddDate(0, 0, 5)
	post, err = editorial.UpdateDraft(context.Background(), post.TenantID, post.ID, application.DraftDetails{Title: "Ideia editada", Description: "Novo contexto", CategoryID: "cat_reels", DeliveryAt: newDelivery})
	if err != nil || post.Title != "Ideia editada" || post.Description != "Novo contexto" || post.CategoryID != "cat_reels" || !post.DeliveryAt.Equal(newDelivery) {
		t.Fatalf("dados do rascunho não foram editados: %#v %v", post, err)
	}
	if _, err = editorial.PublishReview(context.Background(), post.TenantID, post.ID); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("rascunho vazio deveria permanecer privado: %v", err)
	}
	if _, err = editorial.Review(context.Background(), ""); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("rascunho foi exposto publicamente: %v", err)
	}
}

func TestDesignerManagesDraftPiecesAndPublishesReview(t *testing.T) {
	store := memory.NewBlobStore()
	repository := memory.NewEditorialRepository()
	editorial := application.NewEditorial(repository, repository, application.NewMedia(store, identity.New("uma-chave-de-teste-com-mais-de-32-caracteres", memory.NewIdentityRepository())))
	tenantID := "00000000-0000-4000-8000-000000000001"
	post, err := editorial.CreatePost(context.Background(), tenantID, application.NewPost{ClientID: "cli_cafe", Title: "Carrossel mutável", CategoryID: "cat_carrossel", DeliveryAt: time.Now().AddDate(0, 0, 2)})
	if err != nil {
		t.Fatal(err)
	}
	firstUpload := stageMedia(t, store, tenantID, []testUpload{{ContentType: "image/png", Data: []byte("primeira")}})[0]
	post, err = editorial.AddDraftPieces(context.Background(), tenantID, post.ID, []application.NewPiece{{Upload: firstUpload, Description: "Abertura"}})
	if err != nil || len(post.Pieces) != 1 || post.Pieces[0].Description != "Abertura" {
		t.Fatalf("peça não adicionada: %#v %v", post, err)
	}
	oldKey := post.Pieces[0].ObjectKey
	replacement := stageMedia(t, store, tenantID, []testUpload{{ContentType: "image/webp", Data: []byte("nova")}})[0]
	post, err = editorial.UpdateDraftPiece(context.Background(), tenantID, post.ID, post.Pieces[0].ID, "Descrição atualizada", &replacement)
	if err != nil || post.Pieces[0].Description != "Descrição atualizada" || post.Pieces[0].ObjectKey == oldKey {
		t.Fatalf("peça não substituída: %#v %v", post, err)
	}
	if _, err = store.Get(context.Background(), oldKey); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal("arquivo substituído deveria ter sido removido")
	}
	post, err = editorial.PublishReview(context.Background(), tenantID, post.ID)
	if err != nil || post.Status != "em_revisao" || post.ReviewPath != "" {
		t.Fatalf("revisão não publicada: %#v %v", post, err)
	}
	areaPath, err := editorial.ShareClient(context.Background(), tenantID, "cli_cafe")
	if err != nil {
		t.Fatal(err)
	}
	review, err := editorial.ReviewInClientArea(context.Background(), strings.TrimPrefix(areaPath, "/cliente/"), post.ID)
	if err != nil || review.Description != post.Description || review.Pieces[0].Description != "Descrição atualizada" {
		t.Fatalf("descrições não chegaram à revisão: %#v %v", review, err)
	}
	if _, err = editorial.RemoveDraftPiece(context.Background(), tenantID, post.ID, post.Pieces[0].ID); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("post publicado ainda pôde ser alterado: %v", err)
	}
}

func TestClientAreaOnlyShowsPostsReleasedForReview(t *testing.T) {
	repository := memory.NewEditorialRepository()
	store := memory.NewBlobStore()
	editorial := application.NewEditorial(repository, repository, application.NewMedia(store, identity.New("uma-chave-de-teste-com-mais-de-32-caracteres", memory.NewIdentityRepository())))
	tenantID := "00000000-0000-4000-8000-000000000001"
	path, err := editorial.ShareClient(context.Background(), tenantID, "cli_cafe")
	if err != nil {
		t.Fatal(err)
	}
	secondPath, err := editorial.ShareClient(context.Background(), tenantID, "cli_cafe")
	if err != nil || path != secondPath {
		t.Fatalf("o link da área deveria ser estável: %q %q %v", path, secondPath, err)
	}
	token := strings.TrimPrefix(path, "/cliente/")
	area, err := editorial.ClientArea(context.Background(), token)
	if err != nil || len(area.Posts) != 1 || area.Posts[0].Status == "rascunho" {
		t.Fatalf("área inicial incorreta: %#v %v", area, err)
	}
	draft, err := editorial.CreatePost(context.Background(), tenantID, application.NewPost{ClientID: "cli_cafe", Title: "Post privado", CategoryID: "cat_carrossel", DeliveryAt: time.Now().AddDate(0, 0, 2)})
	if err != nil {
		t.Fatal(err)
	}
	area, err = editorial.ClientArea(context.Background(), token)
	if err != nil || len(area.Posts) != 1 {
		t.Fatalf("rascunho apareceu na área pública: %#v %v", area, err)
	}
	upload := stageMedia(t, store, tenantID, []testUpload{{ContentType: "image/png", Data: []byte("imagem")}})[0]
	if _, err = editorial.AddDraftPieces(context.Background(), tenantID, draft.ID, []application.NewPiece{{Upload: upload}}); err != nil {
		t.Fatal(err)
	}
	if _, err = editorial.PublishReview(context.Background(), tenantID, draft.ID); err != nil {
		t.Fatal(err)
	}
	area, err = editorial.ClientArea(context.Background(), token)
	if err != nil || len(area.Posts) != 2 {
		t.Fatalf("post publicado não apareceu na área: %#v %v", area, err)
	}
}

func TestDesignerCanRemovePieceFromDraft(t *testing.T) {
	store := memory.NewBlobStore()
	editorial := application.NewEditorial(memory.NewEditorialRepository(), memory.NewEditorialRepository(), application.NewMedia(store, identity.New("uma-chave-de-teste-com-mais-de-32-caracteres", memory.NewIdentityRepository())))
	tenantID := "00000000-0000-4000-8000-000000000001"
	uploads := stageMedia(t, store, tenantID, []testUpload{{ContentType: "image/png", Data: []byte("uma")}, {ContentType: "image/png", Data: []byte("duas")}})
	post, err := editorial.CreatePost(context.Background(), tenantID, application.NewPost{ClientID: "cli_cafe", Title: "Rascunho", CategoryID: "cat_carrossel", DeliveryAt: time.Now(), Pieces: pieces(uploads)})
	if err != nil {
		t.Fatal(err)
	}
	removedKey := post.Pieces[0].ObjectKey
	post, err = editorial.RemoveDraftPiece(context.Background(), tenantID, post.ID, post.Pieces[0].ID)
	if err != nil || len(post.Pieces) != 1 || post.Pieces[0].Position != 1 {
		t.Fatalf("peça não removida ou ordem inválida: %#v %v", post, err)
	}
	if _, err = store.Get(context.Background(), removedKey); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal("arquivo removido deveria ter sido apagado")
	}
}

func TestDesignerCanAddMultipleDraftPiecesAtOnce(t *testing.T) {
	store := memory.NewBlobStore()
	editorial := application.NewEditorial(memory.NewEditorialRepository(), memory.NewEditorialRepository(), application.NewMedia(store, identity.New("uma-chave-de-teste-com-mais-de-32-caracteres", memory.NewIdentityRepository())))
	tenantID := "00000000-0000-4000-8000-000000000001"
	post, err := editorial.CreatePost(context.Background(), tenantID, application.NewPost{ClientID: "cli_cafe", Title: "Lote de peças", CategoryID: "cat_carrossel", DeliveryAt: time.Now().AddDate(0, 0, 2)})
	if err != nil {
		t.Fatal(err)
	}
	uploads := stageMedia(t, store, tenantID, []testUpload{{ContentType: "image/png", Data: []byte("uma")}, {ContentType: "image/webp", Data: []byte("duas")}})
	post, err = editorial.AddDraftPieces(context.Background(), tenantID, post.ID, []application.NewPiece{{Upload: uploads[0]}, {Upload: uploads[1]}})
	if err != nil || len(post.Pieces) != 2 || post.Pieces[0].Position != 1 || post.Pieces[1].Position != 2 {
		t.Fatalf("lote de peças incorreto: %#v %v", post.Pieces, err)
	}
}

func TestDashboardViewsUseSemanticQueuesAndNearestDeliveryOrder(t *testing.T) {
	editorial := newEditorial()
	tenantID := "00000000-0000-4000-8000-000000000001"
	checks := []struct {
		view string
		ids  []string
	}{
		{view: "needs_action", ids: []string{"pos_02"}},
		{view: "waiting_client", ids: []string{"pos_01"}},
		{view: "overdue", ids: []string{"pos_02"}},
		{view: "approved", ids: []string{"pos_03"}},
	}
	for _, check := range checks {
		posts, err := editorial.Posts(context.Background(), tenantID, domain.PostFilter{View: check.view})
		if err != nil || len(posts) != len(check.ids) {
			t.Fatalf("view %s incorreta: %#v %v", check.view, posts, err)
		}
		for index, id := range check.ids {
			if posts[index].ID != id {
				t.Fatalf("view %s retornou %q na posição %d", check.view, posts[index].ID, index)
			}
		}
	}
	posts, err := editorial.Posts(context.Background(), tenantID, domain.PostFilter{View: "upcoming"})
	if err != nil || len(posts) != 1 || posts[0].ID != "pos_01" {
		t.Fatalf("próximas entregas fora da ordem: %#v %v", posts, err)
	}
}

func TestWithdrawingReviewHidesDraftAndAllowsNewSubmission(t *testing.T) {
	editorial := newEditorial()
	tenantID := "00000000-0000-4000-8000-000000000001"
	areaPath, err := editorial.ShareClient(context.Background(), tenantID, "cli_cafe")
	if err != nil {
		t.Fatal(err)
	}
	areaToken := strings.TrimPrefix(areaPath, "/cliente/")
	post, err := editorial.Post(context.Background(), tenantID, "pos_01")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = editorial.WithdrawReview(context.Background(), tenantID, post.ID); err != nil {
		t.Fatal(err)
	}
	withdrawn, err := editorial.Post(context.Background(), tenantID, post.ID)
	if err != nil || withdrawn.Status != "rascunho" || withdrawn.ReviewPath != "" {
		t.Fatalf("retirada não devolveu o rascunho: %#v %v", withdrawn, err)
	}
	area, err := editorial.ClientArea(context.Background(), areaToken)
	if err != nil || len(area.Posts) != 0 {
		t.Fatalf("rascunho retirado continuou visível na área: %#v %v", area, err)
	}
	resubmitted, err := editorial.PublishReview(context.Background(), tenantID, post.ID)
	if err != nil || resubmitted.Status != "em_revisao" || resubmitted.ReviewPath != "" {
		t.Fatalf("novo envio não voltou para a área: %#v %v", resubmitted, err)
	}
	area, err = editorial.ClientArea(context.Background(), areaToken)
	if err != nil || len(area.Posts) != 1 {
		t.Fatalf("novo envio não apareceu na área: %#v %v", area, err)
	}
}

func TestApprovedReviewRejectsCommentsAndNewDecisions(t *testing.T) {
	editorial := newEditorial()
	if _, err := editorial.Decide(context.Background(), "revisao-teste-cafe", "pos_01_peca_1", "aprovado"); err != nil {
		t.Fatal(err)
	}
	if _, err := editorial.AddComment(context.Background(), "revisao-teste-cafe", "pos_01_peca_1", "Cliente", "cliente", "", "", "Novo comentário"); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("comentário após aprovação foi aceito: %v", err)
	}
	if _, err := editorial.Decide(context.Background(), "revisao-teste-cafe", "pos_01_peca_1", "aprovado"); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("nova decisão após aprovação foi aceita: %v", err)
	}
}
