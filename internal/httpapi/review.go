package httpapi

import (
	"errors"
	"feedbacko/internal/domain"
	"net/http"
	"net/url"
)

func (h *Handler) getMedia(w http.ResponseWriter, r *http.Request) {
	if h.collaboration != nil {
		user, team := "", ""
		if session, ok := h.optionalSession(r); ok {
			user = session.User.ID
			team = session.Tenant.ID
		}
		allowed, e := h.collaboration.MediaAllowed(r.Context(), user, team, r.PathValue("key"), r.URL.Query().Get("areaToken"))
		if e != nil || !allowed {
			fail(w, 404, "Arquivo não disponível.")
			return
		}
	}
	mediaURL, err := h.media.URL(r.Context(), r.PathValue("key"))
	if errors.Is(err, domain.ErrNotFound) {
		fail(w, http.StatusNotFound, "Arquivo não encontrado.")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "Não foi possível carregar o arquivo.")
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	http.Redirect(w, r, mediaURL, http.StatusTemporaryRedirect)
}

func (h *Handler) getReview(w http.ResponseWriter, r *http.Request) {
	review, err := h.editorial.Review(r.Context(), r.PathValue("token"))
	if errors.Is(err, domain.ErrNotFound) {
		fail(w, http.StatusNotFound, "Esta revisão não está disponível.")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "Não foi possível carregar a revisão.")
		return
	}
	write(w, http.StatusOK, review)
}

func (h *Handler) getClientAreaReview(w http.ResponseWriter, r *http.Request) {
	review, err := h.editorial.ReviewInClientArea(r.Context(), r.PathValue("token"), r.PathValue("postID"))
	if errors.Is(err, domain.ErrNotFound) {
		fail(w, http.StatusNotFound, "Esta entrega não está disponível nesta área do cliente.")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "Não foi possível carregar a revisão.")
		return
	}
	if h.collaboration != nil {
		for i := range review.Pieces {
			review.Pieces[i].MediaPath += "?areaToken=" + url.QueryEscape(r.PathValue("token"))
		}
	}
	write(w, http.StatusOK, review)
}
func (h *Handler) addComment(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Author            string `json:"autor"`
		CanonicalAuthor   string `json:"author"`
		Text              string `json:"texto"`
		CanonicalText     string `json:"text"`
		ParentID          string `json:"respostaA"`
		CanonicalParentID string `json:"parentId"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Author == "" {
		in.Author = in.CanonicalAuthor
	}
	if in.Text == "" {
		in.Text = in.CanonicalText
	}
	if in.ParentID == "" {
		in.ParentID = in.CanonicalParentID
	}
	author, role, authorTenantID := in.Author, "cliente", ""
	if session, ok := h.optionalSession(r); ok {
		author, role, authorTenantID = session.User.Name, "designer", session.Tenant.ID
	}
	review, err := h.editorial.AddComment(r.Context(), r.PathValue("token"), r.PathValue("pieceID"), author, role, authorTenantID, in.ParentID, in.Text)
	if errors.Is(err, domain.ErrInvalid) {
		fail(w, http.StatusUnprocessableEntity, "Escreva um comentário antes de enviar.")
		return
	}
	if errors.Is(err, domain.ErrNotFound) {
		fail(w, http.StatusNotFound, "Não encontramos esta peça para revisão.")
		return
	}
	if errors.Is(err, domain.ErrForbidden) {
		fail(w, http.StatusForbidden, "Você não pode comentar como designer nesta revisão.")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "Não foi possível adicionar o comentário.")
		return
	}
	write(w, http.StatusCreated, review)
}

func (h *Handler) addClientAreaComment(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Author            string `json:"autor"`
		CanonicalAuthor   string `json:"author"`
		Text              string `json:"texto"`
		CanonicalText     string `json:"text"`
		ParentID          string `json:"respostaA"`
		CanonicalParentID string `json:"parentId"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Author == "" {
		in.Author = in.CanonicalAuthor
	}
	if in.Text == "" {
		in.Text = in.CanonicalText
	}
	if in.ParentID == "" {
		in.ParentID = in.CanonicalParentID
	}
	author, role, authorTenantID := in.Author, "cliente", ""
	if session, ok := h.optionalSession(r); ok {
		author, role, authorTenantID = session.User.Name, "designer", session.Tenant.ID
	}
	review, err := h.editorial.AddCommentInClientArea(r.Context(), r.PathValue("token"), r.PathValue("postID"), r.PathValue("pieceID"), author, role, authorTenantID, in.ParentID, in.Text)
	if errors.Is(err, domain.ErrInvalid) {
		fail(w, http.StatusUnprocessableEntity, "Escreva um comentário antes de enviar.")
		return
	}
	if errors.Is(err, domain.ErrNotFound) {
		fail(w, http.StatusNotFound, "Não encontramos esta peça para revisão.")
		return
	}
	if errors.Is(err, domain.ErrForbidden) {
		fail(w, http.StatusForbidden, "Você não pode comentar como designer nesta revisão.")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "Não foi possível adicionar o comentário.")
		return
	}
	write(w, http.StatusCreated, review)
}

