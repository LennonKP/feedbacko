package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"feedbacko/internal/application"
	"feedbacko/internal/collaboration"
	"feedbacko/internal/domain"
)

func (h *Handler) listPosts(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	clientID, categoryID := query.Get("clientId"), query.Get("categoryId")
	if clientID == "" {
		clientID = query.Get("clienteId")
	}
	if categoryID == "" {
		categoryID = query.Get("categoriaId")
	}
	filter := domain.PostFilter{View: query.Get("view"), ClientID: clientID, CategoryID: categoryID, Status: query.Get("status")}
	var err error
	createdFrom, createdTo := query.Get("createdFrom"), query.Get("createdTo")
	deliveryFrom, deliveryTo := query.Get("deliveryFrom"), query.Get("deliveryTo")
	if createdFrom == "" {
		createdFrom = query.Get("criacaoDe")
	}
	if createdTo == "" {
		createdTo = query.Get("criacaoAte")
	}
	if deliveryFrom == "" {
		deliveryFrom = query.Get("entregaDe")
	}
	if deliveryTo == "" {
		deliveryTo = query.Get("entregaAte")
	}
	if filter.CreatedFrom, err = parseDate(createdFrom); err != nil {
		badDate(w)
		return
	}
	if filter.CreatedTo, err = parseDate(createdTo); err != nil {
		badDate(w)
		return
	}
	if filter.DeliveryFrom, err = parseDate(deliveryFrom); err != nil {
		badDate(w)
		return
	}
	if filter.DeliveryTo, err = parseDate(deliveryTo); err != nil {
		badDate(w)
		return
	}
	posts, err := h.editorial.Posts(r.Context(), currentClaims(r).TenantID, filter)
	if err != nil {
		fail(w, http.StatusInternalServerError, "Não foi possível carregar os posts.")
		return
	}
	if h.collaboration != nil {
		ids, e := h.collaboration.VisiblePostIDs(r.Context(), currentClaims(r).UserID, currentClaims(r).TenantID)
		if collabError(w, e) {
			return
		}
		allowed := map[string]bool{}
		for _, id := range ids {
			allowed[id] = true
		}
		filtered := []domain.Post{}
		for _, p := range posts {
			if allowed[p.ID] {
				filtered = append(filtered, p)
			}
		}
		posts = filtered
	}
	if query.Get("view") != "" || query.Get("clientId") != "" || query.Get("categoryId") != "" || query.Get("createdFrom") != "" || query.Get("deliveryFrom") != "" {
		writeCanonical(w, http.StatusOK, map[string]any{"posts": posts})
	} else {
		write(w, http.StatusOK, map[string]any{"posts": posts})
	}
}

