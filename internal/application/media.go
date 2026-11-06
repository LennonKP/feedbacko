package application

import (
	"context"
	"errors"
	"strings"
	"time"

	"feedbacko/internal/domain"
)

const maxImageSize int64 = 15 << 20
const maxVideoSize int64 = 500 << 20

var mediaExtensions = map[string]string{
	"image/avif":      ".avif",
	"image/gif":       ".gif",
	"image/jpeg":      ".jpg",
	"image/png":       ".png",
	"image/webp":      ".webp",
	"video/mp4":       ".mp4",
	"video/webm":      ".webm",
	"video/quicktime": ".mov",
}

// Media owns upload authorization, validation and private object access.
type Media struct {
	blobs      BlobStore
	tickets    UploadTicketSigner
	RetainBlob func(context.Context, string) (bool, error)
}

func NewMedia(blobs BlobStore, tickets UploadTicketSigner) *Media {
	if blobs == nil || tickets == nil {
		panic("armazenamento e assinatura de uploads são obrigatórios")
	}
	return &Media{blobs: blobs, tickets: tickets}
}

func validMedia(contentType string, size int64) bool {
	_, allowed := mediaExtensions[contentType]
	if !allowed || size < 1 {
		return false
	}
	if strings.HasPrefix(contentType, "video/") {
		return size <= maxVideoSize
	}
	return size <= maxImageSize
}

func (m *Media) PrepareUploads(ctx context.Context, tenantID string, files []UploadIntent) ([]PresignedUpload, error) {
	if tenantID == "" || len(files) < 1 || len(files) > 10 {
		return nil, domain.ErrInvalid
	}
	uploads := make([]PresignedUpload, 0, len(files))
	for _, file := range files {
		contentType := normalizeContentType(file.ContentType)
		extension, allowed := mediaExtensions[contentType]
		if !allowed || !validMedia(contentType, file.Size) {
			return nil, domain.ErrInvalid
		}
		expiration := 10 * time.Minute
		if strings.HasPrefix(contentType, "video/") {
			expiration = time.Hour
		}
		expiresAt := time.Now().UTC().Add(expiration)
		key := temporaryObjectPrefix(tenantID) + newID("upl") + extension
		url, err := m.blobs.PresignPut(ctx, key, contentType, time.Until(expiresAt))
		if err != nil {
			return nil, err
		}
		grant := UploadGrant{TenantID: tenantID, TemporaryKey: key, ContentType: contentType, Size: file.Size, ExpiresAt: expiresAt}
		ticket, err := m.tickets.IssueUploadTicket(grant)
		if err != nil {
			return nil, err
		}
		uploads = append(uploads, PresignedUpload{TemporaryKey: key, Ticket: ticket, URL: url, ContentType: contentType, Size: file.Size, ExpiresAt: expiresAt})
	}
	return uploads, nil
}

func (m *Media) validateUpload(ctx context.Context, tenantID string, media *UploadedMedia, seen map[string]struct{}) error {
	media.ContentType = normalizeContentType(media.ContentType)
	grant, ticketErr := m.tickets.VerifyUploadTicket(media.Ticket)
	_, duplicate := seen[media.TemporaryKey]
	if ticketErr != nil || !validMedia(media.ContentType, media.Size) || duplicate || !strings.HasPrefix(media.TemporaryKey, temporaryObjectPrefix(tenantID)) ||
		grant.TenantID != tenantID || grant.TemporaryKey != media.TemporaryKey || grant.ContentType != media.ContentType || grant.Size != media.Size || time.Now().After(grant.ExpiresAt) {
		return domain.ErrInvalid
	}
	seen[media.TemporaryKey] = struct{}{}
	info, err := m.blobs.Stat(ctx, media.TemporaryKey)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.ErrInvalid
		}
		return err
	}
	if info.Size != media.Size || normalizeContentType(info.ContentType) != media.ContentType {
		return domain.ErrInvalid
	}
	return nil
}

func (m *Media) URL(ctx context.Context, key string) (string, error) {
	if strings.Contains(key, "/") || strings.Contains(key, "\\") || key == "" {
		return "", domain.ErrInvalid
	}
	if _, err := m.blobs.Stat(ctx, key); err != nil {
		return "", err
	}
	return m.blobs.PresignGet(ctx, key, 5*time.Minute)
}

func (m *Media) promote(ctx context.Context, temporaryKey, finalKey string) error {
	return m.blobs.Promote(ctx, temporaryKey, finalKey)
}

func (m *Media) delete(ctx context.Context, key string) error {
	if m.RetainBlob != nil {
		retain, err := m.RetainBlob(ctx, key)
		if err != nil {
			return err
		}
		if retain {
			return nil
		}
	}
	return m.blobs.Delete(ctx, key)
}

func finalObjectKey(tenantID, contentType string) string {
	return "media--" + tenantID + "--" + newID("media") + mediaExtensions[normalizeContentType(contentType)]
}

func temporaryObjectPrefix(tenantID string) string {
	return "upload--" + tenantID + "--"
}

func normalizeContentType(value string) string {
	return strings.ToLower(strings.TrimSpace(strings.SplitN(value, ";", 2)[0]))
}