func (h *Handler) resolveComment(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Resolved          bool  `json:"resolvido"`
		CanonicalResolved *bool `json:"resolved"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.CanonicalResolved != nil {
		in.Resolved = *in.CanonicalResolved
	}
	review, err := h.editorial.ResolveComment(r.Context(), currentClaims(r).TenantID, r.PathValue("token"), r.PathValue("pieceID"), r.PathValue("commentID"), in.Resolved)
	if errors.Is(err, domain.ErrNotFound) {
		fail(w, http.StatusNotFound, "Não encontramos este comentário.")
		return
	}
	if errors.Is(err, domain.ErrForbidden) {
		fail(w, http.StatusForbidden, "Você não pode alterar comentários desta revisão.")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "Não foi possível atualizar o comentário.")
		return
	}
	write(w, http.StatusOK, review)
}

func (h *Handler) resolveClientAreaComment(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Resolved          bool  `json:"resolvido"`
		CanonicalResolved *bool `json:"resolved"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.CanonicalResolved != nil {
		in.Resolved = *in.CanonicalResolved
	}
	review, err := h.editorial.ResolveCommentInClientArea(r.Context(), currentClaims(r).TenantID, r.PathValue("token"), r.PathValue("postID"), r.PathValue("pieceID"), r.PathValue("commentID"), in.Resolved)
	if errors.Is(err, domain.ErrNotFound) {
		fail(w, http.StatusNotFound, "Não encontramos este comentário.")
		return
	}
	if errors.Is(err, domain.ErrForbidden) {
		fail(w, http.StatusForbidden, "Você não pode alterar comentários desta revisão.")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "Não foi possível atualizar o comentário.")
		return
	}
	write(w, http.StatusOK, review)
}
func (h *Handler) decide(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Decision          string `json:"decisao"`
		CanonicalDecision string `json:"decision"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Decision == "" {
		in.Decision = in.CanonicalDecision
	}
	review, err := h.editorial.Decide(r.Context(), r.PathValue("token"), r.PathValue("pieceID"), in.Decision)
	if errors.Is(err, domain.ErrInvalid) {
		fail(w, http.StatusUnprocessableEntity, "Escolha entre aprovar ou pedir ajustes.")
		return
	}
	if errors.Is(err, domain.ErrNotFound) {
		fail(w, http.StatusNotFound, "Não encontramos esta peça para revisão.")
		return
	}
	if errors.Is(err, domain.ErrForbidden) {
		fail(w, http.StatusConflict, "Este post já foi aprovado. A aprovação é definitiva.")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "Não foi possível salvar a decisão.")
		return
	}
	write(w, http.StatusOK, review)
}

func (h *Handler) decideInClientArea(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Decision          string `json:"decisao"`
		CanonicalDecision string `json:"decision"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Decision == "" {
		in.Decision = in.CanonicalDecision
	}
	review, err := h.editorial.DecideInClientArea(r.Context(), r.PathValue("token"), r.PathValue("postID"), r.PathValue("pieceID"), in.Decision)
	if errors.Is(err, domain.ErrInvalid) {
		fail(w, http.StatusUnprocessableEntity, "Escolha entre aprovar ou pedir ajustes.")
		return
	}
	if errors.Is(err, domain.ErrNotFound) {
		fail(w, http.StatusNotFound, "Não encontramos esta peça para revisão.")
		return
	}
	if errors.Is(err, domain.ErrForbidden) {
		fail(w, http.StatusConflict, "Esta entrega já foi aprovada. A aprovação é definitiva.")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "Não foi possível salvar a decisão.")
		return
	}
	write(w, http.StatusOK, review)
}
