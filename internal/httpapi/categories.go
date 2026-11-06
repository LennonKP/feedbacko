package httpapi

import (
	"errors"
	"net/http"

	"feedbacko/internal/domain"
)

func (h *Handler) listCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := h.categories.List(r.Context(), currentClaims(r).TenantID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "Não foi possível carregar as categorias.")
		return
	}
	write(w, http.StatusOK, map[string]any{"categorias": categories})
}

func (h *Handler) createCategory(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name          string `json:"nome"`
		CanonicalName string `json:"name"`
	}
	if !decode(w, r, &input) {
		return
	}
	if input.Name == "" {
		input.Name = input.CanonicalName
	}
	category, err := h.categories.Create(r.Context(), currentClaims(r).TenantID, input.Name)
	switch {
	case errors.Is(err, domain.ErrInvalid):
		fail(w, http.StatusUnprocessableEntity, "Informe um nome de categoria entre 2 e 80 caracteres.")
	case errors.Is(err, domain.ErrConflict):
		fail(w, http.StatusConflict, "Já existe uma categoria com esse nome.")
	case err != nil:
		fail(w, http.StatusInternalServerError, "Não foi possível criar a categoria.")
	default:
		write(w, http.StatusCreated, category)
	}
}
