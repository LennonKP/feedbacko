package objectstore_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	"feedbacko/internal/adapters/objectstore"
)

func TestPresignedUploadAndPromotion(t *testing.T) {
	if os.Getenv("MINIO_INTEGRATION") != "1" {
		t.Skip("defina MINIO_INTEGRATION=1 para testar o MinIO local")
	}
	store, err := objectstore.NewMinIO(
		"http://localhost:9000",
		"feedbacko",
		"feedbacko-local-secret",
		"feedbacko",
		"us-east-1",
	)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	temporaryKey := fmt.Sprintf("upload--integration--%d.png", time.Now().UnixNano())
	finalKey := fmt.Sprintf("img--integration--%d.png", time.Now().UnixNano())
	t.Cleanup(func() {
		_ = store.Delete(ctx, temporaryKey)
		_ = store.Delete(ctx, finalKey)
	})

	content := []byte("imagem-de-integracao")
	uploadURL, err := store.PresignPut(ctx, temporaryKey, "image/png", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	preflight, err := http.NewRequestWithContext(ctx, http.MethodOptions, uploadURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	preflight.Header.Set("Origin", "http://localhost:5173")
	preflight.Header.Set("Access-Control-Request-Method", http.MethodPut)
	preflight.Header.Set("Access-Control-Request-Headers", "Content-Type")
	preflightResponse, err := http.DefaultClient.Do(preflight)
	if err != nil {
		t.Fatal(err)
	}
	_ = preflightResponse.Body.Close()
	if preflightResponse.StatusCode < 200 || preflightResponse.StatusCode >= 300 || preflightResponse.Header.Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
		t.Fatalf("CORS local não autorizou o upload: status=%d origem=%q", preflightResponse.StatusCode, preflightResponse.Header.Get("Access-Control-Allow-Origin"))
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPut, uploadURL, bytes.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "image/png")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		t.Fatalf("PUT pré-assinado retornou %d: %s", response.StatusCode, body)
	}

	info, err := store.Stat(ctx, temporaryKey)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size != int64(len(content)) || info.ContentType != "image/png" {
		t.Fatalf("metadados inesperados: %#v", info)
	}
	if err := store.Promote(ctx, temporaryKey, finalKey); err != nil {
		t.Fatal(err)
	}
	stored, err := store.Get(ctx, finalKey)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(stored.Data, content) || stored.ContentType != "image/png" {
		t.Fatalf("objeto promovido incorretamente: %#v", stored)
	}
	downloadURL, err := store.PresignGet(ctx, finalKey, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	downloadRequest, err := http.NewRequestWithContext(ctx, http.MethodGet, downloadURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	downloadRequest.Header.Set("Range", "bytes=0-5")
	downloadResponse, err := http.DefaultClient.Do(downloadRequest)
	if err != nil {
		t.Fatal(err)
	}
	defer downloadResponse.Body.Close()
	if downloadResponse.StatusCode != http.StatusPartialContent {
		t.Fatalf("leitura parcial pré-assinada retornou %d", downloadResponse.StatusCode)
	}
	partial, err := io.ReadAll(downloadResponse.Body)
	if err != nil || !bytes.Equal(partial, content[:6]) {
		t.Fatalf("conteúdo parcial inesperado: %q %v", partial, err)
	}
}

func TestPresignedUploadRequiresSignedContentType(t *testing.T) {
	if os.Getenv("MINIO_INTEGRATION") != "1" {
		t.Skip("defina MINIO_INTEGRATION=1 para testar o MinIO local")
	}
	store, err := objectstore.NewMinIO(
		"http://localhost:9000",
		"feedbacko",
		"feedbacko-local-secret",
		"feedbacko",
		"us-east-1",
	)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	key := fmt.Sprintf("upload--integration--wrong-type-%d.png", time.Now().UnixNano())
	t.Cleanup(func() { _ = store.Delete(ctx, key) })
	uploadURL, err := store.PresignPut(ctx, key, "image/png", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPut, uploadURL, bytes.NewReader([]byte("conteúdo")))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "image/jpeg")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("Content-Type diferente deveria invalidar a assinatura, recebeu %d", response.StatusCode)
	}
}
