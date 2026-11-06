package postgres_test

import (
	"context"
	"os"
	"testing"
	"time"

	"feedbacko/internal/adapters/postgres"
	"feedbacko/internal/domain"
	"github.com/google/uuid"
)

func TestCategoriesAndVideoMediaRoundTrip(t *testing.T) {
	if os.Getenv("POSTGRES_INTEGRATION") != "1" {
		t.Skip("defina POSTGRES_INTEGRATION=1 para testar o PostgreSQL local")
	}
	ctx := context.Background()
	pool, err := postgres.Open(ctx, "postgres://feedbacko:feedbacko@localhost:5432/feedbacko?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	tenantID, clientID, categoryID, postID, pieceID := uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString()
	if _, err := pool.Exec(ctx, `INSERT INTO tenants (id,name,slug) VALUES ($1,'Teste de integração',$2)`, tenantID, "integration-"+tenantID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM tenants WHERE id=$1`, tenantID) })

	categories := postgres.NewCategoryRepository(pool)
	category := domain.Category{ID: categoryID, TenantID: tenantID, Name: "Vídeo institucional", CreatedAt: time.Now().UTC()}
	if err := categories.SaveCategory(ctx, category); err != nil {
		t.Fatal(err)
	}
	editorial := postgres.NewEditorialRepository(pool)
	client := domain.Client{ID: clientID, TenantID: tenantID, Name: "Cliente", CreatedAt: time.Now().UTC()}
	if err := editorial.SaveClient(ctx, client); err != nil {
		t.Fatal(err)
	}
	post := domain.Post{
		ID: postID, TenantID: tenantID, ClientID: clientID, ClientName: client.Name, CategoryID: categoryID, CategoryName: category.Name,
		Title: "Filme", Status: "rascunho", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(), DeliveryAt: time.Now().UTC().AddDate(0, 0, 2),
		Pieces: []domain.Piece{{ID: pieceID, Position: 1, ObjectKey: "filme.mp4", MediaType: "video/mp4", MediaPath: "/api/arquivos/filme.mp4", Decision: "pendente"}},
	}
	if err := editorial.SavePost(ctx, post); err != nil {
		t.Fatal(err)
	}
	stored, err := editorial.Post(ctx, tenantID, postID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.CategoryName != category.Name || len(stored.Pieces) != 1 || stored.Pieces[0].MediaType != "video/mp4" {
		t.Fatalf("round-trip incorreto: %#v", stored)
	}
	filtered, err := editorial.Posts(ctx, tenantID, domain.PostFilter{CategoryID: categoryID})
	if err != nil || len(filtered) != 1 {
		t.Fatalf("filtro por categoria incorreto: %#v %v", filtered, err)
	}
	client.Name = "Cliente atualizado"
	client.Contact = "Novo contato"
	if err := editorial.UpdateClient(ctx, client); err != nil {
		t.Fatal(err)
	}
	stored, err = editorial.Post(ctx, tenantID, postID)
	if err != nil || stored.ClientName != client.Name {
		t.Fatalf("cliente atualizado não apareceu no post: %#v %v", stored, err)
	}
	keys, err := editorial.DeletePost(ctx, tenantID, postID)
	if err != nil || len(keys) != 1 || keys[0] != "filme.mp4" {
		t.Fatalf("exclusão do post não retornou seus objetos: %#v %v", keys, err)
	}
	if _, err := editorial.Post(ctx, tenantID, postID); err != domain.ErrNotFound {
		t.Fatalf("post continuou disponível após exclusão: %v", err)
	}
	if _, err := editorial.DeleteClient(ctx, tenantID, clientID); err != nil {
		t.Fatal(err)
	}
	if _, err := editorial.Client(ctx, tenantID, clientID); err != domain.ErrNotFound {
		t.Fatalf("cliente continuou disponível após exclusão: %v", err)
	}
}
