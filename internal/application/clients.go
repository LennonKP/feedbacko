package application

import (
	"context"
	"strings"
	"time"

	"feedbacko/internal/domain"
)

func (e *Editorial) Clients(ctx context.Context, tenantID string) ([]domain.Client, error) {
	return e.repository.Clients(ctx, tenantID)
}

func (e *Editorial) Client(ctx context.Context, tenantID, clientID string) (domain.Client, error) {
	return e.repository.Client(ctx, tenantID, clientID)
}

func (e *Editorial) CreateClient(ctx context.Context, tenantID string, input domain.NewClient) (domain.Client, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Contact = strings.TrimSpace(input.Contact)
	if input.Name == "" || len(input.Name) > 160 || len(input.Contact) > 500 {
		return domain.Client{}, domain.ErrInvalid
	}
	client := domain.Client{ID: newID("cli"), TenantID: tenantID, Name: input.Name, Contact: input.Contact, CreatedAt: time.Now().UTC()}
	if err := e.repository.SaveClient(ctx, client); err != nil {
		return domain.Client{}, err
	}
	return client, nil
}

func (e *Editorial) UpdateClient(ctx context.Context, tenantID, clientID string, input domain.NewClient) (domain.Client, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Contact = strings.TrimSpace(input.Contact)
	if input.Name == "" || len(input.Name) > 160 || len(input.Contact) > 500 {
		return domain.Client{}, domain.ErrInvalid
	}
	client, err := e.repository.Client(ctx, tenantID, clientID)
	if err != nil {
		return domain.Client{}, err
	}
	client.Name = input.Name
	client.Contact = input.Contact
	if err := e.repository.UpdateClient(ctx, client); err != nil {
		return domain.Client{}, err
	}
	return client, nil
}

func (e *Editorial) DeleteClient(ctx context.Context, tenantID, clientID string) error {
	keys, err := e.repository.DeleteClient(ctx, tenantID, clientID)
	if err != nil {
		return err
	}
	for _, key := range keys {
		_ = e.media.delete(ctx, key)
	}
	return nil
}

func (e *Editorial) ShareClient(ctx context.Context, tenantID, clientID string) (string, error) {
	if _, err := e.repository.Client(ctx, tenantID, clientID); err != nil {
		return "", err
	}
	token, err := e.repository.EnsureClientShare(ctx, tenantID, clientID, randomToken("cli"))
	if err != nil {
		return "", err
	}
	return "/cliente/" + token, nil
}

func (e *Editorial) ClientArea(ctx context.Context, token string) (domain.ClientArea, error) {
	if strings.TrimSpace(token) == "" {
		return domain.ClientArea{}, domain.ErrNotFound
	}
	return e.repository.ClientArea(ctx, token)
}
