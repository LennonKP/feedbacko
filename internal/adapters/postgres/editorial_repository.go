package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"feedbacko/internal/application"
	"feedbacko/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ application.EditorialRepository = (*EditorialRepository)(nil)

type EditorialRepository struct{ pool *pgxpool.Pool }

func NewEditorialRepository(pool *pgxpool.Pool) *EditorialRepository {
	if pool == nil {
		panic("pool postgres é obrigatório")
	}
	return &EditorialRepository{pool: pool}
}

func (r *EditorialRepository) Clients(ctx context.Context, tenantID string) ([]domain.Client, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT c.id::text, c.tenant_id::text, c.name, COALESCE(c.contact, ''), COUNT(p.id), c.created_at
		FROM clients c
		LEFT JOIN posts p ON p.tenant_id = c.tenant_id AND p.client_id = c.id
		WHERE c.tenant_id = $1
		GROUP BY c.id, c.tenant_id, c.name, c.contact, c.created_at
		ORDER BY c.name`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("listar clientes: %w", err)
	}
	defer rows.Close()
	clients := []domain.Client{}
	for rows.Next() {
		var client domain.Client
		if err := rows.Scan(&client.ID, &client.TenantID, &client.Name, &client.Contact, &client.PostCount, &client.CreatedAt); err != nil {
			return nil, fmt.Errorf("ler cliente: %w", err)
		}
		clients = append(clients, client)
	}
	return clients, rows.Err()
}

func (r *EditorialRepository) Client(ctx context.Context, tenantID, clientID string) (domain.Client, error) {
	var client domain.Client
	err := r.pool.QueryRow(ctx, `
		SELECT c.id::text, c.tenant_id::text, c.name, COALESCE(c.contact, ''), COUNT(p.id), c.created_at
		FROM clients c
		LEFT JOIN posts p ON p.tenant_id = c.tenant_id AND p.client_id = c.id
		WHERE c.tenant_id = $1 AND c.id = $2
		GROUP BY c.id, c.tenant_id, c.name, c.contact, c.created_at`, tenantID, clientID).
		Scan(&client.ID, &client.TenantID, &client.Name, &client.Contact, &client.PostCount, &client.CreatedAt)
	if err != nil {
		return domain.Client{}, mapNotFound(err)
	}
	return client, nil
}

func (r *EditorialRepository) SaveClient(ctx context.Context, client domain.Client) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO clients (id, tenant_id, name, contact, created_at) VALUES ($1, $2, $3, NULLIF($4, ''), $5)`, client.ID, client.TenantID, client.Name, client.Contact, client.CreatedAt)
	if err != nil {
		return fmt.Errorf("salvar cliente: %w", err)
	}
	return nil
}

func (r *EditorialRepository) UpdateClient(ctx context.Context, client domain.Client) error {
	result, err := r.pool.Exec(ctx, `UPDATE clients SET name=$1, contact=NULLIF($2, '') WHERE tenant_id=$3 AND id=$4`, client.Name, client.Contact, client.TenantID, client.ID)
	if err != nil {
		return fmt.Errorf("atualizar cliente: %w", err)
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *EditorialRepository) DeleteClient(ctx context.Context, tenantID, clientID string) ([]string, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("iniciar exclusão do cliente: %w", err)
	}
	defer tx.Rollback(ctx)
	keys, err := objectKeys(ctx, tx, `
		SELECT pc.object_key FROM pieces pc
		JOIN revisions rv ON rv.tenant_id=pc.tenant_id AND rv.id=pc.revision_id
		JOIN posts p ON p.tenant_id=rv.tenant_id AND p.id=rv.post_id
		WHERE p.tenant_id=$1 AND p.client_id=$2 UNION SELECT rf.object_key FROM round_files rf JOIN review_rounds rr ON rr.id=rf.round_id JOIN posts p ON p.id=rr.post_id AND p.tenant_id=rr.tenant_id WHERE p.tenant_id=$1 AND p.client_id=$2`, tenantID, clientID)
	if err != nil {
		return nil, fmt.Errorf("listar arquivos do cliente: %w", err)
	}
	result, err := tx.Exec(ctx, `DELETE FROM clients WHERE tenant_id=$1 AND id=$2`, tenantID, clientID)
	if err != nil {
		return nil, fmt.Errorf("excluir cliente: %w", err)
	}
	if result.RowsAffected() == 0 {
		return nil, domain.ErrNotFound
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("confirmar exclusão do cliente: %w", err)
	}
	return keys, nil
}

