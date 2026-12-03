package httpapi

import (
	"context"
	"crypto/subtle"
	"net/http"
	"strings"

	"feedbacko/internal/application"
	"feedbacko/internal/billing"
	"feedbacko/internal/collaboration"
	"feedbacko/internal/identity"
)

type contextKey string

const claimsKey contextKey = "claims"

type Handler struct {
	additionalWebOrigin string
	billing             *billing.Service
	collaboration       *collaboration.Service
	identity            Identity
	editorial           application.UseCases
	categories          application.CategoryUseCases
	media               application.MediaUseCases
	webOrigin           string
	proxySecret         string
	secureCookie        bool
}

type Identity interface {
	Login(ctx context.Context, email, password string) (identity.Session, string, error)
	Session(ctx context.Context, token string) (identity.Session, error)
}

func New(identityModule Identity, editorial application.UseCases, categories application.CategoryUseCases, media application.MediaUseCases, webOrigin, proxySecret string) *Handler {
	if identityModule == nil || editorial == nil || categories == nil || media == nil {
		panic("dependências HTTP são obrigatórias")
	}
	return &Handler{
		identity:     identityModule,
		editorial:    editorial,
		categories:   categories,
		media:        media,
		webOrigin:    strings.TrimRight(webOrigin, "/"),
		proxySecret:  proxySecret,
		secureCookie: strings.HasPrefix(webOrigin, "https://"),
	}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /api/health", english(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		write(w, http.StatusOK, map[string]string{"status": "ok"})
	})))
	// The API contract is intentionally English-only. The public client area is
	// the only shareable entry point; individual posts have no share route.
	mux.Handle("POST /api/auth/login", english(http.HandlerFunc(h.login)))
	mux.Handle("POST /api/auth/logout", english(http.HandlerFunc(h.logout)))
	mux.Handle("GET /api/auth/session", english(h.memberAuth(http.HandlerFunc(h.session))))
	mux.Handle("GET /api/client-areas/{token}", english(http.HandlerFunc(h.getClientArea)))
	mux.Handle("GET /api/client-areas/{token}/posts/{postID}", english(http.HandlerFunc(h.getClientAreaReview)))
	mux.Handle("POST /api/client-areas/{token}/posts/{postID}/pieces/{pieceID}/comments", english(http.HandlerFunc(h.addClientAreaComment)))
	mux.Handle("PUT /api/client-areas/{token}/posts/{postID}/pieces/{pieceID}/comments/{commentID}/resolution", english(h.auth(http.HandlerFunc(h.resolveClientAreaComment))))
	mux.Handle("PUT /api/client-areas/{token}/posts/{postID}/pieces/{pieceID}/decision", english(http.HandlerFunc(h.decideInClientArea)))
	mux.Handle("GET /api/clients", english(h.auth(http.HandlerFunc(h.listClients))))
	mux.Handle("POST /api/clients", english(h.auth(http.HandlerFunc(h.createClient))))
	mux.Handle("GET /api/clients/{clientID}", english(h.auth(http.HandlerFunc(h.getClient))))
	mux.Handle("PUT /api/clients/{clientID}", english(h.auth(http.HandlerFunc(h.updateClient))))
	mux.Handle("DELETE /api/clients/{clientID}", english(h.auth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if currentClaims(r).Role != "owner" {
			fail(w, 403, "Somente o dono pode excluir um cliente.")
			return
		}
		h.deleteClient(w, r)
	}))))
	mux.Handle("POST /api/clients/{clientID}/share", english(h.auth(http.HandlerFunc(h.shareClient))))
	mux.Handle("GET /api/categories", english(h.auth(http.HandlerFunc(h.listCategories))))
	mux.Handle("POST /api/categories", english(h.auth(http.HandlerFunc(h.createCategory))))
	mux.Handle("GET /api/posts", h.auth(http.HandlerFunc(h.listPosts)))
	mux.Handle("POST /api/uploads", h.auth(http.HandlerFunc(h.prepareUploads)))
	mux.Handle("POST /api/posts", h.auth(http.HandlerFunc(h.createPost)))
	mux.Handle("GET /api/posts/{postID}", h.auth(http.HandlerFunc(h.getPost)))
	mux.Handle("PUT /api/posts/{postID}", h.auth(http.HandlerFunc(h.updateDraft)))
	mux.Handle("DELETE /api/posts/{postID}", h.auth(http.HandlerFunc(h.deletePost)))
	mux.Handle("POST /api/posts/{postID}/pieces", english(h.auth(http.HandlerFunc(h.addDraftPieces))))
	mux.Handle("PUT /api/posts/{postID}/pieces/{pieceID}", english(h.auth(http.HandlerFunc(h.updateDraftPiece))))
	mux.Handle("DELETE /api/posts/{postID}/pieces/{pieceID}", english(h.auth(http.HandlerFunc(h.removeDraftPiece))))
	mux.Handle("POST /api/posts/{postID}/submit-review", english(h.auth(http.HandlerFunc(h.publishReview))))
	mux.Handle("POST /api/posts/{postID}/send-to-review", english(h.auth(http.HandlerFunc(h.publishReview))))
	mux.Handle("POST /api/posts/{postID}/withdraw-review", english(h.auth(http.HandlerFunc(h.withdrawReview))))
	mux.HandleFunc("GET /api/media/{key}", func(w http.ResponseWriter, r *http.Request) { english(http.HandlerFunc(h.getMedia)).ServeHTTP(w, r) })
	if h.collaboration != nil {
		h.collaborationRoutes(mux)
	}
	if h.billing != nil {
		h.billingRoutes(mux)
	}
	return h.middleware(mux)
}

