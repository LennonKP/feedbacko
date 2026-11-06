package application

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"feedbacko/internal/domain"
)

// Editorial exposes the application's editorial use cases. Storage details stay
// behind EditorialRepository and are injected at startup.
type Editorial struct {
	repository EditorialRepository
	categories CategoryRepository
	media      *Media
}

func NewEditorial(repository EditorialRepository, categories CategoryRepository, media *Media) *Editorial {
	if repository == nil || categories == nil || media == nil {
		panic("repositórios editorial e de categorias e módulo de mídia são obrigatórios")
	}
	return &Editorial{repository: repository, categories: categories, media: media}
}

func (e *Editorial) Posts(ctx context.Context, tenantID string, filter domain.PostFilter) ([]domain.Post, error) {
	return e.repository.Posts(ctx, tenantID, filter)
}

func (e *Editorial) Post(ctx context.Context, tenantID, postID string) (domain.Post, error) {
	return e.repository.Post(ctx, tenantID, postID)
}

func (e *Editorial) DeletePost(ctx context.Context, tenantID, postID string) error {
	keys, err := e.repository.DeletePost(ctx, tenantID, postID)
	if err != nil {
		return err
	}
	for _, key := range keys {
		_ = e.media.delete(ctx, key)
	}
	return nil
}

func (e *Editorial) CreatePost(ctx context.Context, tenantID string, input NewPost) (domain.Post, error) {
	if strings.TrimSpace(input.Title) == "" || input.CategoryID == "" || len(input.Pieces) > 10 || input.DeliveryAt.IsZero() || len(strings.TrimSpace(input.Description)) > 5000 {
		return domain.Post{}, domain.ErrInvalid
	}
	client, err := e.repository.Client(ctx, tenantID, input.ClientID)
	if err != nil {
		return domain.Post{}, err
	}
	category, err := e.categories.Category(ctx, tenantID, input.CategoryID)
	if err != nil {
		return domain.Post{}, err
	}
	seen := make(map[string]struct{}, len(input.Pieces))
	for index := range input.Pieces {
		if len(strings.TrimSpace(input.Pieces[index].Description)) > 2000 {
			return domain.Post{}, domain.ErrInvalid
		}
		if err := e.media.validateUpload(ctx, tenantID, &input.Pieces[index].Upload, seen); err != nil {
			return domain.Post{}, err
		}
	}
	now := time.Now().UTC()
	post := buildPost(newID("pos"), tenantID, client, category, input, now)
	stored := make([]string, 0, len(post.Pieces))
	for index, piece := range post.Pieces {
		if err := e.media.promote(ctx, input.Pieces[index].Upload.TemporaryKey, piece.ObjectKey); err != nil {
			for _, key := range stored {
				_ = e.media.delete(ctx, key)
			}
			return domain.Post{}, err
		}
		stored = append(stored, piece.ObjectKey)
	}
	if err := e.repository.SavePost(ctx, post); err != nil {
		for _, key := range stored {
			_ = e.media.delete(ctx, key)
		}
		return domain.Post{}, err
	}
	return post, nil
}

func (e *Editorial) UpdateDraft(ctx context.Context, tenantID, postID string, details DraftDetails) (domain.Post, error) {
	details.Title = strings.TrimSpace(details.Title)
	details.Description = strings.TrimSpace(details.Description)
	details.CategoryID = strings.TrimSpace(details.CategoryID)
	if details.Title == "" || details.CategoryID == "" || details.DeliveryAt.IsZero() || len(details.Description) > 5000 {
		return domain.Post{}, domain.ErrInvalid
	}
	post, err := e.repository.Post(ctx, tenantID, postID)
	if err != nil {
		return domain.Post{}, err
	}
	if post.Status != "rascunho" && post.Status != "draft" {
		return domain.Post{}, domain.ErrForbidden
	}
	category, err := e.categories.Category(ctx, tenantID, details.CategoryID)
	if err != nil {
		return domain.Post{}, err
	}
	post.Title = details.Title
	post.Description = details.Description
	post.CategoryID = category.ID
	post.CategoryName = category.Name
	post.DeliveryAt = details.DeliveryAt
	post.UpdatedAt = time.Now().UTC()
	if err := e.repository.SaveDraft(ctx, post); err != nil {
		return domain.Post{}, err
	}
	return post, nil
}

