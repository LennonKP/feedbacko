package objectstore

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"feedbacko/internal/application"
	"feedbacko/internal/domain"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

var _ application.BlobStore = (*MinIO)(nil)

type MinIO struct {
	client *minio.Client
	bucket string
}

func NewMinIO(endpoint, accessKey, secretKey, bucket, region string) (*MinIO, error) {
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Host == "" {
		return nil, fmt.Errorf("endpoint do armazenamento inválido")
	}
	client, err := minio.New(parsed.Host, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: parsed.Scheme == "https",
		Region: region,
	})
	if err != nil {
		return nil, fmt.Errorf("configurar armazenamento: %w", err)
	}
	return &MinIO{client: client, bucket: bucket}, nil
}

func (s *MinIO) PresignPut(ctx context.Context, key, contentType string, expires time.Duration) (string, error) {
	headers := make(http.Header)
	headers.Set("Content-Type", contentType)
	presigned, err := s.client.PresignHeader(ctx, http.MethodPut, s.bucket, key, expires, nil, headers)
	if err != nil {
		return "", fmt.Errorf("autorizar envio da mídia: %w", err)
	}
	return presigned.String(), nil
}

func (s *MinIO) PresignGet(ctx context.Context, key string, expires time.Duration) (string, error) {
	presigned, err := s.client.PresignedGetObject(ctx, s.bucket, key, expires, nil)
	if err != nil {
		return "", fmt.Errorf("autorizar acesso à mídia: %w", err)
	}
	return presigned.String(), nil
}

func (s *MinIO) Stat(ctx context.Context, key string) (application.BlobInfo, error) {
	info, err := s.client.StatObject(ctx, s.bucket, key, minio.StatObjectOptions{})
	if err != nil {
		return application.BlobInfo{}, mapObjectError(err)
	}
	return application.BlobInfo{Size: info.Size, ContentType: info.ContentType}, nil
}

func (s *MinIO) Promote(ctx context.Context, temporaryKey, finalKey string) error {
	_, err := s.client.CopyObject(ctx,
		minio.CopyDestOptions{Bucket: s.bucket, Object: finalKey},
		minio.CopySrcOptions{Bucket: s.bucket, Object: temporaryKey},
	)
	if err != nil {
		return fmt.Errorf("finalizar mídia: %w", err)
	}
	if err := s.client.RemoveObject(ctx, s.bucket, temporaryKey, minio.RemoveObjectOptions{}); err != nil {
		_ = s.client.RemoveObject(ctx, s.bucket, finalKey, minio.RemoveObjectOptions{})
		return fmt.Errorf("remover envio temporário: %w", err)
	}
	return nil
}

func (s *MinIO) Get(ctx context.Context, key string) (application.Blob, error) {
	object, err := s.client.GetObject(ctx, s.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return application.Blob{}, mapObjectError(err)
	}
	defer object.Close()
	info, err := object.Stat()
	if err != nil {
		return application.Blob{}, mapObjectError(err)
	}
	data, err := io.ReadAll(object)
	if err != nil {
		return application.Blob{}, fmt.Errorf("ler mídia: %w", err)
	}
	return application.Blob{Data: data, ContentType: info.ContentType}, nil
}

func (s *MinIO) Delete(ctx context.Context, key string) error {
	if err := s.client.RemoveObject(ctx, s.bucket, key, minio.RemoveObjectOptions{}); err != nil {
		return fmt.Errorf("remover mídia: %w", err)
	}
	return nil
}

func mapObjectError(err error) error {
	response := minio.ToErrorResponse(err)
	if response.Code == "NoSuchKey" || response.Code == "NoSuchObject" || response.StatusCode == 404 {
		return domain.ErrNotFound
	}
	if errors.Is(err, context.Canceled) {
		return err
	}
	return fmt.Errorf("acessar mídia: %w", err)
}