func (h *Handler) createPost(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ClientID             string `json:"clienteId"`
		CanonicalClientID    string `json:"clientId"`
		Title                string `json:"titulo"`
		CanonicalTitle       string `json:"title"`
		Description          string `json:"descricao"`
		CanonicalDescription string `json:"description"`
		CategoryID           string `json:"categoriaId"`
		CanonicalCategoryID  string `json:"categoryId"`
		Delivery             string `json:"entregaEm"`
		CanonicalDelivery    string `json:"deliveryAt"`
		Pieces               []struct {
			TemporaryKey string `json:"chaveTemporaria"`
			Ticket       string `json:"comprovante"`
			ContentType  string `json:"tipo"`
			Size         int64  `json:"tamanho"`
			Description  string `json:"descricao"`
		} `json:"pecas"`
		CanonicalPieces []struct {
			TemporaryKey string `json:"temporaryKey"`
			Ticket       string `json:"ticket"`
			ContentType  string `json:"contentType"`
			Size         int64  `json:"size"`
			Description  string `json:"description"`
		} `json:"pieces"`
	}
	if !decode(w, r, &input) {
		return
	}
	canonicalInput := input.CanonicalClientID != "" || input.CanonicalTitle != "" || input.CanonicalCategoryID != "" || input.CanonicalDelivery != "" || len(input.CanonicalPieces) > 0
	if input.ClientID == "" {
		input.ClientID = input.CanonicalClientID
	}
	if input.Title == "" {
		input.Title = input.CanonicalTitle
	}
	if input.Description == "" {
		input.Description = input.CanonicalDescription
	}
	if input.CategoryID == "" {
		input.CategoryID = input.CanonicalCategoryID
	}
	if input.Delivery == "" {
		input.Delivery = input.CanonicalDelivery
	}
	if len(input.Pieces) == 0 {
		for _, piece := range input.CanonicalPieces {
			input.Pieces = append(input.Pieces, struct {
				TemporaryKey string `json:"chaveTemporaria"`
				Ticket       string `json:"comprovante"`
				ContentType  string `json:"tipo"`
				Size         int64  `json:"tamanho"`
				Description  string `json:"descricao"`
			}{piece.TemporaryKey, piece.Ticket, piece.ContentType, piece.Size, piece.Description})
		}
	}
	delivery, err := time.Parse("2006-01-02", input.Delivery)
	if err != nil {
		badDate(w)
		return
	}
	pieces := make([]application.NewPiece, len(input.Pieces))
	for index, piece := range input.Pieces {
		pieces[index] = application.NewPiece{Description: piece.Description, Upload: application.UploadedMedia{TemporaryKey: piece.TemporaryKey, Ticket: piece.Ticket, ContentType: piece.ContentType, Size: piece.Size}}
	}
	post, err := h.editorial.CreatePost(r.Context(), currentClaims(r).TenantID, application.NewPost{ClientID: input.ClientID, CategoryID: input.CategoryID, Title: input.Title, Description: input.Description, DeliveryAt: delivery, Pieces: pieces})
	if errors.Is(err, domain.ErrNotFound) {
		fail(w, http.StatusNotFound, "Cliente não encontrado neste espaço.")
		return
	}
	if errors.Is(err, domain.ErrInvalid) {
		fail(w, http.StatusUnprocessableEntity, "Preencha cliente, categoria, título e entrega. Você pode adicionar até 10 arquivos válidos.")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "Não foi possível cadastrar o post.")
		return
	}
	if canonicalInput {
		writeCanonical(w, http.StatusCreated, post)
	} else {
		write(w, http.StatusCreated, post)
	}
}

func (h *Handler) getPost(w http.ResponseWriter, r *http.Request) {
	post, err := h.editorial.Post(r.Context(), currentClaims(r).TenantID, r.PathValue("postID"))
	writePostResult(w, post, err, "Não foi possível carregar o post.")
}

func (h *Handler) deletePost(w http.ResponseWriter, r *http.Request) {
	err := h.editorial.DeletePost(r.Context(), currentClaims(r).TenantID, r.PathValue("postID"))
	if errors.Is(err, domain.ErrNotFound) {
		fail(w, http.StatusNotFound, "Post não encontrado neste espaço.")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "Não foi possível excluir o post.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) updateDraft(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Title                string `json:"titulo"`
		CanonicalTitle       string `json:"title"`
		Description          string `json:"descricao"`
		CanonicalDescription string `json:"description"`
		CategoryID           string `json:"categoriaId"`
		CanonicalCategoryID  string `json:"categoryId"`
		Delivery             string `json:"entregaEm"`
		CanonicalDelivery    string `json:"deliveryAt"`
	}
	if !decode(w, r, &input) {
		return
	}
	if input.Title == "" {
		input.Title = input.CanonicalTitle
	}
	if input.Description == "" {
		input.Description = input.CanonicalDescription
	}
	if input.CategoryID == "" {
		input.CategoryID = input.CanonicalCategoryID
	}
	if input.Delivery == "" {
		input.Delivery = input.CanonicalDelivery
	}
	delivery, err := time.Parse("2006-01-02", input.Delivery)
	if err != nil {
		badDate(w)
		return
	}
	post, err := h.editorial.UpdateDraft(r.Context(), currentClaims(r).TenantID, r.PathValue("postID"), application.DraftDetails{Title: input.Title, Description: input.Description, CategoryID: input.CategoryID, DeliveryAt: delivery})
	writePostResult(w, post, err, "Não foi possível salvar o rascunho.")
}

