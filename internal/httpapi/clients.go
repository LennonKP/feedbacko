package httpapi

import (
	"errors"
	"net/http"
	"net/url"

	"feedbacko/internal/domain"
)

func (h *Handler) getClient(w http.ResponseWriter, r *http.Request) {
	client, err := h.editorial.Client(r.Context(), currentClaims(r).TenantID, r.PathValue("clientID"))
	if errors.Is(err, domain.ErrNotFound) {
		fail(w, http.StatusNotFound, "Cliente não encontrado neste espaço.")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "Não foi possível carregar o cliente.")
		return
	}
	write(w, http.StatusOK, client)
}

func (h *Handler) listClients(w http.ResponseWriter, r *http.Request) {
	clients, err := h.editorial.Clients(r.Context(), currentClaims(r).TenantID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "Não foi possível carregar os clientes.")
		return
	}
	write(w, http.StatusOK, map[string]any{"clientes": clients})
}

func (h *Handler) createClient(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name             string `json:"nome"`
		CanonicalName    string `json:"name"`
		Contact          string `json:"contato"`
		CanonicalContact string `json:"contact"`
	}
	if !decode(w, r, &input) {
		return
	}
	if input.Name == "" {
		input.Name = input.CanonicalName
	}
	if input.Contact == "" {
		input.Contact = input.CanonicalContact
	}
	client, err := h.editorial.CreateClient(r.Context(), currentClaims(r).TenantID, domain.NewClient{Name: input.Name, Contact: input.Contact})
	if errors.Is(err, domain.ErrInvalid) {
		fail(w, http.StatusUnprocessableEntity, "Informe o nome do cliente.")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "Não foi possível cadastrar o cliente.")
		return
	}
	write(w, http.StatusCreated, client)
}

func (h *Handler) updateClient(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name             string `json:"nome"`
		CanonicalName    string `json:"name"`
		Contact          string `json:"contato"`
		CanonicalContact string `json:"contact"`
	}
	if !decode(w, r, &input) {
		return
	}
	if input.Name == "" {
		input.Name = input.CanonicalName
	}
	if input.Contact == "" {
		input.Contact = input.CanonicalContact
	}
	client, err := h.editorial.UpdateClient(r.Context(), currentClaims(r).TenantID, r.PathValue("clientID"), domain.NewClient{Name: input.Name, Contact: input.Contact})
	switch {
	case errors.Is(err, domain.ErrNotFound):
		fail(w, http.StatusNotFound, "Cliente não encontrado neste espaço.")
	case errors.Is(err, domain.ErrInvalid):
		fail(w, http.StatusUnprocessableEntity, "Informe um nome válido para o cliente.")
	case err != nil:
		fail(w, http.StatusInternalServerError, "Não foi possível atualizar o cliente.")
	default:
		write(w, http.StatusOK, client)
	}
}

func (h *Handler) deleteClient(w http.ResponseWriter, r *http.Request) {
	err := h.editorial.DeleteClient(r.Context(), currentClaims(r).TenantID, r.PathValue("clientID"))
	if errors.Is(err, domain.ErrNotFound) {
		fail(w, http.StatusNotFound, "Cliente não encontrado neste espaço.")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "Não foi possível excluir o cliente.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) shareClient(w http.ResponseWriter, r *http.Request) {
	path, err := h.editorial.ShareClient(r.Context(), currentClaims(r).TenantID, r.PathValue("clientID"))
	if errors.Is(err, domain.ErrNotFound) {
		fail(w, http.StatusNotFound, "Cliente não encontrado neste espaço.")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "Não foi possível preparar a área do cliente.")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	write(w, http.StatusOK, map[string]string{"link": path})
}

func (h *Handler) getClientArea(w http.ResponseWriter, r *http.Request) {
	area, err := h.editorial.ClientArea(r.Context(), r.PathValue("token"))
	if errors.Is(err, domain.ErrNotFound) {
		fail(w, http.StatusNotFound, "Esta área de cliente não existe ou foi revogada.")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "Não foi possível carregar a área do cliente.")
		return
	}
	if h.collaboration != nil {
		for i := range area.Posts {
			if area.Posts[i].CoverMedia != "" {
				area.Posts[i].CoverMedia += "?areaToken=" + url.QueryEscape(r.PathValue("token"))
			}
		}
	}
	write(w, http.StatusOK, area)
}
