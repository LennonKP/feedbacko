package httpapi

import (
	"encoding/json"
	"errors"
	"feedbacko/internal/billing"
	"net/http"
	"regexp"
)

func (h *Handler) WithBilling(s *billing.Service) *Handler { h.billing = s; return h }
func (h *Handler) billingRoutes(mux *http.ServeMux) {
	member := func(pattern string, fn http.HandlerFunc) {
		mux.Handle(pattern, english(h.memberAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			if r.Method != "GET" && r.Header.Get("Origin") != "" && !h.allowedOrigin(r.Header.Get("Origin")) {
				fail(w, 403, "Origem não autorizada.")
				return
			}
			fn(w, r)
		}))))
	}
	member("GET /api/billing", func(w http.ResponseWriter, r *http.Request) {
		v, e := h.billing.Account(r.Context(), currentClaims(r).UserID)
		if !billingError(w, e) {
			write(w, 200, v)
		}
	})
	member("POST /api/billing/checkout", func(w http.ResponseWriter, r *http.Request) {
		v, e := h.billing.Checkout(r.Context(), currentClaims(r).UserID)
		if !billingError(w, e) {
			write(w, 200, map[string]string{"checkoutUrl": v})
		}
	})
	member("POST /api/billing/sync", func(w http.ResponseWriter, r *http.Request) {
		e := h.billing.SyncUser(r.Context(), currentClaims(r).UserID)
		if !billingError(w, e) {
			w.WriteHeader(204)
		}
	})
	member("POST /api/billing/cancel", func(w http.ResponseWriter, r *http.Request) {
		e := h.billing.Cancel(r.Context(), currentClaims(r).UserID)
		if !billingError(w, e) {
			w.WriteHeader(204)
		}
	})
	mux.HandleFunc("POST /api/billing/webhook", h.billingWebhook)
}
func billingError(w http.ResponseWriter, e error) bool {
	if e == nil {
		return false
	}
	switch {
	case errors.Is(e, billing.ErrUnavailable):
		fail(w, 503, "O pagamento ainda não está disponível. Se já iniciou a contratação, aguarde a confirmação antes de tentar novamente.")
	case errors.Is(e, billing.ErrConflict):
		fail(w, 409, "Você já tem um plano ativo ou uma alteração de assinatura em andamento. Atualize o status antes de continuar.")
	default:
		fail(w, 502, "Não conseguimos confirmar a operação no Mercado Pago. Atualize o status em instantes; não é necessário pagar novamente.")
	}
	return true
}

var billingResourceID = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,128}$`)

func (h *Handler) billingWebhook(w http.ResponseWriter, r *http.Request) {
	if !h.billing.Enabled() {
		w.WriteHeader(503)
		return
	}
	id := r.URL.Query().Get("data.id")
	if !billingResourceID.MatchString(id) || !billing.Verify(r.Header.Get("x-signature"), r.Header.Get("x-request-id"), id, h.billing.Secret) {
		w.WriteHeader(401)
		return
	}
	var event struct {
		Type string `json:"type"`
		Data struct {
			ID any `json:"id"`
		} `json:"data"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	decoder.UseNumber()
	if decoder.Decode(&event) != nil {
		w.WriteHeader(400)
		return
	}
	bodyID := ""
	switch value := event.Data.ID.(type) {
	case string:
		bodyID = value
	case json.Number:
		bodyID = value.String()
	}
	if bodyID != id {
		w.WriteHeader(400)
		return
	}
	switch event.Type {
	case "subscription_preapproval", "subscription_authorized_payment", "payment":
	default:
		w.WriteHeader(200)
		return
	}
	if e := h.billing.Enqueue(r.Context(), event.Type, id); e != nil {
		w.WriteHeader(503)
		return
	}
	w.WriteHeader(200)
}
