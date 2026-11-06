package collaboration

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"feedbacko/internal/identity"
	"fmt"
	"html/template"
	"net/mail"
	"strings"
	"time"
)

type Store interface {
	Writable(context.Context, string, string) (bool, error)
	Teams(context.Context, string) ([]Team, error)
	Members(context.Context, string, string) ([]Member, error)
	Account(context.Context, string) (Account, error)
	CreateTeam(context.Context, string, string) (Team, error)
	RemoveMember(context.Context, string, string, string) error
	SaveInvitation(context.Context, string, string, string, string, []byte, []byte) (Invitation, error)
	Invitations(context.Context, string, string) ([]Invitation, error)
	Invitation(context.Context, []byte) (Invitation, error)
	RevokeInvitation(context.Context, string, string, string) error
	AcceptInvitation(context.Context, []byte, string, string, string) (string, string, error)
	PendingMail(context.Context) (string, []byte, error)
	CompleteMail(context.Context, string, bool) error
	VisiblePostIDs(context.Context, string, string) ([]string, error)
	Rounds(context.Context, string, string, string) ([]Round, error)
	StartRound(context.Context, string, string, string, RoundInput) (Round, error)
	Decide(context.Context, string, string, string, string, string) error
	AddRoundComment(context.Context, string, string, string, string, string) error
	SetCycle(context.Context, string, string, string, string) error
	MediaAllowed(context.Context, string, string, string, string) (bool, error)
	RetainBlob(context.Context, string) (bool, error)
}
type Service struct {
	Mailer Mailer
	Store
	cipher cipher.AEAD
	origin string
}

func New(store Store, secret, origin string) *Service {
	key := sha256.Sum256([]byte(secret + "/invitation-outbox"))
	block, _ := aes.NewCipher(key[:])
	aead, _ := cipher.NewGCM(block)
	return &Service{Store: store, cipher: aead, origin: strings.TrimRight(origin, "/")}
}
func (s *Service) Invite(ctx context.Context, user, team, email, role string) (Invitation, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || len(email) > 254 || (role != "creator" && role != "reviewer") {
		return Invitation{}, ErrInvalid
	}
	tokenBytes := make([]byte, 32)
	if _, err = rand.Read(tokenBytes); err != nil {
		return Invitation{}, err
	}
	token := base64.RawURLEncoding.EncodeToString(tokenBytes)
	hash := sha256.Sum256([]byte(token))
	teams, err := s.Teams(ctx, user)
	if err != nil {
		return Invitation{}, err
	}
	name := ""
	for _, t := range teams {
		if t.ID == team && t.Role == "owner" {
			name = t.Name
		}
	}
	if name == "" {
		return Invitation{}, ErrForbidden
	}
	msg, err := InvitationMail(email, name, s.origin+"/convite#"+token)
	if err != nil {
		return Invitation{}, err
	}
	payload, err := json.Marshal(msg)
	if err != nil {
		return Invitation{}, err
	}
	nonce := make([]byte, s.cipher.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		return Invitation{}, err
	}
	sealed := s.cipher.Seal(nonce, nonce, payload, nil)
	invitation, err := s.SaveInvitation(ctx, user, team, email, role, hash[:], sealed)
	if err == nil && s.Mailer != nil {
		deliveryCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
		defer cancel()
		_ = s.DeliverOne(deliveryCtx, s.Mailer)
	}
	return invitation, err
}
func TokenHash(token string) []byte { sum := sha256.Sum256([]byte(token)); return sum[:] }
func (s *Service) PreviewInvitation(ctx context.Context, token string) (Invitation, error) {
	if len(token) != 43 {
		return Invitation{}, ErrNotFound
	}
	return s.Invitation(ctx, TokenHash(token))
}
func (s *Service) Accept(ctx context.Context, token, user, name, password string) (string, string, error) {
	if len(token) != 43 {
		return "", "", ErrNotFound
	}
	hash := ""
	if user == "" {
		invitation, err := s.Invitation(ctx, TokenHash(token))
		if err != nil {
			return "", "", err
		}
		if invitation.Status != "pending" {
			return "", "", ErrConflict
		}
	}
	if user == "" {
		if len(strings.TrimSpace(name)) < 2 || len(name) > 120 || len(password) < 12 || len(password) > 256 {
			return "", "", ErrInvalid
		}
		var err error
		hash, err = identity.HashPassword(password)
		if err != nil {
			return "", "", err
		}
	}
	return s.AcceptInvitation(ctx, TokenHash(token), user, strings.TrimSpace(name), hash)
}
func (s *Service) DeliverOne(ctx context.Context, mailer Mailer) error {
	id, payload, err := s.PendingMail(ctx)
	if err != nil {
		return err
	}
	if id == "" {
		return nil
	}
	n := s.cipher.NonceSize()
	if len(payload) < n {
		return fmt.Errorf("mensagem inválida")
	}
	plain, err := s.cipher.Open(nil, payload[:n], payload[n:], nil)
	if err != nil {
		return err
	}
	var msg Mail
	if err = json.Unmarshal(plain, &msg); err != nil {
		return err
	}
	sendErr := mailer.Send(ctx, msg)
	if err = s.CompleteMail(ctx, id, sendErr == nil); err != nil {
		return err
	}
	return sendErr
}
func (s *Service) RunMail(ctx context.Context, mailer Mailer, onError func(error)) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.DeliverOne(ctx, mailer); err != nil {
				onError(err)
			}
		}
	}
}

var inviteTemplate = template.Must(template.New("invitation").Parse(`<!doctype html><html lang="pt-BR"><body style="margin:0;background:#f5f3f0;font-family:Arial,sans-serif;color:#292623"><main style="max-width:520px;margin:32px auto;background:#fff;border-radius:20px;padding:36px"><p style="letter-spacing:3px;color:#755b9b">FEEDBACKO</p><h1 style="font-size:28px;line-height:1.3">Seu próximo projeto tem um espaço aqui.</h1><p>Você recebeu um convite para o time <strong>{{.Team}}</strong>.</p><p>Veja as peças, converse sobre ajustes e acompanhe as aprovações em um só lugar. Sua participação é gratuita e não exige contratar um plano.</p><p style="margin:32px 0"><a href="{{.URL}}" style="display:inline-block;padding:16px 24px;background:#755b9b;color:white;text-decoration:none;border-radius:12px">Conhecer o time e aceitar convite</a></p><p style="font-size:14px;color:#666">O convite vale por 7 dias. Você confirma sua participação na próxima tela. Se não esperava este convite, pode ignorá-lo.</p></main></body></html>`))

func InvitationMail(to, team, url string) (Mail, error) {
	var html bytes.Buffer
	err := inviteTemplate.Execute(&html, struct{ Team, URL string }{team, url})
	return Mail{To: to, Subject: "Convite para " + strings.ReplaceAll(strings.ReplaceAll(team, "\r", " "), "\n", " ") + " no Feedbacko", HTML: html.String(), Text: "Você foi convidado para o time " + team + " no Feedbacko. Sua participação é gratuita. Aceite em: " + url + "\nVálido por 7 dias. Se não esperava este convite, ignore esta mensagem."}, err
}