func (h *Handler) addDraftPieces(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Pieces          []pieceInput `json:"pecas"`
		CanonicalPieces []pieceInput `json:"pieces"`
	}
	if !decode(w, r, &input) {
		return
	}
	if len(input.Pieces) == 0 {
		input.Pieces = input.CanonicalPieces
	}
	pieces := make([]application.NewPiece, len(input.Pieces))
	for index, piece := range input.Pieces {
		pieces[index] = piece.newPiece()
	}
	post, err := h.editorial.AddDraftPieces(r.Context(), currentClaims(r).TenantID, r.PathValue("postID"), pieces)
	writePostResult(w, post, err, "Não foi possível adicionar as peças.")
}

func (h *Handler) updateDraftPiece(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Description          string      `json:"descricao"`
		CanonicalDescription string      `json:"description"`
		Replacement          *pieceInput `json:"substituicao"`
		CanonicalReplacement *pieceInput `json:"replacement"`
	}
	if !decode(w, r, &input) {
		return
	}
	if input.Description == "" {
		input.Description = input.CanonicalDescription
	}
	if input.Replacement == nil {
		input.Replacement = input.CanonicalReplacement
	}
	var replacement *application.UploadedMedia
	if input.Replacement != nil {
		upload := input.Replacement.uploadedImage()
		replacement = &upload
	}
	post, err := h.editorial.UpdateDraftPiece(r.Context(), currentClaims(r).TenantID, r.PathValue("postID"), r.PathValue("pieceID"), input.Description, replacement)
	writePostResult(w, post, err, "Não foi possível atualizar a peça.")
}

func (h *Handler) removeDraftPiece(w http.ResponseWriter, r *http.Request) {
	post, err := h.editorial.RemoveDraftPiece(r.Context(), currentClaims(r).TenantID, r.PathValue("postID"), r.PathValue("pieceID"))
	writePostResult(w, post, err, "Não foi possível remover a peça.")
}

func (h *Handler) publishReview(w http.ResponseWriter, r *http.Request) {
	if h.collaboration != nil {
		c := currentClaims(r)
		_, e := h.collaboration.StartRound(r.Context(), c.UserID, c.TenantID, r.PathValue("postID"), collaboration.RoundInput{Policy: "all", Visibility: "team"})
		if collabError(w, e) {
			return
		}
		p, e := h.editorial.Post(r.Context(), c.TenantID, r.PathValue("postID"))
		writePostResult(w, p, e, "Não foi possível carregar a entrega.")
		return
	}

	post, err := h.editorial.PublishReview(r.Context(), currentClaims(r).TenantID, r.PathValue("postID"))
	if errors.Is(err, domain.ErrInvalid) {
		fail(w, http.StatusUnprocessableEntity, "Adicione pelo menos uma peça antes de enviar para revisão.")
		return
	}
	writePostResult(w, post, err, "Não foi possível enviar o post para revisão.")
}

func (h *Handler) withdrawReview(w http.ResponseWriter, r *http.Request) {
	if h.collaboration != nil {
		c := currentClaims(r)
		e := h.collaboration.SetCycle(r.Context(), c.UserID, c.TenantID, r.PathValue("postID"), "draft")
		if collabError(w, e) {
			return
		}
		p, e := h.editorial.Post(r.Context(), c.TenantID, r.PathValue("postID"))
		writePostResult(w, p, e, "Não foi possível carregar a entrega.")
		return
	}

	post, err := h.editorial.WithdrawReview(r.Context(), currentClaims(r).TenantID, r.PathValue("postID"))
	if errors.Is(err, domain.ErrForbidden) {
		fail(w, http.StatusConflict, "Esta entrega não pode ser retirada da revisão. Uma aprovação é definitiva.")
		return
	}
	writePostResult(w, post, err, "Não foi possível retirar a entrega da revisão.")
}

type pieceInput struct {
	TemporaryKey          string `json:"chaveTemporaria"`
	CanonicalTemporaryKey string `json:"temporaryKey"`
	Ticket                string `json:"comprovante"`
	CanonicalTicket       string `json:"ticket"`
	ContentType           string `json:"tipo"`
	CanonicalContentType  string `json:"contentType"`
	Size                  int64  `json:"tamanho"`
	CanonicalSize         int64  `json:"size"`
	Description           string `json:"descricao"`
	CanonicalDescription  string `json:"description"`
}