func (r *EditorialRepository) EnsureClientShare(ctx context.Context, tenantID, clientID, token string) (string, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("iniciar compartilhamento do cliente: %w", err)
	}
	defer tx.Rollback(ctx)
	var lockedID string
	if err = tx.QueryRow(ctx, `SELECT id::text FROM clients WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, tenantID, clientID).Scan(&lockedID); err != nil {
		return "", mapNotFound(err)
	}
	var existing string
	err = tx.QueryRow(ctx, `SELECT token FROM client_share_links WHERE tenant_id=$1 AND client_id=$2 AND revoked_at IS NULL`, tenantID, clientID).Scan(&existing)
	if err == nil {
		if commitErr := tx.Commit(ctx); commitErr != nil {
			return "", fmt.Errorf("confirmar compartilhamento do cliente: %w", commitErr)
		}
		return existing, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("buscar compartilhamento do cliente: %w", err)
	}
	if _, err = tx.Exec(ctx, `INSERT INTO client_share_links (tenant_id, client_id, token_hash, token) VALUES ($1,$2,digest($3,'sha256'),$3)`, tenantID, clientID, token); err != nil {
		return "", fmt.Errorf("criar compartilhamento do cliente: %w", err)
	}
	if err = tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("confirmar compartilhamento do cliente: %w", err)
	}
	return token, nil
}

func (r *EditorialRepository) ClientArea(ctx context.Context, token string) (domain.ClientArea, error) {
	var tenantID, clientID, clientName string
	err := r.pool.QueryRow(ctx, `
		SELECT c.tenant_id::text, c.id::text, c.name
		FROM client_share_links csl
		JOIN clients c ON c.tenant_id=csl.tenant_id AND c.id=csl.client_id
		WHERE csl.token=$1 AND csl.revoked_at IS NULL`, token).Scan(&tenantID, &clientID, &clientName)
	if err != nil {
		return domain.ClientArea{}, mapNotFound(err)
	}
	posts, err := r.Posts(ctx, tenantID, domain.PostFilter{ClientID: clientID})
	if err != nil {
		return domain.ClientArea{}, err
	}
	area := domain.ClientArea{ClientName: clientName, Posts: []domain.ClientAreaPost{}}
	for _, post := range posts {
		if post.Status == "rascunho" || post.Status == "draft" {
			continue
		}
		var managed bool
		if err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM review_rounds WHERE tenant_id=$1 AND post_id=$2)`, tenantID, post.ID).Scan(&managed); err != nil {
			return domain.ClientArea{}, err
		}
		if managed {
			continue
		}
		area.Posts = append(area.Posts, toClientAreaPost(post))
	}
	return area, nil
}

