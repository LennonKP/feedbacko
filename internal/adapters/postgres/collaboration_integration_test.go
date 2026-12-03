package postgres_test

import (
	"context"
	"errors"
	"feedbacko/internal/adapters/postgres"
	"feedbacko/internal/collaboration"
	"feedbacko/internal/domain"
	"feedbacko/internal/identity"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type fixture struct {
	pool      *pgxpool.Pool
	repo      *postgres.CollaborationRepository
	service   *collaboration.Service
	editorial *postgres.EditorialRepository
	owner     string
	team      collaboration.Team
}

func setup(t *testing.T) *fixture {
	t.Helper()
	ctx := context.Background()
	pool := isolatedDatabase(t)
	var err error
	owner := uuid.NewString()
	_, err = pool.Exec(ctx, `INSERT INTO users(id,name,email,password_hash) VALUES($1,'Marina',$2,'test-only')`, owner, owner+"@example.com")
	if err != nil {
		t.Fatal(err)
	}
	_, err = pool.Exec(ctx, `INSERT INTO subscriptions(user_id,plan_code) VALUES($1,'individual')`, owner)
	if err != nil {
		t.Fatal(err)
	}

	repo := postgres.NewCollaborationRepository(pool)
	f := &fixture{pool: pool, repo: repo, service: collaboration.New(repo, "test-secret-with-at-least-32-characters", "https://feedbacko.example"), editorial: postgres.NewEditorialRepository(pool), owner: owner}
	f.team, err = repo.CreateTeam(ctx, owner, "Time da Marina")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Exec(ctx, `DELETE FROM tenants WHERE owner_id=$1`, owner)
		pool.Exec(ctx, `DELETE FROM subscriptions WHERE user_id=$1`, owner)
		pool.Exec(ctx, `DELETE FROM users WHERE id=$1`, owner)
		pool.Close()
	})
	return f
}

type captureMail struct {
	msg  collaboration.Mail
	fail bool
}

