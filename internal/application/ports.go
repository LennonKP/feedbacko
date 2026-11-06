package application

import (
	"context"
	"time"

	"feedbacko/internal/domain"
)

type UploadIntent struct {
	ContentType string
	Size        int64
}

type PresignedUpload struct {
	TemporaryKey string
	Ticket       string
	URL          string
	ContentType  string
	Size         int64
	ExpiresAt    time.Time
}

type UploadedMedia struct {
	TemporaryKey string
	Ticket       string
	ContentType  string
	Size         int64
}

type NewPost struct {
	ClientID, CategoryID, Title string
	Description                 string
	DeliveryAt                  time.Time
	Pieces                      []NewPiece
}

type NewPiece struct {
	Upload      UploadedMedia
	Description string
}

type DraftDetails struct {
	Title, Description, CategoryID string
	DeliveryAt                     time.Time
}

type Blob struct {
	Data        []byte
	ContentType string
}

type BlobInfo struct {
	Size        int64
	ContentType string
}

type UploadGrant struct {
	TenantID     string
	TemporaryKey string
	ContentType  string
	Size         int64
	ExpiresAt    time.Time
}

// UseCases is the input port exposed to driving adapters such as HTTP.
type UseCases interface {
	Clients(ctx context.Context, tenantID string) ([]domain.Client, error)
	Client(ctx context.Context, tenantID, clientID string) (domain.Client, error)
	CreateClient(ctx context.Context, tenantID string, input domain.NewClient) (domain.Client, error)
	UpdateClient(ctx context.Context, tenantID, clientID string, input domain.NewClient) (domain.Client, error)
	DeleteClient(ctx context.Context, tenantID, clientID string) error
	ShareClient(ctx context.Context, tenantID, clientID string) (string, error)
	ClientArea(ctx context.Context, token string) (domain.ClientArea, error)
	Posts(ctx context.Context, tenantID string, filter domain.PostFilter) ([]domain.Post, error)
	Post(ctx context.Context, tenantID, postID string) (domain.Post, error)
	CreatePost(ctx context.Context, tenantID string, input NewPost) (domain.Post, error)
	DeletePost(ctx context.Context, tenantID, postID string) error
	UpdateDraft(ctx context.Context, tenantID, postID string, details DraftDetails) (domain.Post, error)
	AddDraftPieces(ctx context.Context, tenantID, postID string, pieces []NewPiece) (domain.Post, error)
	UpdateDraftPiece(ctx context.Context, tenantID, postID, pieceID, description string, replacement *UploadedMedia) (domain.Post, error)
	RemoveDraftPiece(ctx context.Context, tenantID, postID, pieceID string) (domain.Post, error)
	PublishReview(ctx context.Context, tenantID, postID string) (domain.Post, error)
	WithdrawReview(ctx context.Context, tenantID, postID string) (domain.Post, error)
	Review(ctx context.Context, token string) (domain.Review, error)
	ReviewInClientArea(ctx context.Context, areaToken, postID string) (domain.Review, error)
	AddComment(ctx context.Context, token, pieceID, author, authorRole, authorTenantID, parentID, text string) (domain.Review, error)
	AddCommentInClientArea(ctx context.Context, areaToken, postID, pieceID, author, authorRole, authorTenantID, parentID, text string) (domain.Review, error)
	ResolveComment(ctx context.Context, tenantID, token, pieceID, commentID string, resolved bool) (domain.Review, error)
	ResolveCommentInClientArea(ctx context.Context, tenantID, areaToken, postID, pieceID, commentID string, resolved bool) (domain.Review, error)
	Decide(ctx context.Context, token, pieceID, decision string) (domain.Review, error)
	DecideInClientArea(ctx context.Context, areaToken, postID, pieceID, decision string) (domain.Review, error)
}

type MediaUseCases interface {
	PrepareUploads(ctx context.Context, tenantID string, files []UploadIntent) ([]PresignedUpload, error)
	URL(ctx context.Context, key string) (string, error)
}

type BlobStore interface {
	PresignPut(ctx context.Context, key, contentType string, expires time.Duration) (string, error)
	PresignGet(ctx context.Context, key string, expires time.Duration) (string, error)
	Stat(ctx context.Context, key string) (BlobInfo, error)
	Promote(ctx context.Context, temporaryKey, finalKey string) error
	Get(ctx context.Context, key string) (Blob, error)
	Delete(ctx context.Context, key string) error
}

type UploadTicketSigner interface {
	IssueUploadTicket(grant UploadGrant) (string, error)
	VerifyUploadTicket(ticket string) (UploadGrant, error)
}

// EditorialRepository is the persistence seam used by editorial use cases.
// UpdateReview keeps read-modify-write atomic for every adapter.
type EditorialRepository interface {
	Clients(ctx context.Context, tenantID string) ([]domain.Client, error)
	Client(ctx context.Context, tenantID, clientID string) (domain.Client, error)
	SaveClient(ctx context.Context, client domain.Client) error
	UpdateClient(ctx context.Context, client domain.Client) error
	DeleteClient(ctx context.Context, tenantID, clientID string) ([]string, error)
	EnsureClientShare(ctx context.Context, tenantID, clientID, token string) (string, error)
	ClientArea(ctx context.Context, token string) (domain.ClientArea, error)
	Posts(ctx context.Context, tenantID string, filter domain.PostFilter) ([]domain.Post, error)
	Post(ctx context.Context, tenantID, postID string) (domain.Post, error)
	SavePost(ctx context.Context, post domain.Post) error
	DeletePost(ctx context.Context, tenantID, postID string) ([]string, error)
	SaveDraft(ctx context.Context, post domain.Post) error
	PublishReview(ctx context.Context, tenantID, postID string, updatedAt time.Time) (domain.Post, error)
	WithdrawReview(ctx context.Context, tenantID, postID string, updatedAt time.Time) (domain.Post, error)
	ReviewPost(ctx context.Context, token string) (domain.Post, error)
	UpdateReview(ctx context.Context, token string, change func(*domain.Post) error) (domain.Post, error)
	ReviewPostInClientArea(ctx context.Context, areaToken, postID string) (domain.Post, error)
	UpdateReviewInClientArea(ctx context.Context, areaToken, postID string, change func(*domain.Post) error) (domain.Post, error)
}