func (e *Editorial) AddDraftPieces(ctx context.Context, tenantID, postID string, inputs []NewPiece) (domain.Post, error) {
	post, err := e.repository.Post(ctx, tenantID, postID)
	if err != nil {
		return domain.Post{}, err
	}
	if post.Status != "rascunho" && post.Status != "draft" {
		return domain.Post{}, domain.ErrForbidden
	}
	if len(inputs) < 1 || len(post.Pieces)+len(inputs) > 10 {
		return domain.Post{}, domain.ErrInvalid
	}
	seen := make(map[string]struct{}, len(inputs))
	for index := range inputs {
		if len(strings.TrimSpace(inputs[index].Description)) > 2000 {
			return domain.Post{}, domain.ErrInvalid
		}
		if err := e.media.validateUpload(ctx, tenantID, &inputs[index].Upload, seen); err != nil {
			return domain.Post{}, err
		}
	}
	added := make([]domain.Piece, len(inputs))
	stored := make([]string, 0, len(inputs))
	for index, input := range inputs {
		piece := buildPiece(tenantID, len(post.Pieces)+index+1, input)
		if err := e.media.promote(ctx, input.Upload.TemporaryKey, piece.ObjectKey); err != nil {
			for _, key := range stored {
				_ = e.media.delete(ctx, key)
			}
			return domain.Post{}, err
		}
		added[index] = piece
		stored = append(stored, piece.ObjectKey)
	}
	post.Pieces = append(post.Pieces, added...)
	post.UpdatedAt = time.Now().UTC()
	if err := e.repository.SaveDraft(ctx, post); err != nil {
		for _, key := range stored {
			_ = e.media.delete(ctx, key)
		}
		return domain.Post{}, err
	}
	return post, nil
}

func (e *Editorial) UpdateDraftPiece(ctx context.Context, tenantID, postID, pieceID, description string, replacement *UploadedMedia) (domain.Post, error) {
	description = strings.TrimSpace(description)
	if len(description) > 2000 {
		return domain.Post{}, domain.ErrInvalid
	}
	post, err := e.repository.Post(ctx, tenantID, postID)
	if err != nil {
		return domain.Post{}, err
	}
	if post.Status != "rascunho" && post.Status != "draft" {
		return domain.Post{}, domain.ErrForbidden
	}
	index := pieceIndex(post.Pieces, pieceID)
	if index < 0 {
		return domain.Post{}, domain.ErrNotFound
	}
	oldKey := post.Pieces[index].ObjectKey
	newKey := ""
	if replacement != nil {
		if err := e.media.validateUpload(ctx, tenantID, replacement, map[string]struct{}{}); err != nil {
			return domain.Post{}, err
		}
		newKey = finalObjectKey(tenantID, replacement.ContentType)
		if err := e.media.promote(ctx, replacement.TemporaryKey, newKey); err != nil {
			return domain.Post{}, err
		}
		post.Pieces[index].ObjectKey = newKey
		post.Pieces[index].MediaPath = "/api/arquivos/" + newKey
		post.Pieces[index].MediaType = replacement.ContentType
	}
	post.Pieces[index].Description = description
	post.UpdatedAt = time.Now().UTC()
	if err := e.repository.SaveDraft(ctx, post); err != nil {
		if newKey != "" {
			_ = e.media.delete(ctx, newKey)
		}
		return domain.Post{}, err
	}
	if newKey != "" {
		_ = e.media.delete(ctx, oldKey)
	}
	return post, nil
}