func (h *Handler) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "same-origin")
		if r.URL.Path != "/api/health" && r.URL.Path != "/api/billing/webhook" && h.proxySecret != "" && !sameSecret(r.Header.Get("X-Feedbacko-Proxy"), h.proxySecret) {
			fail(w, http.StatusForbidden, "Acesso à API não autorizado.")
			return
		}
		if origin := r.Header.Get("Origin"); h.allowedOrigin(origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Feedbacko-Team")
			w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Header.Get("Accept") == "application/vnd.feedbacko.v1+json" {
			next.ServeHTTP(englishResponseWriter{ResponseWriter: w}, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func sameSecret(received, expected string) bool {
	return len(received) == len(expected) && subtle.ConstantTimeCompare([]byte(received), []byte(expected)) == 1
}
func (h *Handler) memberAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("feedbacko_sessao")
		if err != nil {
			fail(w, http.StatusUnauthorized, "Sua sessão expirou. Entre novamente.")
			return
		}
		session, err := h.identity.Session(r.Context(), cookie.Value)
		if err != nil {
			fail(w, http.StatusUnauthorized, "Sua sessão expirou. Entre novamente.")
			return
		}
		if expected := r.Header.Get("X-Feedbacko-Team"); expected != "" && expected != session.Tenant.ID {
			fail(w, 409, "O time ativo mudou em outra aba. Atualize esta página antes de continuar.")
			return
		}
		claims := identity.Claims{UserID: session.User.ID, TenantID: session.Tenant.ID, Role: session.Tenant.Role}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), claimsKey, claims)))
	})
}
func (h *Handler) WithCollaboration(service *collaboration.Service) *Handler {
	h.collaboration = service
	return h
}
func (h *Handler) auth(next http.Handler) http.Handler {
	return h.memberAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims := currentClaims(r)
		if claims.TenantID == "" || (claims.Role != "owner" && claims.Role != "creator") {
			fail(w, http.StatusForbidden, "Você não pode editar este time.")
			return
		}
		if h.collaboration != nil && r.Method != "GET" {
			ok, e := h.collaboration.Writable(r.Context(), claims.UserID, claims.TenantID)
			if e != nil || !ok {
				fail(w, 403, "O plano do dono não está ativo. Este time está disponível para consulta.")
				return
			}
		}
		if h.collaboration != nil && r.PathValue("postID") != "" {
			ids, err := h.collaboration.VisiblePostIDs(r.Context(), claims.UserID, claims.TenantID)
			found := false
			for _, id := range ids {
				if id == r.PathValue("postID") {
					found = true
				}
			}
			if err != nil || !found {
				fail(w, http.StatusNotFound, "Entrega não encontrada.")
				return
			}
		}
		next.ServeHTTP(w, r)
	}))
}

func currentClaims(r *http.Request) identity.Claims {
	v, _ := r.Context().Value(claimsKey).(identity.Claims)
	return v
}

func (h *Handler) optionalSession(r *http.Request) (identity.Session, bool) {
	cookie, err := r.Cookie("feedbacko_sessao")
	if err != nil {
		return identity.Session{}, false
	}
	session, err := h.identity.Session(r.Context(), cookie.Value)
	return session, err == nil
}

// WithAdditionalWebOrigin permits an explicitly configured development UI origin.
func (h *Handler) WithAdditionalWebOrigin(origin string) *Handler {
	h.additionalWebOrigin = strings.TrimRight(origin, "/")
	return h
}
func (h *Handler) allowedOrigin(origin string) bool {
	return origin != "" && (origin == h.webOrigin || (h.additionalWebOrigin != "" && origin == h.additionalWebOrigin))
}
