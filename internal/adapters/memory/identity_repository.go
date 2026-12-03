package memory

import (
	"context"
	"strings"

	"feedbacko/internal/identity"
)

const (
	TestDesignerEmail    = "designer@teste.local"
	TestDesignerPassword = "senha-segura-de-teste"
)

type IdentityRepository struct{ account identity.Account }

func NewIdentityRepository() *IdentityRepository {
	hash, err := identity.HashPassword(TestDesignerPassword)
	if err != nil {
		panic(err)
	}
	tenant := identity.Tenant{ID: "00000000-0000-4000-8000-000000000001", Name: "Estúdio de Teste", Role: "owner", CanWrite: true}
	return &IdentityRepository{account: identity.Account{
		User: identity.User{
			ID:       "00000000-0000-4000-8000-000000000002",
			TenantID: tenant.ID,
			Name:     "Designer de Teste",
			Email:    TestDesignerEmail,
		},
		Tenant:       tenant,
		PasswordHash: hash,
	}}
}

func (r *IdentityRepository) AccountByEmail(_ context.Context, email string) (identity.Account, error) {
	if !strings.EqualFold(r.account.User.Email, strings.TrimSpace(email)) {
		return identity.Account{}, identity.ErrAccountNotFound
	}
	return r.account, nil
}

func (r *IdentityRepository) AccountByMembership(_ context.Context, userID, tenantID string) (identity.Account, error) {
	if r.account.User.ID != userID || r.account.Tenant.ID != tenantID {
		return identity.Account{}, identity.ErrAccountNotFound
	}
	return r.account, nil
}

func (r *IdentityRepository) RemoveAccount() { r.account = identity.Account{} }