func (r *EditorialRepository) Posts(ctx context.Context, tenantID string, filter domain.PostFilter) ([]domain.Post, error) {
	rows, err := r.pool.Query(ctx, postSelect+`
		WHERE p.tenant_id = $1
		  AND ($2::uuid IS NULL OR p.client_id = $2)
		  AND ($3::text IS NULL OR state.effective_status = $3)
		  AND ($4::timestamptz IS NULL OR p.created_at >= $4)
		  AND ($5::timestamptz IS NULL OR p.created_at < $5 + INTERVAL '1 day')
		  AND ($6::date IS NULL OR p.delivery_at >= $6)
		  AND ($7::date IS NULL OR p.delivery_at <= $7)
		  AND ($8::text = '' OR
			($8 = 'all') OR
			($8 = 'needs_action' AND p.review_cycle<>'closed' AND state.effective_status IN ('draft','rascunho','changes_requested','ajustes')) OR
			($8 = 'waiting_client' AND p.review_cycle<>'closed' AND state.effective_status IN ('in_review','em_revisao')) OR
			($8 = 'upcoming' AND p.review_cycle<>'closed' AND state.effective_status NOT IN ('approved','aprovado') AND p.delivery_at >= CURRENT_DATE AND p.delivery_at < CURRENT_DATE + INTERVAL '8 days') OR
			($8 = 'overdue' AND p.review_cycle<>'closed' AND state.effective_status NOT IN ('approved','aprovado') AND p.delivery_at < CURRENT_DATE) OR
			($8 = 'approved' AND state.effective_status IN ('approved','aprovado')))
		  AND ($9::uuid IS NULL OR p.category_id = $9)
		ORDER BY p.delivery_at ASC, p.created_at DESC`, tenantID, nullableString(filter.ClientID), nullableStatus(filter.Status), filter.CreatedFrom, filter.CreatedTo, filter.DeliveryFrom, filter.DeliveryTo, filter.View, nullableString(filter.CategoryID))
	if err != nil {
		return nil, fmt.Errorf("listar posts: %w", err)
	}
	posts := []domain.Post{}
	for rows.Next() {
		post, err := scanPost(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("percorrer posts: %w", err)
	}
	rows.Close()
	for index := range posts {
		pieces, err := loadPieces(ctx, r.pool, posts[index].TenantID, posts[index].ID)
		if err != nil {
			return nil, err
		}
		posts[index].Pieces = pieces
	}
	return posts, nil
}

func (r *EditorialRepository) Post(ctx context.Context, tenantID, postID string) (domain.Post, error) {
	post, err := scanPost(r.pool.QueryRow(ctx, postSelect+` WHERE p.tenant_id=$1 AND p.id=$2`, tenantID, postID))
	if err != nil {
		return domain.Post{}, mapNotFound(err)
	}
	post.Pieces, err = loadPieces(ctx, r.pool, tenantID, postID)
	return post, err
}

func (r *EditorialRepository) SavePost(ctx context.Context, post domain.Post) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("iniciar cadastro do post: %w", err)
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `INSERT INTO posts (id, tenant_id, client_id, category_id, title, description, kind, format, status, created_at, updated_at, delivery_at) VALUES ($1,$2,$3,$4,$5,$6,$7,'',$8,$9,$10,$11)`, post.ID, post.TenantID, post.ClientID, post.CategoryID, post.Title, post.Description, post.CategoryName, storageStatus(post.Status), post.CreatedAt, post.UpdatedAt, post.DeliveryAt); err != nil {
		return fmt.Errorf("salvar post: %w", err)
	}
	var revisionID string
	if err = tx.QueryRow(ctx, `INSERT INTO revisions (tenant_id, post_id, number) VALUES ($1,$2,1) RETURNING id::text`, post.TenantID, post.ID).Scan(&revisionID); err != nil {
		return fmt.Errorf("criar revisão: %w", err)
	}
	for _, piece := range post.Pieces {
		if _, err = tx.Exec(ctx, `INSERT INTO pieces (id, tenant_id, revision_id, position, object_key, media_type, headline, caption, palette) VALUES ($1,$2,$3,$4,$5,$6,'',$7,'')`, piece.ID, post.TenantID, revisionID, piece.Position, piece.ObjectKey, piece.MediaType, piece.Description); err != nil {
			return fmt.Errorf("salvar peça: %w", err)
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("confirmar cadastro do post: %w", err)
	}
	return nil
}

func (r *EditorialRepository) DeletePost(ctx context.Context, tenantID, postID string) ([]string, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("iniciar exclusão do post: %w", err)
	}
	defer tx.Rollback(ctx)
	keys, err := objectKeys(ctx, tx, `
		SELECT pc.object_key FROM pieces pc
		JOIN revisions rv ON rv.tenant_id=pc.tenant_id AND rv.id=pc.revision_id
		WHERE rv.tenant_id=$1 AND rv.post_id=$2
 UNION SELECT rf.object_key FROM round_files rf JOIN review_rounds rr ON rr.id=rf.round_id WHERE rr.tenant_id=$1 AND rr.post_id=$2`, tenantID, postID)
	if err != nil {
		return nil, fmt.Errorf("listar arquivos do post: %w", err)
	}
	result, err := tx.Exec(ctx, `DELETE FROM posts WHERE tenant_id=$1 AND id=$2`, tenantID, postID)
	if err != nil {
		return nil, fmt.Errorf("excluir post: %w", err)
	}
	if result.RowsAffected() == 0 {
		return nil, domain.ErrNotFound
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("confirmar exclusão do post: %w", err)
	}
	return keys, nil
}

