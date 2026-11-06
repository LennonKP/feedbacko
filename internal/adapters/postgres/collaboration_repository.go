package postgres

import (
	"context"
	"errors"
	"strings"

	"feedbacko/internal/collaboration"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CollaborationRepository struct{ pool *pgxpool.Pool }

func NewCollaborationRepository(pool *pgxpool.Pool) *CollaborationRepository {
	return &CollaborationRepository{pool}
}

var _ collaboration.Store = (*CollaborationRepository)(nil)

func (c *CollaborationRepository) Teams(ctx context.Context, user string) ([]collaboration.Team, error) {
	rows, err := c.pool.Query(ctx, `SELECT t.id::text,t.name,m.role,COALESCE(t.owner_id::text,'') FROM tenants t JOIN tenant_members m ON m.tenant_id=t.id WHERE m.user_id=$1 ORDER BY t.name,t.id`, user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []collaboration.Team{}
	for rows.Next() {
		var t collaboration.Team
		if err = rows.Scan(&t.ID, &t.Name, &t.Role, &t.OwnerID); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
func (c *CollaborationRepository) Members(ctx context.Context, user, team string) ([]collaboration.Member, error) {
	rows, err := c.pool.Query(ctx, `SELECT u.id::text,u.name,u.email,m.role FROM tenant_members m JOIN users u ON u.id=m.user_id WHERE m.tenant_id=$1 AND EXISTS(SELECT 1 FROM tenant_members mine WHERE mine.tenant_id=$1 AND mine.user_id=$2) ORDER BY u.name,u.id`, team, user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []collaboration.Member{}
	for rows.Next() {
		var m collaboration.Member
		if err = rows.Scan(&m.ID, &m.Name, &m.Email, &m.Role); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
func (c *CollaborationRepository) Account(ctx context.Context, user string) (collaboration.Account, error) {
	var a collaboration.Account
	err := c.pool.QueryRow(ctx, `SELECT count(*) FROM tenants WHERE owner_id=$1`, user).Scan(&a.OwnedTeams)
	if err != nil {
		return a, err
	}
	var p collaboration.Plan
	err = c.pool.QueryRow(ctx, `SELECT p.code,p.title,p.max_teams,s.ends_at FROM subscriptions s JOIN plans p ON p.code=s.plan_code WHERE s.user_id=$1 AND s.starts_at<=now() AND (s.ends_at IS NULL OR s.ends_at>now())`, user).Scan(&p.Code, &p.Title, &p.MaxTeams, &a.EndsAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, nil
	}
	if err != nil {
		return a, err
	}
	a.Plan = &p
	a.CanCreate = a.OwnedTeams < p.MaxTeams
	return a, nil
}

// Every membership/review mutation takes the same per-team lock before row locks.
// This also prevents an invitation resend racing an acceptance/removal into a lock cycle.
func lockTeam(ctx context.Context, tx pgx.Tx, team string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,733))`, team)
	return err
}

func activeOwner(ctx context.Context, tx pgx.Tx, user, team string) error {
	var ok bool
	err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM tenants t JOIN subscriptions s ON s.user_id=t.owner_id WHERE t.id=$1 AND t.owner_id=$2 AND s.starts_at<=now() AND(s.ends_at IS NULL OR s.ends_at>now()))`, team, user).Scan(&ok)
	if err != nil {
		return err
	}
	if !ok {
		return collaboration.ErrForbidden
	}
	return nil
}
func (c *CollaborationRepository) CreateTeam(ctx context.Context, user, name string) (collaboration.Team, error) {
	name = strings.TrimSpace(name)
	if len(name) < 2 || len(name) > 100 {
		return collaboration.Team{}, collaboration.ErrInvalid
	}
	tx, err := c.pool.Begin(ctx)
	if err != nil {
		return collaboration.Team{}, err
	}
	defer tx.Rollback(ctx)
	var limit int
	err = tx.QueryRow(ctx, `SELECT p.max_teams FROM subscriptions s JOIN plans p ON p.code=s.plan_code WHERE s.user_id=$1 AND s.starts_at<=now() AND(s.ends_at IS NULL OR s.ends_at>now()) FOR UPDATE OF s`, user).Scan(&limit)
	if errors.Is(err, pgx.ErrNoRows) {
		return collaboration.Team{}, collaboration.ErrLimit
	}
	if err != nil {
		return collaboration.Team{}, err
	}
	var count int
	if err = tx.QueryRow(ctx, `SELECT count(*) FROM tenants WHERE owner_id=$1`, user).Scan(&count); err != nil {
		return collaboration.Team{}, err
	}
	if count >= limit {
		return collaboration.Team{}, collaboration.ErrLimit
	}
	var t collaboration.Team
	err = tx.QueryRow(ctx, `INSERT INTO tenants(name,slug,owner_id) VALUES($1,gen_random_uuid()::text,$2) RETURNING id::text,name,owner_id::text`, name, user).Scan(&t.ID, &t.Name, &t.OwnerID)
	if err != nil {
		return t, err
	}
	t.Role = "owner"
	if _, err = tx.Exec(ctx, `INSERT INTO tenant_members(tenant_id,user_id,role) VALUES($1,$2,'owner')`, t.ID, user); err != nil {
		return t, err
	}
	// Existing editorial forms can be used immediately without obligatory client setup.
	if _, err = tx.Exec(ctx, `INSERT INTO clients(tenant_id,name) VALUES($1,$2)`, t.ID, name); err != nil {
		return t, err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO categories(tenant_id,name) VALUES($1,'Geral')`, t.ID); err != nil {
		return t, err
	}
	return t, tx.Commit(ctx)
}
func (c *CollaborationRepository) RemoveMember(ctx context.Context, user, team, target string) error {
	tx, err := c.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err = lockTeam(ctx, tx, team); err != nil {
		return err
	}
	if err = activeOwner(ctx, tx, user, team); err != nil {
		return err
	}
	if user == target {
		return collaboration.ErrForbidden
	}
	_, err = tx.Exec(ctx, `DELETE FROM tenant_members WHERE tenant_id=$1 AND user_id=$2 AND role<>'owner'`, team, target)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE team_invitations SET revoked_at=now() WHERE tenant_id=$1 AND lower(email)=(SELECT lower(email) FROM users WHERE id=$2) AND accepted_at IS NULL`, team, target)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}
func (c *CollaborationRepository) SaveInvitation(ctx context.Context, user, team, email, role string, hash, payload []byte) (collaboration.Invitation, error) {
	tx, err := c.pool.Begin(ctx)
	if err != nil {
		return collaboration.Invitation{}, err
	}
	defer tx.Rollback(ctx)
	if err = lockTeam(ctx, tx, team); err != nil {
		return collaboration.Invitation{}, err
	}
	if err = activeOwner(ctx, tx, user, team); err != nil {
		return collaboration.Invitation{}, err
	}
	// Serialize invitation creation per team and cap pending invitations and resend frequency.
	if _, err = tx.Exec(ctx, `SELECT id FROM tenants WHERE id=$1 FOR UPDATE`, team); err != nil {
		return collaboration.Invitation{}, err
	}
	var count int
	if err = tx.QueryRow(ctx, `SELECT count(*) FROM team_invitations WHERE tenant_id=$1 AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at>now()`, team).Scan(&count); err != nil {
		return collaboration.Invitation{}, err
	}
	if count >= 100 {
		return collaboration.Invitation{}, collaboration.ErrLimit
	}
	var blocked bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM team_invitations WHERE tenant_id=$1 AND email=$2 AND created_at>now()-interval '1 minute') OR EXISTS(SELECT 1 FROM tenant_members m JOIN users u ON u.id=m.user_id WHERE m.tenant_id=$1 AND lower(u.email)=$2)`, team, email).Scan(&blocked); err != nil {
		return collaboration.Invitation{}, err
	}
	if blocked {
		return collaboration.Invitation{}, collaboration.ErrConflict
	}
	if _, err = tx.Exec(ctx, `UPDATE team_invitations SET revoked_at=now() WHERE tenant_id=$1 AND email=$2 AND accepted_at IS NULL AND revoked_at IS NULL`, team, email); err != nil {
		return collaboration.Invitation{}, err
	}
	var i collaboration.Invitation
	err = tx.QueryRow(ctx, `INSERT INTO team_invitations(tenant_id,email,role,token_hash,invited_by,expires_at) VALUES($1,$2,$3,$4,$5,now()+interval '7 days') RETURNING id::text,email,role,expires_at`, team, email, role, hash, user).Scan(&i.ID, &i.Email, &i.Role, &i.ExpiresAt)
	if err != nil {
		return i, err
	}
	i.TeamID = team
	i.Status = "pending"
	if _, err = tx.Exec(ctx, `INSERT INTO mail_outbox(invitation_id,payload) VALUES($1,$2)`, i.ID, payload); err != nil {
		return i, err
	}
	return i, tx.Commit(ctx)
}

const invitationSelect = `SELECT i.id::text,i.tenant_id::text,t.name,u.name,i.email,i.role,i.expires_at,CASE WHEN i.revoked_at IS NOT NULL THEN 'revoked' WHEN i.accepted_at IS NOT NULL THEN 'accepted' WHEN i.expires_at<=now() THEN 'expired' ELSE 'pending' END,i.sent_at FROM team_invitations i JOIN tenants t ON t.id=i.tenant_id JOIN users u ON u.id=i.invited_by `

func scanInvitation(row rowScanner) (collaboration.Invitation, error) {
	var i collaboration.Invitation
	err := row.Scan(&i.ID, &i.TeamID, &i.TeamName, &i.Inviter, &i.Email, &i.Role, &i.ExpiresAt, &i.Status, &i.SentAt)
	if errors.Is(err, pgx.ErrNoRows) {
		err = collaboration.ErrNotFound
	}
	return i, err
}
func (c *CollaborationRepository) Invitations(ctx context.Context, user, team string) ([]collaboration.Invitation, error) {
	rows, err := c.pool.Query(ctx, invitationSelect+` WHERE i.tenant_id=$1 AND t.owner_id=$2 ORDER BY i.created_at DESC LIMIT 100`, team, user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []collaboration.Invitation{}
	for rows.Next() {
		i, e := scanInvitation(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, i)
	}
	return out, rows.Err()
}
func (c *CollaborationRepository) Invitation(ctx context.Context, hash []byte) (collaboration.Invitation, error) {
	return scanInvitation(c.pool.QueryRow(ctx, invitationSelect+` WHERE i.token_hash=$1`, hash))
}
func (c *CollaborationRepository) RevokeInvitation(ctx context.Context, user, team, id string) error {
	res, err := c.pool.Exec(ctx, `UPDATE team_invitations i SET revoked_at=now() FROM tenants t WHERE i.tenant_id=t.id AND t.owner_id=$1 AND t.id=$2 AND i.id=$3 AND i.accepted_at IS NULL`, user, team, id)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return collaboration.ErrNotFound
	}
	return nil
}
func (c *CollaborationRepository) AcceptInvitation(ctx context.Context, hash []byte, user, name, passwordHash string) (string, string, error) {
	tx, err := c.pool.Begin(ctx)
	if err != nil {
		return "", "", err
	}
	defer tx.Rollback(ctx)
	var id, team, email, role, status, acceptedBy string
	if err = tx.QueryRow(ctx, `SELECT tenant_id::text FROM team_invitations WHERE token_hash=$1`, hash).Scan(&team); err != nil {
		return "", "", collaboration.ErrNotFound
	}
	if err = lockTeam(ctx, tx, team); err != nil {
		return "", "", err
	}

	err = tx.QueryRow(ctx, `SELECT id::text,tenant_id::text,email,role,CASE WHEN revoked_at IS NOT NULL THEN 'revoked' WHEN accepted_at IS NOT NULL THEN 'accepted' WHEN expires_at<=now() THEN 'expired' ELSE 'pending' END,COALESCE(accepted_by::text,'') FROM team_invitations WHERE token_hash=$1 FOR UPDATE`, hash).Scan(&id, &team, &email, &role, &status, &acceptedBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", collaboration.ErrNotFound
	}
	if err != nil {
		return "", "", err
	}
	if status == "accepted" && user != "" && user == acceptedBy {
		return user, team, nil
	}
	if status != "pending" {
		return "", "", collaboration.ErrConflict
	}
	var active bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM tenants t JOIN subscriptions s ON s.user_id=t.owner_id WHERE t.id=$1 AND s.starts_at<=now() AND(s.ends_at IS NULL OR s.ends_at>now()))`, team).Scan(&active); err != nil {
		return "", "", err
	}
	if !active {
		return "", "", collaboration.ErrForbidden
	}
	// Serialize creation by email even when two different invitations are accepted concurrently.
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, email); err != nil {
		return "", "", err
	}
	if user == "" {
		var exists bool
		if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE lower(email)=$1)`, email).Scan(&exists); err != nil {
			return "", "", err
		}
		if exists {
			return "", "", collaboration.ErrConflict
		}
		if passwordHash == "" {
			return "", "", collaboration.ErrInvalid
		}
		err = tx.QueryRow(ctx, `INSERT INTO users(name,email,password_hash) VALUES($1,$2,$3) RETURNING id::text`, name, email, passwordHash).Scan(&user)
		if err != nil {
			return "", "", err
		}
	} else {
		var actual string
		if err = tx.QueryRow(ctx, `SELECT lower(email) FROM users WHERE id=$1`, user).Scan(&actual); err != nil {
			return "", "", err
		}
		if actual != email {
			return "", "", collaboration.ErrForbidden
		}
	}
	if _, err = tx.Exec(ctx, `INSERT INTO tenant_members(tenant_id,user_id,role) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, team, user, role); err != nil {
		return "", "", err
	}
	if _, err = tx.Exec(ctx, `UPDATE team_invitations SET accepted_at=now(),accepted_by=$1 WHERE id=$2`, user, id); err != nil {
		return "", "", err
	}
	return user, team, tx.Commit(ctx)
}
func (c *CollaborationRepository) PendingMail(ctx context.Context) (string, []byte, error) {
	var id string
	var payload []byte
	err := c.pool.QueryRow(ctx, `UPDATE mail_outbox SET attempts=attempts+1,available_at=now()+interval '1 minute'*LEAST(60,attempts+1) WHERE id=(SELECT o.id FROM mail_outbox o JOIN team_invitations i ON i.id=o.invitation_id WHERE o.delivered_at IS NULL AND o.available_at<=now() AND i.revoked_at IS NULL AND i.accepted_at IS NULL AND i.expires_at>now() ORDER BY o.available_at FOR UPDATE OF o SKIP LOCKED LIMIT 1) RETURNING id::text,payload`).Scan(&id, &payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil, nil
	}
	return id, payload, err
}
func (c *CollaborationRepository) CompleteMail(ctx context.Context, id string, success bool) error {
	if !success {
		return nil
	}
	_, err := c.pool.Exec(ctx, `WITH sent AS(UPDATE mail_outbox SET delivered_at=now(),payload='\x'::bytea WHERE id=$1 RETURNING invitation_id) UPDATE team_invitations SET sent_at=now() WHERE id=(SELECT invitation_id FROM sent)`, id)
	return err
}
func (c *CollaborationRepository) RetainBlob(ctx context.Context, key string) (bool, error) {
	var retain bool
	err := c.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM round_files WHERE object_key=$1)`, key).Scan(&retain)
	return retain, err
}

func (c *CollaborationRepository) Writable(ctx context.Context, user, team string) (bool, error) {
	var ok bool
	err := c.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM tenants t JOIN subscriptions s ON s.user_id=t.owner_id JOIN tenant_members m ON m.tenant_id=t.id WHERE t.id=$1 AND m.user_id=$2 AND s.starts_at<=now() AND(s.ends_at IS NULL OR s.ends_at>now()))`, team, user).Scan(&ok)
	return ok, err
}
