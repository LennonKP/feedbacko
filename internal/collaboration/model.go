package collaboration

import (
	"context"
	"errors"
	"feedbacko/internal/domain"
	"time"
)

var ErrForbidden = errors.New("sem permissão para esta ação")
var ErrInvalid = errors.New("dados inválidos")
var ErrConflict = errors.New("a operação não está disponível neste estado")
var ErrNotFound = errors.New("não encontrado")
var ErrPlanRequired = errors.New("é necessário um plano ativo para criar times")
var ErrLimit = errors.New("limite operacional de convites pendentes atingido")

type Team struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Role    string `json:"role"`
	OwnerID string `json:"ownerId"`
}
type Member struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}
type Plan struct {
	Code  string `json:"code"`
	Title string `json:"title"`
}
type Account struct {
	Plan       *Plan      `json:"plan"`
	EndsAt     *time.Time `json:"endsAt"`
	OwnedTeams int        `json:"ownedTeams"`
	CanCreate  bool       `json:"canCreate"`
}
type Invitation struct {
	ID        string     `json:"id"`
	TeamID    string     `json:"teamId"`
	TeamName  string     `json:"teamName"`
	Inviter   string     `json:"inviter"`
	Email     string     `json:"email,omitempty"`
	Role      string     `json:"role"`
	ExpiresAt time.Time  `json:"expiresAt"`
	Status    string     `json:"status"`
	SentAt    *time.Time `json:"sentAt"`
}
type Mail struct {
	To      string
	Subject string
	HTML    string
	Text    string
}
type Mailer interface {
	Send(context.Context, Mail) error
}
type Participant struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Required bool   `json:"required"`
	Active   bool   `json:"active"`
}
type Decision struct {
	Sequence  int64     `json:"sequence"`
	UserID    string    `json:"userId"`
	Author    string    `json:"author"`
	Decision  string    `json:"decision"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"createdAt"`
}
type Comment struct {
	ID        string    `json:"id"`
	PieceID   string    `json:"pieceId"`
	Author    string    `json:"author"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"createdAt"`
}
type Round struct {
	ID           string        `json:"id"`
	Number       int           `json:"number"`
	Policy       string        `json:"policy"`
	Visibility   string        `json:"visibility"`
	Snapshot     domain.Post   `json:"-"`
	CreatedAt    time.Time     `json:"createdAt"`
	ClosedAt     *time.Time    `json:"closedAt"`
	Participants []Participant `json:"participants"`
	Decisions    []Decision    `json:"decisions"`
	Comments     []Comment     `json:"comments"`
	Result       string        `json:"result"`
}
type RoundInput struct {
	Policy     string   `json:"policy"`
	Approvers  []string `json:"approvers"`
	Visibility string   `json:"visibility"`
	Viewers    []string `json:"viewers"`
}

// Result is derived solely from the latest server-ordered decisions per required reviewer.
func Result(participants []Participant, decisions []Decision) string {
	latest := map[string]Decision{}
	for _, d := range decisions {
		if old, ok := latest[d.UserID]; !ok || d.Sequence > old.Sequence {
			latest[d.UserID] = d
		}
	}
	count := 0
	pending := false
	for _, p := range participants {
		if !p.Required {
			continue
		}
		count++
		d, ok := latest[p.ID]
		if ok && d.Decision == "changes_requested" {
			return "changes_requested"
		}
		if !ok || d.Decision != "approved" {
			pending = true
		}
	}
	if count == 0 || pending {
		return "pending"
	}
	return "approved"
}
