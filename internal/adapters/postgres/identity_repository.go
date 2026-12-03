package postgres

import (
	"context"
	"errors"
	"fmt"

	"feedbacko/internal/identity"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ identity.Repository = (*IdentityRepository)(nil)

type IdentityRepository struct{ pool *pgxpool.Pool }

func NewIdentityRepository(pool *pgxpool.Pool) *IdentityRepository {
	if pool == nil {
		panic("pool postgres é obrigatório")
	}
	return &IdentityRepository{pool: pool}
}

func (r *IdentityRepository) AccountByEmail(ctx context.Context, email string) (identity.Account, error) {
	return scanAccount(r.pool.QueryRow(ctx, accountSelect+`
		WHERE lower(u.email) = lower($1)
		ORDER BY CASE tm.role WHEN 'owner' THEN 1 WHEN 'creator' THEN 2 ELSE 3 END
		LIMIT 1`, email))
}

func (r *IdentityRepository) AccountByMembership(ctx context.Context, userID, tenantID string) (identity.Account, error) {
	return scanAccount(r.pool.QueryRow(ctx, accountSelect+`
		WHERE u.id = $1 AND (t.id = NULLIF($2,'')::uuid OR $2='' AND t.id IS NULL)
		LIMIT 1`, userID, tenantID))
}

const accountSelect = `
	SELECT u.id::text, COALESCE(t.id::text,''), u.name, u.email, u.password_hash, COALESCE(t.name,''), COALESCE(tm.role,''), EXISTS(SELECT 1 FROM subscriptions s WHERE s.user_id=t.owner_id AND s.starts_at<=now() AND(s.ends_at IS NULL OR s.ends_at>now()))
	FROM users u
	LEFT JOIN tenant_members tm ON tm.user_id = u.id
	LEFT JOIN tenants t ON t.id = tm.tenant_id
`

func scanAccount(row pgx.Row) (identity.Account, error) {
	var account identity.Account
	err := row.Scan(
		&account.User.ID,
		&account.User.TenantID,
		&account.User.Name,
		&account.User.Email,
		&account.PasswordHash,
		&account.Tenant.Name,
		&account.Tenant.Role,
		&account.Tenant.CanWrite,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return identity.Account{}, identity.ErrAccountNotFound
	}
	if err != nil {
		return identity.Account{}, fmt.Errorf("buscar conta: %w", err)
	}
	account.Tenant.ID = account.User.TenantID
	return account, nil
}
