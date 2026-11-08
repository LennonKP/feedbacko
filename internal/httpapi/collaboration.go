package httpapi

import (
	"context"
	"errors"
	"feedbacko/internal/collaboration"
	"feedbacko/internal/domain"
	"feedbacko/internal/identity"
	"net/http"
	"strings"
	"time"
)

func (h *Handler) collaborationRoutes(mux *http.ServeMux) {
	member := func(pattern string, fn http.HandlerFunc) { mux.Handle(pattern, english(h.memberAuth(fn))) }
	member("GET /api/teams", h.listTeams)
	member("POST /api/teams", h.createTeam)
	member("POST /api/teams/{teamID}/select", h.selectTeam)
	member("GET /api/teams/{teamID}/members", h.teamMembers)
	member("DELETE /api/teams/{teamID}/members/{userID}", h.removeMember)
	member("GET /api/account/plan", h.accountPlan)
	member("GET /api/teams/{teamID}/invitations", h.listInvitations)
	member("POST /api/teams/{teamID}/invitations", h.inviteMember)
	member("DELETE /api/teams/{teamID}/invitations/{invitationID}", h.revokeInvitation)
	mux.Handle("POST /api/invitations/preview", english(http.HandlerFunc(h.previewInvitation)))
	mux.Handle("POST /api/invitations/accept", english(http.HandlerFunc(h.acceptInvitation)))
	member("GET /api/team-posts", h.teamPosts)
	member("GET /api/team-posts/{postID}/rounds", h.listRounds)
	member("POST /api/team-posts/{postID}/rounds", h.startRound)
	member("PUT /api/team-posts/{postID}/cycle", h.setCycle)
	member("POST /api/rounds/{roundID}/decisions", h.roundDecision)
	member("POST /api/rounds/{roundID}/comments", h.roundComment)
}
func collabError(w http.ResponseWriter, err error) bool {
	if err == nil {
		return false
	}
	switch {
	case errors.Is(err, collaboration.ErrForbidden), errors.Is(err, domain.ErrForbidden):
		fail(w, 403, "Você não tem permissão ou o plano do dono não está ativo.")
	case errors.Is(err, collaboration.ErrNotFound), errors.Is(err, domain.ErrNotFound), errors.Is(err, identity.ErrAccountNotFound):
		fail(w, 404, "Não encontramos este recurso ou ele não está disponível para você.")
	case errors.Is(err, collaboration.ErrInvalid), errors.Is(err, domain.ErrInvalid):
		fail(w, 422, "Confira os campos, os membros selecionados e as peças da entrega.")
	case errors.Is(err, collaboration.ErrConflict):
		fail(w, 409, "Esta ação não está disponível. Se já possui conta, entre com o e-mail convidado; caso contrário, confira o convite ou atualize a página.")
	case errors.Is(err, collaboration.ErrPlanRequired):
		fail(w, 403, "É necessário um plano ativo para criar times.")
	case errors.Is(err, collaboration.ErrLimit):
		fail(w, 429, "Há muitos convites pendentes neste time. Revogue os antigos ou aguarde o aceite antes de enviar novos.")
	default:
		fail(w, 500, "Não foi possível concluir a operação. Tente novamente.")
	}
	return true
}
func (h *Handler) listTeams(w http.ResponseWriter, r *http.Request) {
	v, e := h.collaboration.Teams(r.Context(), currentClaims(r).UserID)
	if !collabError(w, e) {
		write(w, 200, map[string]any{"teams": v})
	}
}
func (h *Handler) accountPlan(w http.ResponseWriter, r *http.Request) {
	v, e := h.collaboration.Account(r.Context(), currentClaims(r).UserID)
	if !collabError(w, e) {
		write(w, 200, v)
	}
}
func (h *Handler) createTeam(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	if !decode(w, r, &in) {
		return
	}
	v, e := h.collaboration.CreateTeam(r.Context(), currentClaims(r).UserID, in.Name)
	if !collabError(w, e) {
		write(w, 201, v)
	}
}
func (h *Handler) issueMembership(w http.ResponseWriter, r *http.Request, user, team string) { // Concrete module owns cookie signing; handlers never construct claims from invitation input.
	module, ok := h.identity.(interface {
		ForMembership(context.Context, string, string) (identity.Session, string, error)
	})
	if !ok {
		fail(w, 500, "Não foi possível iniciar a sessão.")
		return
	}
	session, token, err := module.ForMembership(r.Context(), user, team)
	if collabError(w, err) {
		return
	}
	h.setCookie(w, r, token, int((12 * time.Hour).Seconds()))
	write(w, 200, session)
}
func (h *Handler) selectTeam(w http.ResponseWriter, r *http.Request) {
	h.issueMembership(w, r, currentClaims(r).UserID, r.PathValue("teamID"))
}
func (h *Handler) teamMembers(w http.ResponseWriter, r *http.Request) {
	v, e := h.collaboration.Members(r.Context(), currentClaims(r).UserID, r.PathValue("teamID"))
	if !collabError(w, e) {
		write(w, 200, map[string]any{"members": v})
	}
}
func (h *Handler) removeMember(w http.ResponseWriter, r *http.Request) {
	e := h.collaboration.RemoveMember(r.Context(), currentClaims(r).UserID, r.PathValue("teamID"), r.PathValue("userID"))
	if !collabError(w, e) {
		w.WriteHeader(204)
	}
}
func (h *Handler) listInvitations(w http.ResponseWriter, r *http.Request) {
	v, e := h.collaboration.Invitations(r.Context(), currentClaims(r).UserID, r.PathValue("teamID"))
	if !collabError(w, e) {
		write(w, 200, map[string]any{"invitations": v})
	}
}
func (h *Handler) inviteMember(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email string `json:"email"`
		Role  string `json:"role"`
	}
	if !decode(w, r, &in) {
		return
	}
	v, e := h.collaboration.Invite(r.Context(), currentClaims(r).UserID, r.PathValue("teamID"), in.Email, in.Role)
	if !collabError(w, e) {
		write(w, 201, v)
	}
}
func (h *Handler) revokeInvitation(w http.ResponseWriter, r *http.Request) {
	e := h.collaboration.RevokeInvitation(r.Context(), currentClaims(r).UserID, r.PathValue("teamID"), r.PathValue("invitationID"))
	if !collabError(w, e) {
		w.WriteHeader(204)
	}
}
func (h *Handler) previewInvitation(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token string `json:"token"`
	}
	if !decode(w, r, &in) {
		return
	}
	v, e := h.collaboration.PreviewInvitation(r.Context(), in.Token)
	if collabError(w, e) {
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	write(w, 200, v)
}
func (h *Handler) acceptInvitation(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token    string `json:"token"`
		Name     string `json:"name"`
		Password string `json:"password"`
	}
	if !decode(w, r, &in) {
		return
	}
	user := ""
	if session, ok := h.optionalSession(r); ok {
		user = session.User.ID
	}
	u, team, e := h.collaboration.Accept(r.Context(), in.Token, user, in.Name, in.Password)
	if collabError(w, e) {
		return
	}
	h.issueMembership(w, r, u, team)
}
func (h *Handler) teamPosts(w http.ResponseWriter, r *http.Request) {
	claims := currentClaims(r)
	ids, err := h.collaboration.VisiblePostIDs(r.Context(), claims.UserID, claims.TenantID)
	if collabError(w, err) {
		return
	}
	posts := []domain.Post{}
	for _, id := range ids {
		p, e := h.editorial.Post(r.Context(), claims.TenantID, id)
		if collabError(w, e) {
			return
		}
		posts = append(posts, p)
	}
	write(w, 200, map[string]any{"posts": posts})
}
func roundJSON(round collaboration.Round) map[string]any {
	return map[string]any{"id": round.ID, "number": round.Number, "policy": round.Policy, "visibility": round.Visibility, "post": canonicalPost(round.Snapshot), "participants": round.Participants, "decisions": round.Decisions, "comments": round.Comments, "result": round.Result, "createdAt": round.CreatedAt, "closedAt": round.ClosedAt}
}
func (h *Handler) listRounds(w http.ResponseWriter, r *http.Request) {
	c := currentClaims(r)
	rounds, e := h.collaboration.Rounds(r.Context(), c.UserID, c.TenantID, r.PathValue("postID"))
	if collabError(w, e) {
		return
	}
	out := []map[string]any{}
	for _, round := range rounds {
		out = append(out, roundJSON(round))
	}
	write(w, 200, map[string]any{"rounds": out})
}
func (h *Handler) startRound(w http.ResponseWriter, r *http.Request) {
	var in collaboration.RoundInput
	if !decode(w, r, &in) {
		return
	}
	c := currentClaims(r)
	v, e := h.collaboration.StartRound(r.Context(), c.UserID, c.TenantID, r.PathValue("postID"), in)
	if !collabError(w, e) {
		write(w, 201, roundJSON(v))
	}
}
func (h *Handler) setCycle(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Cycle string `json:"cycle"`
	}
	if !decode(w, r, &in) {
		return
	}
	c := currentClaims(r)
	e := h.collaboration.SetCycle(r.Context(), c.UserID, c.TenantID, r.PathValue("postID"), in.Cycle)
	if !collabError(w, e) {
		w.WriteHeader(204)
	}
}
func (h *Handler) roundDecision(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Decision string `json:"decision"`
		Reason   string `json:"reason"`
	}
	if !decode(w, r, &in) {
		return
	}
	c := currentClaims(r)
	e := h.collaboration.Decide(r.Context(), c.UserID, c.TenantID, r.PathValue("roundID"), in.Decision, in.Reason)
	if !collabError(w, e) {
		w.WriteHeader(204)
	}
}
func (h *Handler) roundComment(w http.ResponseWriter, r *http.Request) {
	var in struct {
		PieceID string `json:"pieceId"`
		Text    string `json:"text"`
	}
	if !decode(w, r, &in) {
		return
	}
	c := currentClaims(r)
	e := h.collaboration.AddRoundComment(r.Context(), c.UserID, c.TenantID, r.PathValue("roundID"), in.PieceID, strings.TrimSpace(in.Text))
	if !collabError(w, e) {
		w.WriteHeader(204)
	}
}