func (e *Editorial) RemoveDraftPiece(ctx context.Context, tenantID, postID, pieceID string) (domain.Post, error) {
	post, err := e.repository.Post(ctx, tenantID, postID)
	if err != nil {
		return domain.Post{}, err
	}
	if post.Status != "rascunho" && post.Status != "draft" {
		return domain.Post{}, domain.ErrForbidden
	}
	index := pieceIndex(post.Pieces, pieceID)
	if index < 0 {
		return domain.Post{}, domain.ErrNotFound
	}
	oldKey := post.Pieces[index].ObjectKey
	post.Pieces = append(post.Pieces[:index], post.Pieces[index+1:]...)
	for position := range post.Pieces {
		post.Pieces[position].Position = position + 1
	}
	post.UpdatedAt = time.Now().UTC()
	if err := e.repository.SaveDraft(ctx, post); err != nil {
		return domain.Post{}, err
	}
	_ = e.media.delete(ctx, oldKey)
	return post, nil
}

func (e *Editorial) PublishReview(ctx context.Context, tenantID, postID string) (domain.Post, error) {
	post, err := e.repository.Post(ctx, tenantID, postID)
	if err != nil {
		return domain.Post{}, err
	}
	if post.Status != "rascunho" && post.Status != "draft" && post.Status != "ajustes" && post.Status != "changes_requested" {
		return domain.Post{}, domain.ErrForbidden
	}
	if len(post.Pieces) == 0 {
		return domain.Post{}, domain.ErrInvalid
	}
	return e.repository.PublishReview(ctx, tenantID, postID, time.Now().UTC())
}

// WithdrawReview returns a non-approved delivery to an editable draft. The
// stable client-area share remains valid; the draft is simply hidden there.
// Approval is intentionally irreversible.
func (e *Editorial) WithdrawReview(ctx context.Context, tenantID, postID string) (domain.Post, error) {
	post, err := e.repository.Post(ctx, tenantID, postID)
	if err != nil {
		return domain.Post{}, err
	}
	if post.Status == "aprovado" || post.Status == "approved" {
		return domain.Post{}, domain.ErrForbidden
	}
	if post.Status != "em_revisao" && post.Status != "in_review" && post.Status != "ajustes" && post.Status != "changes_requested" {
		return domain.Post{}, domain.ErrForbidden
	}
	return e.repository.WithdrawReview(ctx, tenantID, postID, time.Now().UTC())
}

func buildPost(id, tenantID string, client domain.Client, category domain.Category, input NewPost, now time.Time) domain.Post {
	pieces := make([]domain.Piece, len(input.Pieces))
	for index := range pieces {
		pieces[index] = buildPiece(tenantID, index+1, input.Pieces[index])
	}
	return domain.Post{ID: id, TenantID: tenantID, ClientID: client.ID, ClientName: client.Name, CategoryID: category.ID, CategoryName: category.Name, Title: strings.TrimSpace(input.Title), Description: strings.TrimSpace(input.Description), Status: "rascunho", CreatedAt: now, DeliveryAt: input.DeliveryAt, UpdatedAt: now, Pieces: pieces}
}

func buildPiece(tenantID string, position int, input NewPiece) domain.Piece {
	key := finalObjectKey(tenantID, input.Upload.ContentType)
	return domain.Piece{ID: newID("pec"), Position: position, ObjectKey: key, MediaPath: "/api/arquivos/" + key, MediaType: normalizeContentType(input.Upload.ContentType), Description: strings.TrimSpace(input.Description), Decision: "pendente", Comments: []domain.Comment{}}
}

func pieceIndex(pieces []domain.Piece, id string) int {
	for index := range pieces {
		if pieces[index].ID == id {
			return index
		}
	}
	return -1
}

func newID(_ string) string {
	value := make([]byte, 16)
	if _, err := rand.Read(value); err != nil {
		panic("não foi possível gerar identificador")
	}
	value[6] = (value[6] & 0x0f) | 0x40
	value[8] = (value[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", value[0:4], value[4:6], value[6:8], value[8:10], value[10:16])
}

func randomToken(prefix string) string {
	value := make([]byte, 24)
	if _, err := rand.Read(value); err != nil {
		panic("não foi possível gerar token")
	}
	return prefix + "_" + base64.RawURLEncoding.EncodeToString(value)
}