func (r *EditorialRepository) SaveDraft(ctx context.Context, post domain.Post) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("iniciar atualização do rascunho: %w", err)
	}
	defer tx.Rollback(ctx)
	var revisionID string
	err = tx.QueryRow(ctx, `
		SELECT rv.id::text FROM posts p
		JOIN revisions rv ON rv.tenant_id=p.tenant_id AND rv.post_id=p.id
		WHERE p.tenant_id=$1 AND p.id=$2 AND p.status IN ('draft','rascunho')
		ORDER BY rv.number DESC LIMIT 1 FOR UPDATE OF p`, post.TenantID, post.ID).Scan(&revisionID)
	if err != nil {
		return mapDraftMutationError(ctx, tx, post.TenantID, post.ID, err)
	}
	if _, err = tx.Exec(ctx, `UPDATE posts SET title=$1, description=$2, category_id=$3, kind=$4, delivery_at=$5, updated_at=$6 WHERE tenant_id=$7 AND id=$8`, post.Title, post.Description, post.CategoryID, post.CategoryName, post.DeliveryAt, post.UpdatedAt, post.TenantID, post.ID); err != nil {
		return fmt.Errorf("atualizar rascunho: %w", err)
	}
	if _, err = tx.Exec(ctx, `DELETE FROM pieces WHERE tenant_id=$1 AND revision_id=$2`, post.TenantID, revisionID); err != nil {
		return fmt.Errorf("substituir peças do rascunho: %w", err)
	}
	for _, piece := range post.Pieces {
		if _, err = tx.Exec(ctx, `INSERT INTO pieces (id, tenant_id, revision_id, position, object_key, media_type, headline, caption, palette) VALUES ($1,$2,$3,$4,$5,$6,'',$7,'')`, piece.ID, post.TenantID, revisionID, piece.Position, piece.ObjectKey, piece.MediaType, piece.Description); err != nil {
			return fmt.Errorf("salvar peça do rascunho: %w", err)
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("confirmar atualização do rascunho: %w", err)
	}
	return nil
}

func (r *EditorialRepository) PublishReview(ctx context.Context, tenantID, postID string, updatedAt time.Time) (domain.Post, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Post{}, fmt.Errorf("iniciar publicação da revisão: %w", err)
	}
	defer tx.Rollback(ctx)
	var revisionID string
	err = tx.QueryRow(ctx, `
		SELECT rv.id::text FROM posts p
		JOIN revisions rv ON rv.tenant_id=p.tenant_id AND rv.post_id=p.id
		WHERE p.tenant_id=$1 AND p.id=$2 AND p.status IN ('draft','rascunho','changes_requested','ajustes')
		ORDER BY rv.number DESC LIMIT 1 FOR UPDATE OF p`, tenantID, postID).Scan(&revisionID)
	if err != nil {
		return domain.Post{}, mapDraftMutationError(ctx, tx, tenantID, postID, err)
	}
	var pieceCount int
	if err = tx.QueryRow(ctx, `SELECT COUNT(*) FROM pieces WHERE tenant_id=$1 AND revision_id=$2`, tenantID, revisionID).Scan(&pieceCount); err != nil {
		return domain.Post{}, fmt.Errorf("validar peças da revisão: %w", err)
	}
	if pieceCount == 0 {
		return domain.Post{}, domain.ErrInvalid
	}
	if _, err = tx.Exec(ctx, `UPDATE posts SET status='in_review', updated_at=$1 WHERE tenant_id=$2 AND id=$3`, updatedAt, tenantID, postID); err != nil {
		return domain.Post{}, fmt.Errorf("publicar revisão: %w", err)
	}
	if err = tx.Commit(ctx); err != nil {
		return domain.Post{}, fmt.Errorf("confirmar publicação da revisão: %w", err)
	}
	return r.Post(ctx, tenantID, postID)
}