func (m *captureMail) Send(_ context.Context, msg collaboration.Mail) error {
	m.msg = msg
	if m.fail {
		return errors.New("offline")
	}
	return nil
}
func (f *fixture) invite(t *testing.T, email, role string) (collaboration.Invitation, string) {
	t.Helper()
	i, err := f.service.Invite(context.Background(), f.owner, f.team.ID, email, role)
	if err != nil {
		t.Fatal(err)
	}
	mailer := &captureMail{}
	if err = f.service.DeliverOne(context.Background(), mailer); err != nil {
		t.Fatal(err)
	}
	matches := regexp.MustCompile(`convite#([A-Za-z0-9_-]{43})`).FindStringSubmatch(mailer.msg.Text)
	if len(matches) != 2 {
		t.Fatal("invitation token missing from delivered email")
	}
	return i, matches[1]
}
func (f *fixture) post(t *testing.T) domain.Post {
	t.Helper()
	ctx := context.Background()
	var client, category string
	if err := f.pool.QueryRow(ctx, `SELECT id::text FROM clients WHERE tenant_id=$1 LIMIT 1`, f.team.ID).Scan(&client); err != nil {
		t.Fatal(err)
	}
	if err := f.pool.QueryRow(ctx, `SELECT id::text FROM categories WHERE tenant_id=$1 LIMIT 1`, f.team.ID).Scan(&category); err != nil {
		t.Fatal(err)
	}
	p := domain.Post{ID: uuid.NewString(), TenantID: f.team.ID, ClientID: client, CategoryID: category, Title: "Campanha", Status: "draft", DeliveryAt: time.Now(), CreatedAt: time.Now(), UpdatedAt: time.Now(), Pieces: []domain.Piece{{ID: uuid.NewString(), Position: 1, ObjectKey: uuid.NewString() + ".png", MediaPath: "/api/media/test.png", MediaType: "image/png"}}}
	p.Pieces[0].MediaPath = "/api/media/" + p.Pieces[0].ObjectKey
	if err := f.editorial.SavePost(ctx, p); err != nil {
		t.Fatal(err)
	}
	return p
}
func TestInvitationSignupMembershipAndRevocation(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	email := uuid.NewString() + "@example.com"
	i, token := f.invite(t, email, "reviewer")
	preview, err := f.service.PreviewInvitation(ctx, token)
	if err != nil || preview.Status != "pending" {
		t.Fatalf("preview: %#v %v", preview, err)
	}
	// Opening the invitation does not create a user or consume it.
	var exists bool
	f.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE email=$1)`, email).Scan(&exists)
	if exists {
		t.Fatal("preview created account")
	}
	if _, _, err = f.service.Accept(ctx, token, f.owner, "", ""); !errors.Is(err, collaboration.ErrForbidden) {
		t.Fatalf("wrong email accepted: %v", err)
	}
	user, team, err := f.service.Accept(ctx, token, "", "Ana", "uma-senha-segura-123")
	if err != nil {
		t.Fatal(err)
	}
	defer f.pool.Exec(ctx, `DELETE FROM users WHERE id=$1`, user)
	if team != f.team.ID {
		t.Fatal("wrong team")
	}
	account, err := f.repo.Account(ctx, user)
	if err != nil || account.Plan != nil || account.CanCreate {
		t.Fatalf("guest got a subscription: %#v %v", account, err)
	}
	if _, err = f.repo.CreateTeam(ctx, user, "Forbidden"); !errors.Is(err, collaboration.ErrPlanRequired) {
		t.Fatalf("guest created own team: %v", err)
	}
	if _, _, err = f.service.Accept(ctx, token, user, "", ""); err != nil {
		t.Fatalf("repeated accept not idempotent: %v", err)
	}
	if _, _, err = f.service.Accept(ctx, token, "", "Ana", "uma-senha-segura-123"); !errors.Is(err, collaboration.ErrConflict) {
		t.Fatalf("anonymous replay: %v", err)
	}
	auth := identity.New("test-secret", postgres.NewIdentityRepository(f.pool))
	session, _, err := auth.Login(ctx, email, "uma-senha-segura-123")
	if err != nil || session.Tenant.Role != "reviewer" {
		t.Fatalf("guest login: %#v %v", session, err)
	}
	if err = f.repo.RemoveMember(ctx, f.owner, team, user); err != nil {
		t.Fatal(err)
	}
	if _, _, err = auth.ForMembership(ctx, user, team); err == nil {
		t.Fatal("removed member issued team session")
	}
	// A user without any teams can still log in to accept another invitation.
	if session, _, err = auth.Login(ctx, email, "uma-senha-segura-123"); err != nil || session.Tenant.ID != "" {
		t.Fatalf("teamless login: %#v %v", session, err)
	}
	invitations, err := f.repo.Invitations(ctx, f.owner, team)
	if err != nil || invitations[0].ID != i.ID {
		t.Fatalf("invitations: %v", err)
	}
}
func TestRoundsDeriveDecisionsAndFreezeContent(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	_, token := f.invite(t, uuid.NewString()+"@example.com", "reviewer")
	reviewer, _, err := f.service.Accept(ctx, token, "", "Ana", "uma-senha-segura-123")
	if err != nil {
		t.Fatal(err)
	}
	p := f.post(t)
	oldKey := p.Pieces[0].ObjectKey
	round, err := f.repo.StartRound(ctx, f.owner, f.team.ID, p.ID, collaboration.RoundInput{Policy: "specific", Approvers: []string{reviewer}, Visibility: "specific"})
	if err != nil {
		t.Fatal(err)
	}
	if err = f.repo.Decide(ctx, f.owner, f.team.ID, round.ID, "approved", ""); !errors.Is(err, collaboration.ErrForbidden) {
		t.Fatalf("non approver voted: %v", err)
	}
	for _, decision := range []string{"approved", "changes_requested", "approved"} {
		if err = f.repo.Decide(ctx, reviewer, f.team.ID, round.ID, decision, "parecer"); err != nil {
			t.Fatal(err)
		}
	}
	rounds, err := f.repo.Rounds(ctx, reviewer, f.team.ID, p.ID)
	if err != nil || rounds[0].Result != "approved" || len(rounds[0].Decisions) != 3 {
		t.Fatalf("history: %#v %v", rounds, err)
	}
	if err = f.repo.AddRoundComment(ctx, reviewer, f.team.ID, round.ID, p.Pieces[0].ID, "Comentário depois de aprovado"); err != nil {
		t.Fatal(err)
	}
	allowed, err := f.repo.MediaAllowed(ctx, reviewer, f.team.ID, p.Pieces[0].ObjectKey, "")
	if err != nil || !allowed {
		t.Fatalf("media authorization: %v %v", allowed, err)
	}
	if allowed, err = f.repo.MediaAllowed(ctx, "", "", p.Pieces[0].ObjectKey, ""); err != nil || allowed {
		t.Fatalf("anonymous media: %v %v", allowed, err)
	}
	if err = f.repo.SetCycle(ctx, f.owner, f.team.ID, p.ID, "draft"); err != nil {
		t.Fatal(err)
	}
	p.Title = "Nova campanha"
	p.Pieces = []domain.Piece{}
	if err = f.editorial.SaveDraft(ctx, p); err != nil {
		t.Fatal(err)
	}
	rounds, err = f.repo.Rounds(ctx, f.owner, f.team.ID, p.ID)
	if err != nil || rounds[0].Snapshot.Title != "Campanha" || len(rounds[0].Snapshot.Pieces) != 1 {
		t.Fatalf("snapshot mutated: %#v %v", rounds, err)
	}
	if retained, err := f.repo.RetainBlob(ctx, oldKey); err != nil || !retained {
		t.Fatalf("historical blob not retained: %v %v", retained, err)
	}
	if err = f.repo.Decide(ctx, reviewer, f.team.ID, round.ID, "changes_requested", ""); !errors.Is(err, collaboration.ErrConflict) {
		t.Fatalf("closed round accepted decision: %v", err)
	}
	// New content starts another round; approval from the previous version is not inherited.
	p.Pieces = []domain.Piece{{ID: uuid.NewString(), Position: 1, ObjectKey: uuid.NewString() + ".png", MediaType: "image/png"}}
	if err = f.editorial.SaveDraft(ctx, p); err != nil {
		t.Fatal(err)
	}
	next, err := f.repo.StartRound(ctx, f.owner, f.team.ID, p.ID, collaboration.RoundInput{Policy: "specific", Approvers: []string{reviewer}, Visibility: "team"})
	if err != nil {
		t.Fatal(err)
	}
	if next.Number != 2 || next.Result != "pending" || len(next.Decisions) != 0 {
		t.Fatalf("new round inherited approval: %#v", next)
	}
	rounds, err = f.repo.Rounds(ctx, f.owner, f.team.ID, p.ID)
	if err != nil || len(rounds) != 2 || rounds[1].Result != "approved" || len(rounds[1].Decisions) != 3 {
		t.Fatalf("previous round history lost: %#v %v", rounds, err)
	}
	if err = f.repo.SetCycle(ctx, f.owner, f.team.ID, p.ID, "closed"); err != nil {
		t.Fatal(err)
	}
	if err = f.repo.Decide(ctx, reviewer, f.team.ID, next.ID, "approved", ""); !errors.Is(err, collaboration.ErrConflict) {
		t.Fatalf("closed delivery accepted decision: %v", err)
	}
	if err = f.repo.SetCycle(ctx, f.owner, f.team.ID, p.ID, "sent"); err != nil {
		t.Fatal(err)
	}
	if err = f.repo.Decide(ctx, reviewer, f.team.ID, next.ID, "approved", ""); err != nil {
		t.Fatal(err)
	}

}
func TestUnlimitedTeamsConcurrentAndOwnerPlan(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	var count atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := f.repo.CreateTeam(ctx, f.owner, "Mais um time")
			if err == nil {
				count.Add(1)
			} else {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if count.Load() != 32 {
		t.Fatalf("unexpected commercial quota: %d new teams", count.Load())
	}
	account, err := f.repo.Account(ctx, f.owner)
	if err != nil || !account.CanCreate || account.OwnedTeams != 33 {
		t.Fatalf("unlimited account: %#v %v", account, err)
	}
	other := uuid.NewString()
	f.pool.Exec(ctx, `INSERT INTO users(id,name,email,password_hash) VALUES($1,'Outra pessoa',$2,'test')`, other, other+"@example.com")
	defer f.pool.Exec(ctx, `DELETE FROM users WHERE id=$1`, other)
	if err := f.repo.RemoveMember(ctx, other, f.team.ID, f.owner); !errors.Is(err, collaboration.ErrForbidden) {
		t.Fatalf("outsider changed membership: %v", err)
	}
}

// Each integration test owns a schema, including its mail queue and migration history.
func isolatedDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires disposable TEST_DATABASE_URL")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	schema := "test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err = admin.Exec(ctx, `CREATE SCHEMA `+schema); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	config.ConnConfig.RuntimeParams["search_path"] = schema + ",public"
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close(); admin.Exec(ctx, `DROP SCHEMA `+schema+` CASCADE`); admin.Close() })
	files, err := os.ReadDir("../../db/migrations")
	if err != nil {
		files, err = os.ReadDir("../../../db/migrations")
	}
	if err != nil {
		t.Fatal(err)
	}
	directory := "../../db/migrations"
	if _, err = os.Stat(directory); err != nil {
		directory = "../../../db/migrations"
	}
	for _, file := range files {
		if !strings.HasSuffix(file.Name(), ".sql") {
			continue
		}
		sql, err := os.ReadFile(directory + "/" + file.Name())
		if err != nil {
			t.Fatal(err)
		}
		if _, err = pool.Exec(ctx, string(sql)); err != nil {
			t.Fatalf("migration %s: %v", file.Name(), err)
		}
	}
	return pool
}

func TestExistingAccountInvitationExpiryAndMailRetry(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	user := uuid.NewString()
	email := user + "@example.com"
	if _, err := f.pool.Exec(ctx, `INSERT INTO users(id,name,email,password_hash) VALUES($1,'Conta existente',$2,'unchanged-hash')`, user, email); err != nil {
		t.Fatal(err)
	}
	invitation, err := f.service.Invite(ctx, f.owner, f.team.ID, email, "creator")
	if err != nil {
		t.Fatal(err)
	}
	mailer := &captureMail{fail: true}
	if err = f.service.DeliverOne(ctx, mailer); err == nil {
		t.Fatal("delivery failure disappeared")
	}
	matches := regexp.MustCompile(`convite#([A-Za-z0-9_-]{43})`).FindStringSubmatch(mailer.msg.Text)
	if len(matches) != 2 {
		t.Fatal("missing delivered credential")
	}
	token := matches[1]
	var payload []byte
	var sent bool
	if err = f.pool.QueryRow(ctx, `SELECT o.payload,i.sent_at IS NOT NULL FROM mail_outbox o JOIN team_invitations i ON i.id=o.invitation_id WHERE i.id=$1`, invitation.ID).Scan(&payload, &sent); err != nil {
		t.Fatal(err)
	}
	if sent || strings.Contains(string(payload), token) {
		t.Fatal("failed message was marked delivered or bearer token stored in plaintext")
	}
	f.pool.Exec(ctx, `UPDATE mail_outbox SET available_at=now()`)
	mailer.fail = false
	if err = f.service.DeliverOne(ctx, mailer); err != nil {
		t.Fatal(err)
	}
	actual, team, err := f.service.Accept(ctx, token, user, "Ignored name", "ignored password")
	if err != nil || actual != user || team != f.team.ID {
		t.Fatalf("existing account accept: %s %s %v", actual, team, err)
	}
	var hash, name string
	f.pool.QueryRow(ctx, `SELECT name,password_hash FROM users WHERE id=$1`, user).Scan(&name, &hash)
	if hash != "unchanged-hash" || name != "Conta existente" {
		t.Fatal("accept overwrote existing account")
	}
	i, expired := f.invite(t, uuid.NewString()+"@example.com", "reviewer")
	f.pool.Exec(ctx, `UPDATE team_invitations SET expires_at=now()-interval '1 second' WHERE id=$1`, i.ID)
	if _, _, err = f.service.Accept(ctx, expired, "", "Nova pessoa", "uma-senha-segura-123"); !errors.Is(err, collaboration.ErrConflict) {
		t.Fatalf("expired invitation accepted: %v", err)
	}
	i, revoked := f.invite(t, uuid.NewString()+"@example.com", "reviewer")
	if err = f.repo.RevokeInvitation(ctx, f.owner, f.team.ID, i.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err = f.service.Accept(ctx, revoked, "", "Nova pessoa", "uma-senha-segura-123"); !errors.Is(err, collaboration.ErrConflict) {
		t.Fatalf("revoked invitation accepted: %v", err)
	}
}
func TestRestrictedRoundsAndExpiredOwnerPlan(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	_, token := f.invite(t, uuid.NewString()+"@example.com", "reviewer")
	allowed, _, err := f.service.Accept(ctx, token, "", "Pessoa designada", "uma-senha-segura-123")
	if err != nil {
		t.Fatal(err)
	}
	_, token = f.invite(t, uuid.NewString()+"@example.com", "creator")
	excluded, _, err := f.service.Accept(ctx, token, "", "Outra pessoa", "uma-senha-segura-123")
	if err != nil {
		t.Fatal(err)
	}
	p := f.post(t)
	round, err := f.repo.StartRound(ctx, f.owner, f.team.ID, p.ID, collaboration.RoundInput{Policy: "specific", Approvers: []string{allowed}, Visibility: "specific"})
	if err != nil {
		t.Fatal(err)
	}
	ids, err := f.repo.VisiblePostIDs(ctx, excluded, f.team.ID)
	if err != nil || len(ids) != 0 {
		t.Fatalf("restricted delivery visible: %#v %v", ids, err)
	}
	if _, err = f.repo.Rounds(ctx, excluded, f.team.ID, p.ID); !errors.Is(err, collaboration.ErrNotFound) {
		t.Fatalf("restricted history visible: %v", err)
	}
	if ok, err := f.repo.MediaAllowed(ctx, excluded, f.team.ID, p.Pieces[0].ObjectKey, ""); err != nil || ok {
		t.Fatalf("restricted media visible: %v %v", ok, err)
	}
	share := "test-legacy-area"
	if _, err = f.editorial.EnsureClientShare(ctx, f.team.ID, p.ClientID, share); err != nil {
		t.Fatal(err)
	}
	area, err := f.editorial.ClientArea(ctx, share)
	if err != nil || len(area.Posts) != 0 {
		t.Fatalf("legacy link exposed managed post: %#v %v", area, err)
	}
	if _, err = f.editorial.ReviewPostInClientArea(ctx, share, p.ID); err == nil {
		t.Fatal("legacy link bypassed membership")
	}
	f.pool.Exec(ctx, `UPDATE subscriptions SET starts_at=now()-interval '2 hours',ends_at=now()-interval '1 hour' WHERE user_id=$1`, f.owner)
	if err = f.repo.Decide(ctx, allowed, f.team.ID, round.ID, "approved", ""); !errors.Is(err, collaboration.ErrForbidden) {
		t.Fatalf("expired plan allowed mutation: %v", err)
	}
	if _, err = f.repo.Rounds(ctx, allowed, f.team.ID, p.ID); err != nil {
		t.Fatalf("expired plan hid history: %v", err)
	}
	if _, err = f.repo.CreateTeam(ctx, f.owner, "Mais um"); !errors.Is(err, collaboration.ErrPlanRequired) {
		t.Fatalf("expired plan created team: %v", err)
	}
}