func (i pieceInput) uploadedImage() application.UploadedMedia {
	if i.TemporaryKey == "" {
		i.TemporaryKey = i.CanonicalTemporaryKey
	}
	if i.Ticket == "" {
		i.Ticket = i.CanonicalTicket
	}
	if i.ContentType == "" {
		i.ContentType = i.CanonicalContentType
	}
	if i.Size == 0 {
		i.Size = i.CanonicalSize
	}
	return application.UploadedMedia{TemporaryKey: i.TemporaryKey, Ticket: i.Ticket, ContentType: i.ContentType, Size: i.Size}
}

func (i pieceInput) newPiece() application.NewPiece {
	if i.Description == "" {
		i.Description = i.CanonicalDescription
	}
	return application.NewPiece{Upload: i.uploadedImage(), Description: i.Description}
}

func writePostResult(w http.ResponseWriter, post domain.Post, err error, fallback string) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		fail(w, http.StatusNotFound, "Post não encontrado neste espaço.")
	case errors.Is(err, domain.ErrForbidden):
		fail(w, http.StatusConflict, "Este post já foi enviado para revisão e não pode mais ser alterado como rascunho.")
	case errors.Is(err, domain.ErrInvalid):
		fail(w, http.StatusUnprocessableEntity, "Confira os dados informados e tente novamente.")
	case err != nil:
		fail(w, http.StatusInternalServerError, fallback)
	default:
		write(w, http.StatusOK, post)
	}
}

func (h *Handler) prepareUploads(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Files []struct {
			ContentType          string `json:"tipo"`
			CanonicalContentType string `json:"contentType"`
			Size                 int64  `json:"tamanho"`
			CanonicalSize        int64  `json:"size"`
		} `json:"arquivos"`
		CanonicalFiles []struct {
			ContentType string `json:"contentType"`
			Size        int64  `json:"size"`
		} `json:"files"`
	}
	if !decode(w, r, &input) {
		return
	}
	canonicalInput := len(input.CanonicalFiles) > 0
	if len(input.Files) == 0 {
		for _, file := range input.CanonicalFiles {
			input.Files = append(input.Files, struct {
				ContentType          string `json:"tipo"`
				CanonicalContentType string `json:"contentType"`
				Size                 int64  `json:"tamanho"`
				CanonicalSize        int64  `json:"size"`
			}{file.ContentType, file.ContentType, file.Size, file.Size})
		}
	}
	files := make([]application.UploadIntent, len(input.Files))
	for index, file := range input.Files {
		if file.ContentType == "" {
			file.ContentType = file.CanonicalContentType
		}
		if file.Size == 0 {
			file.Size = file.CanonicalSize
		}
		files[index] = application.UploadIntent{ContentType: file.ContentType, Size: file.Size}
	}
	uploads, err := h.media.PrepareUploads(r.Context(), currentClaims(r).TenantID, files)
	if errors.Is(err, domain.ErrInvalid) {
		fail(w, http.StatusUnprocessableEntity, "Envie de 1 a 10 imagens PNG, JPG, WebP, GIF ou AVIF de até 15 MB, ou vídeos MP4, WebM ou MOV de até 500 MB.")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "Não foi possível preparar o envio dos arquivos.")
		return
	}
	response := make([]map[string]any, len(uploads))
	for index, upload := range uploads {
		response[index] = map[string]any{
			"chaveTemporaria": upload.TemporaryKey,
			"comprovante":     upload.Ticket,
			"url":             upload.URL,
			"tipo":            upload.ContentType,
			"tamanho":         upload.Size,
			"expiraEm":        upload.ExpiresAt,
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	if canonicalInput {
		writeCanonical(w, http.StatusCreated, map[string]any{"uploads": response})
	} else {
		write(w, http.StatusCreated, map[string]any{"uploads": response})
	}
}

func parseDate(value string) (*time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	parsed, err := time.Parse("2006-01-02", value)
	return &parsed, err
}

func badDate(w http.ResponseWriter) {
	fail(w, http.StatusUnprocessableEntity, "Informe as datas no formato dia, mês e ano.")
}