func (r *EditorialRepository) WithdrawReview(ctx context.Context, tenantID, postID string, updatedAt time.Time) (domain.Post, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Post{}, fmt.Errorf("iniciar retirada da revisão: %w", err)
	}
	defer tx.Rollback(ctx)
	var status string
	if err = tx.QueryRow(ctx, `SELECT status FROM posts WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, tenantID, postID).Scan(&status); err != nil {
		return domain.Post{}, mapNotFound(err)
	}
	if status == "approved" || status == "aprovado" || (status != "in_review" && status != "em_revisao" && status != "changes_requested" && status != "ajustes") {
		return domain.Post{}, domain.ErrForbidden
	}
	if _, err = tx.Exec(ctx, `UPDATE review_links SET revoked_at=$1 WHERE tenant_id=$2 AND revision_id IN (SELECT id FROM revisions WHERE tenant_id=$2 AND post_id=$3) AND revoked_at IS NULL`, updatedAt, tenantID, postID); err != nil {
		return domain.Post{}, fmt.Errorf("revogar link de revisão: %w", err)
	}
	if _, err = tx.Exec(ctx, `UPDATE posts SET status='draft', updated_at=$1 WHERE tenant_id=$2 AND id=$3`, updatedAt, tenantID, postID); err != nil {
		return domain.Post{}, fmt.Errorf("retirar entrega da revisão: %w", err)
	}
	if err = tx.Commit(ctx); err != nil {
		return domain.Post{}, fmt.Errorf("confirmar retirada da revisão: %w", err)
	}
	return r.Post(ctx, tenantID, postID)
}

func (r *EditorialRepository) ReviewPost(ctx context.Context, token string) (domain.Post, error) {
	return loadReviewPost(ctx, r.pool, token, false)
}

func (r *EditorialRepository) ReviewPostInClientArea(ctx context.Context, areaToken, postID string) (domain.Post, error) {
	return loadReviewPostInClientArea(ctx, r.pool, areaToken, postID, false)
}

func (r *EditorialRepository) UpdateReview(ctx context.Context, token string, change func(*domain.Post) error) (domain.Post, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Post{}, fmt.Errorf("iniciar atualização da revisão: %w", err)
	}
	defer tx.Rollback(ctx)
	post, err := loadReviewPost(ctx, tx, token, true)
	if err != nil {
		return domain.Post{}, err
	}
	before := clonePost(post)
	if err := change(&post); err != nil {
		return domain.Post{}, err
	}
	for index, piece := range post.Pieces {
		previous := before.Pieces[index]
		for _, comment := range piece.Comments[len(previous.Comments):] {
			if _, err := tx.Exec(ctx, `INSERT INTO piece_feedback (id, tenant_id, piece_id, reviewer_name, author_role, parent_id, decision, comment, resolved, created_at) VALUES ($1,$2,$3,$4,$5,NULLIF($6,'')::uuid,'pending',$7,$8,$9)`, comment.ID, post.TenantID, piece.ID, comment.Author, storageRole(comment.AuthorRole), comment.ParentID, comment.Text, comment.Resolved, comment.CreatedAt); err != nil {
				return domain.Post{}, fmt.Errorf("salvar comentário: %w", err)
			}
		}
		for commentIndex := 0; commentIndex < len(previous.Comments) && commentIndex < len(piece.Comments); commentIndex++ {
			if piece.Comments[commentIndex].Resolved != previous.Comments[commentIndex].Resolved {
				if _, err := tx.Exec(ctx, `UPDATE piece_feedback SET resolved=$1, resolved_at=CASE WHEN $1 THEN now() ELSE NULL END WHERE tenant_id=$2 AND id=$3`, piece.Comments[commentIndex].Resolved, post.TenantID, piece.Comments[commentIndex].ID); err != nil {
					return domain.Post{}, fmt.Errorf("atualizar comentário: %w", err)
				}
			}
		}
		if piece.Decision != previous.Decision {
			if _, err := tx.Exec(ctx, `INSERT INTO piece_feedback (tenant_id, piece_id, reviewer_name, decision) VALUES ($1,$2,'Cliente',$3)`, post.TenantID, piece.ID, storageDecision(piece.Decision)); err != nil {
				return domain.Post{}, fmt.Errorf("salvar decisão: %w", err)
			}
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE posts SET status=$1, updated_at=$2 WHERE tenant_id=$3 AND id=$4`, storageStatus(post.Status), post.UpdatedAt, post.TenantID, post.ID); err != nil {
		return domain.Post{}, fmt.Errorf("atualizar post: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Post{}, fmt.Errorf("confirmar revisão: %w", err)
	}
	return post, nil
}

