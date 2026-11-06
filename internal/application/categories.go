package application

import (
	"context"
	"strings"
	"time"

	"feedbacko/internal/domain"
)

// Categories owns the tenant-specific classification vocabulary.
type Categories struct{ repository CategoryRepository }

type CategoryUseCases interface {
	List(ctx context.Context, tenantID string) ([]domain.Category, error)
	Create(ctx context.Context, tenantID, name string) (domain.Category, error)
}

type CategoryRepository interface {
	Categories(ctx context.Context, tenantID string) ([]domain.Category, error)
	Category(ctx context.Context, tenantID, categoryID string) (domain.Category, error)
	SaveCategory(ctx context.Context, category domain.Category) error
}

func NewCategories(repository CategoryRepository) *Categories {
	if repository == nil {
		panic("repositório de categorias é obrigatório")
	}
	return &Categories{repository: repository}
}

func (c *Categories) List(ctx context.Context, tenantID string) ([]domain.Category, error) {
	return c.repository.Categories(ctx, tenantID)
}

func (c *Categories) Create(ctx context.Context, tenantID, name string) (domain.Category, error) {
	name = strings.TrimSpace(name)
	if tenantID == "" || len(name) < 2 || len(name) > 80 {
		return domain.Category{}, domain.ErrInvalid
	}
	category := domain.Category{ID: newID("cat"), TenantID: tenantID, Name: name, CreatedAt: time.Now().UTC()}
	if err := c.repository.SaveCategory(ctx, category); err != nil {
		return domain.Category{}, err
	}
	return category, nil
}
