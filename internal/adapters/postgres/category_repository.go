package postgres

import (
	"context"
	"errors"
	"fmt"

	"feedbacko/internal/application"
	"feedbacko/internal/domain"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ application.CategoryRepository = (*CategoryRepository)(nil)

type CategoryRepository struct{ pool *pgxpool.Pool }

func NewCategoryRepository(pool *pgxpool.Pool) *CategoryRepository {
	if pool == nil {
		panic("pool postgres é obrigatório")
	}
	return &CategoryRepository{pool: pool}
}

func (r *CategoryRepository) Categories(ctx context.Context, tenantID string) ([]domain.Category, error) {
	rows, err := r.pool.Query(ctx, `SELECT id::text, tenant_id::text, name, created_at FROM categories WHERE tenant_id=$1 ORDER BY lower(name)`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("listar categorias: %w", err)
	}
	defer rows.Close()
	result := []domain.Category{}
	for rows.Next() {
		var category domain.Category
		if err := rows.Scan(&category.ID, &category.TenantID, &category.Name, &category.CreatedAt); err != nil {
			return nil, fmt.Errorf("ler categoria: %w", err)
		}
		result = append(result, category)
	}
	return result, rows.Err()
}

func (r *CategoryRepository) Category(ctx context.Context, tenantID, categoryID string) (domain.Category, error) {
	var category domain.Category
	err := r.pool.QueryRow(ctx, `SELECT id::text, tenant_id::text, name, created_at FROM categories WHERE tenant_id=$1 AND id=$2`, tenantID, categoryID).Scan(&category.ID, &category.TenantID, &category.Name, &category.CreatedAt)
	if err != nil {
		return domain.Category{}, mapNotFound(err)
	}
	return category, nil
}

func (r *CategoryRepository) SaveCategory(ctx context.Context, category domain.Category) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO categories (id, tenant_id, name, created_at) VALUES ($1,$2,$3,$4)`, category.ID, category.TenantID, category.Name, category.CreatedAt)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.ErrConflict
	}
	if err != nil {
		return fmt.Errorf("salvar categoria: %w", err)
	}
	return nil
}