func (r *EditorialRepository) UpdateReviewInClientArea(ctx context.Context, areaToken, postID string, change func(*domain.Post) error) (domain.Post, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Post{}, fmt.Errorf("iniciar atualização da área do cliente: %w", err)
	}
	defer tx.Rollback(ctx)
	post, err := loadReviewPostInClientArea(ctx, tx, areaToken, postID, true)
	if err != nil {
		return domain.Post{}, err
	}
	before := clonePost(post)
	if err := change(&post); err != nil {
		return domain.Post{}, err
	}
	for index, piece := range post.Pieces {
		previous := before.Pieces[index]
		for _, comment := range piece.Comments[len(previous.Comments):] {
			if _, err := tx.Exec(ctx, `INSERT INTO piece_feedback (id, tenant_id, piece_id, reviewer_name, author_role, parent_id, decision, comment, resolved, created_at) VALUES ($1,$2,$3,$4,$5,NULLIF($6,'')::uuid,'pending',$7,$8,$9)`, comment.ID, post.TenantID, piece.ID, comment.Author, storageRole(comment.AuthorRole), comment.ParentID, comment.Text, comment.Resolved, comment.CreatedAt); err != nil {
				return domain.Post{}, fmt.Errorf("salvar comentário: %w", err)
			}
		}
		for commentIndex := 0; commentIndex < len(previous.Comments) && commentIndex < len(piece.Comments); commentIndex++ {
			if piece.Comments[commentIndex].Resolved != previous.Comments[commentIndex].Resolved {
				if _, err := tx.Exec(ctx, `UPDATE piece_feedback SET resolved=$1, resolved_at=CASE WHEN $1 THEN now() ELSE NULL END WHERE tenant_id=$2 AND id=$3`, piece.Comments[commentIndex].Resolved, post.TenantID, piece.Comments[commentIndex].ID); err != nil {
					return domain.Post{}, fmt.Errorf("atualizar comentário: %w", err)
				}
			}
		}
		if piece.Decision != previous.Decision {
			if _, err := tx.Exec(ctx, `INSERT INTO piece_feedback (tenant_id, piece_id, reviewer_name, decision) VALUES ($1,$2,'Cliente',$3)`, post.TenantID, piece.ID, storageDecision(piece.Decision)); err != nil {
				return domain.Post{}, fmt.Errorf("salvar decisão: %w", err)
			}
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE posts SET status=$1, updated_at=$2 WHERE tenant_id=$3 AND id=$4`, storageStatus(post.Status), post.UpdatedAt, post.TenantID, post.ID); err != nil {
		return domain.Post{}, fmt.Errorf("atualizar post: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Post{}, fmt.Errorf("confirmar atualização da área do cliente: %w", err)
	}
	return post, nil
}

const postSelect = `
	SELECT p.id::text, p.tenant_id::text, p.client_id::text, c.name, p.category_id::text, category.name, p.title,
	       p.description, p.status, COALESCE(rl.token, ''), p.created_at, p.delivery_at, p.updated_at,p.review_cycle,state.approval_status
	FROM posts p
 LEFT JOIN post_review_state state ON state.tenant_id=p.tenant_id AND state.post_id=p.id
	JOIN clients c ON c.tenant_id=p.tenant_id AND c.id=p.client_id
	JOIN categories category ON category.tenant_id=p.tenant_id AND category.id=p.category_id
	LEFT JOIN LATERAL (
		SELECT links.token FROM revisions rv
		JOIN review_links links ON links.tenant_id=rv.tenant_id AND links.revision_id=rv.id
		WHERE rv.tenant_id=p.tenant_id AND rv.post_id=p.id AND links.revoked_at IS NULL
		ORDER BY rv.number DESC LIMIT 1
	) rl ON true `

type rowScanner interface{ Scan(dest ...any) error }
type database interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

func objectKeys(ctx context.Context, db database, query string, args ...any) ([]string, error) {
	rows, err := db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	keys := []string{}
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			return nil, err
		}
		keys = append(keys, key)
	}
	return keys, rows.Err()
}

func scanPost(row rowScanner) (domain.Post, error) {
	var post domain.Post
	var token string
	err := row.Scan(&post.ID, &post.TenantID, &post.ClientID, &post.ClientName, &post.CategoryID, &post.CategoryName, &post.Title, &post.Description, &post.Status, &token, &post.CreatedAt, &post.DeliveryAt, &post.UpdatedAt, &post.ReviewCycle, &post.ApprovalStatus)
	if err != nil {
		return domain.Post{}, fmt.Errorf("ler post: %w", err)
	}
	post.ReviewToken = token
	if token != "" {
		post.ReviewPath = "/revisao/" + token
	}
	return post, nil
}

func loadReviewPost(ctx context.Context, db database, token string, lock bool) (domain.Post, error) {
	query := postSelect + ` JOIN revisions selected_revision ON selected_revision.tenant_id=p.tenant_id AND selected_revision.post_id=p.id JOIN review_links selected_link ON selected_link.tenant_id=selected_revision.tenant_id AND selected_link.revision_id=selected_revision.id WHERE selected_link.token=$1 AND selected_link.revoked_at IS NULL AND p.status NOT IN ('draft','rascunho') AND NOT EXISTS(SELECT 1 FROM review_rounds managed WHERE managed.tenant_id=p.tenant_id AND managed.post_id=p.id)`
	if lock {
		query += ` FOR UPDATE OF p`
	}
	post, err := scanPost(db.QueryRow(ctx, query, token))
	if err != nil {
		return domain.Post{}, mapNotFound(err)
	}
	post.Pieces, err = loadPieces(ctx, db, post.TenantID, post.ID)
	return post, err
}

func loadReviewPostInClientArea(ctx context.Context, db database, areaToken, postID string, lock bool) (domain.Post, error) {
	query := postSelect + `
		JOIN client_share_links area_link ON area_link.tenant_id=p.tenant_id AND area_link.client_id=p.client_id
		WHERE area_link.token=$1 AND area_link.revoked_at IS NULL AND p.id=$2 AND p.status NOT IN ('draft','rascunho') AND NOT EXISTS(SELECT 1 FROM review_rounds managed WHERE managed.tenant_id=p.tenant_id AND managed.post_id=p.id)`
	if lock {
		query += ` FOR UPDATE OF p`
	}
	post, err := scanPost(db.QueryRow(ctx, query, areaToken, postID))
	if err != nil {
		return domain.Post{}, mapNotFound(err)
	}
	post.Pieces, err = loadPieces(ctx, db, post.TenantID, post.ID)
	return post, err
}

func loadPieces(ctx context.Context, db database, tenantID, postID string) ([]domain.Piece, error) {
	rows, err := db.Query(ctx, `
		SELECT pc.id::text, pc.position, pc.object_key, pc.media_type, pc.caption,
		       COALESCE((SELECT pf.decision FROM piece_feedback pf WHERE pf.tenant_id=pc.tenant_id AND pf.piece_id=pc.id AND pf.decision IN ('approved','changes_requested','aprovado','ajustes') ORDER BY pf.created_at DESC, pf.id DESC LIMIT 1), 'pending')
		FROM pieces pc
		JOIN revisions rv ON rv.tenant_id=pc.tenant_id AND rv.id=pc.revision_id
		WHERE rv.tenant_id=$1 AND rv.post_id=$2
		  AND rv.number=(SELECT MAX(number) FROM revisions WHERE tenant_id=$1 AND post_id=$2)
		ORDER BY pc.position`, tenantID, postID)
	if err != nil {
		return nil, fmt.Errorf("listar peças: %w", err)
	}
	pieces := []domain.Piece{}
	for rows.Next() {
		var piece domain.Piece
		if err := rows.Scan(&piece.ID, &piece.Position, &piece.ObjectKey, &piece.MediaType, &piece.Description, &piece.Decision); err != nil {
			rows.Close()
			return nil, fmt.Errorf("ler peça: %w", err)
		}
		piece.MediaPath = "/api/arquivos/" + piece.ObjectKey
		pieces = append(pieces, piece)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	for index := range pieces {
		comments, err := loadComments(ctx, db, tenantID, pieces[index].ID)
		if err != nil {
			return nil, err
		}
		pieces[index].Comments = comments
	}
	return pieces, nil
}

func loadComments(ctx context.Context, db database, tenantID, pieceID string) ([]domain.Comment, error) {
	rows, err := db.Query(ctx, `SELECT id::text, reviewer_name, author_role, COALESCE(parent_id::text,''), comment, resolved, created_at FROM piece_feedback WHERE tenant_id=$1 AND piece_id=$2 AND comment IS NOT NULL ORDER BY created_at`, tenantID, pieceID)
	if err != nil {
		return nil, fmt.Errorf("listar comentários: %w", err)
	}
	defer rows.Close()
	comments := []domain.Comment{}
	for rows.Next() {
		var comment domain.Comment
		if err := rows.Scan(&comment.ID, &comment.Author, &comment.AuthorRole, &comment.ParentID, &comment.Text, &comment.Resolved, &comment.CreatedAt); err != nil {
			return nil, fmt.Errorf("ler comentário: %w", err)
		}
		comments = append(comments, comment)
	}
	return comments, rows.Err()
}

func mapNotFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}

func mapDraftMutationError(ctx context.Context, db database, tenantID, postID string, err error) error {
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	var exists bool
	if queryErr := db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM posts WHERE tenant_id=$1 AND id=$2)`, tenantID, postID).Scan(&exists); queryErr != nil {
		return queryErr
	}
	if exists {
		return domain.ErrForbidden
	}
	return domain.ErrNotFound
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func storageStatus(status string) string {
	switch status {
	case "rascunho":
		return "draft"
	case "em_revisao":
		return "in_review"
	case "ajustes":
		return "changes_requested"
	case "aprovado":
		return "approved"
	default:
		return status
	}
}

func nullableStatus(status string) any {
	if status == "" {
		return nil
	}
	return storageStatus(status)
}

func storageDecision(decision string) string {
	switch decision {
	case "pendente":
		return "pending"
	case "ajustes":
		return "changes_requested"
	case "aprovado":
		return "approved"
	default:
		return decision
	}
}

func storageRole(role string) string {
	if role == "cliente" {
		return "client"
	}
	return role
}

func clonePost(post domain.Post) domain.Post {
	post.Pieces = append([]domain.Piece(nil), post.Pieces...)
	for index := range post.Pieces {
		post.Pieces[index].Comments = append([]domain.Comment(nil), post.Pieces[index].Comments...)
	}
	return post
}

func toClientAreaPost(post domain.Post) domain.ClientAreaPost {
	cover := ""
	if len(post.Pieces) > 0 {
		cover = post.Pieces[0].MediaPath
	}
	coverType := ""
	if len(post.Pieces) > 0 {
		coverType = post.Pieces[0].MediaType
	}
	return domain.ClientAreaPost{ID: post.ID, Title: post.Title, Description: post.Description, CategoryName: post.CategoryName, Status: post.Status, ReviewPath: post.ReviewPath, CoverMedia: cover, CoverType: coverType, PieceCount: len(post.Pieces), DeliveryAt: post.DeliveryAt, UpdatedAt: post.UpdatedAt}
}
