package httpapi

import (
	"net/http"
	"time"
)

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email             string `json:"email"`
		Password          string `json:"senha"`
		CanonicalPassword string `json:"password"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Password == "" {
		in.Password = in.CanonicalPassword
	}
	session, token, err := h.identity.Login(r.Context(), in.Email, in.Password)
	if err != nil {
		fail(w, http.StatusUnauthorized, "E-mail ou senha incorretos.")
		return
	}
	h.setCookie(w, r, token, int((12 * time.Hour).Seconds()))
	write(w, http.StatusOK, session)
}
func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	h.setCookie(w, r, "", -1)
	w.WriteHeader(http.StatusNoContent)
}
func (h *Handler) session(w http.ResponseWriter, r *http.Request) {
	cookie, _ := r.Cookie("feedbacko_sessao")
	session, err := h.identity.Session(r.Context(), cookie.Value)
	if err != nil {
		fail(w, http.StatusUnauthorized, "Sua conta não está mais disponível.")
		return
	}
	write(w, http.StatusOK, session)
}
func (h *Handler) setCookie(w http.ResponseWriter, r *http.Request, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: "feedbacko_sessao", Value: value, Path: "/api", HttpOnly: true, Secure: h.secureCookie || r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https", SameSite: http.SameSiteLaxMode, MaxAge: maxAge})
}
