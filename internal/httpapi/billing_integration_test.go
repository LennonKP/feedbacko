package httpapi_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"feedbacko/internal/adapters/memory"
	"feedbacko/internal/application"
	"feedbacko/internal/billing"
	"feedbacko/internal/httpapi"
	"feedbacko/internal/identity"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSignedBillingWebhookIsDurablyQueued(t *testing.T) {
	pool := isolatedDatabase(t)
	repo := memory.NewEditorialRepository()
	auth := identity.New("test-only-secret", memory.NewIdentityRepository())
	media := application.NewMedia(memory.NewBlobStore(), auth)
	handler := httpapi.New(auth, application.NewEditorial(repo, repo, media), application.NewCategories(repo), media, "https://example.com", "proxy-only").WithBilling(&billing.Service{Pool: pool, Provider: &billing.Provider{Token: "fake"}, Secret: "fake-secret"}).Routes()
	mac := hmac.New(sha256.New, []byte("fake-secret"))
	mac.Write([]byte("id:123;request-id:request-1;ts:1704908010;"))
	for n := 0; n < 2; n++ {
		r := httptest.NewRequest("POST", "/api/billing/webhook?data.id=123", strings.NewReader(`{"id":42,"action":"payment.updated","api_version":"v1","live_mode":true,"type":"payment","data":{"id":"123"}}`))
		r.Header.Set("x-signature", "ts=1704908010,v1="+hex.EncodeToString(mac.Sum(nil)))
		r.Header.Set("x-request-id", "request-1")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatalf("webhook: %d %s", w.Code, w.Body)
		}
	}
	var count int
	if e := pool.QueryRow(context.Background(), `SELECT count(*) FROM billing_webhooks WHERE topic='payment' AND resource_id='123'`).Scan(&count); e != nil || count != 2 {
		t.Fatal(count, e)
	}
}
