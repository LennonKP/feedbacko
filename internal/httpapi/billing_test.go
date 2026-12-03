package httpapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"feedbacko/internal/billing"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBillingWebhookRejectsSpoofingBeforeDatabase(t *testing.T) {
	h := testHandlerWithProxySecret("proxy-secret").WithBilling(&billing.Service{Provider: &billing.Provider{Token: "fake"}, Secret: "webhook-secret"})
	handler := h.Routes()
	for _, tc := range []struct {
		signature, query, body string
		want                   int
	}{
		{"", "abc", `{"type":"subscription_preapproval","data":{"id":"abc"}}`, 401},
		{"forged", "abc", `{}`, 401},
		{signBilling("abc"), "different", `{}`, 401},
		{signBilling("abc"), "abc", `{"data":{"id":"other"}}`, 400},
		// Real MP payloads carry extra fields, which must be accepted. Unsupported
		// topics are acknowledged without touching the database.
		{signBilling("abc"), "abc", `{"id":123,"api_version":"v1","action":"other.updated","live_mode":true,"user_id":42,"type":"other","data":{"id":"abc"}}`, 200},
		{signBilling("123"), "123", `{"type":"other","data":{"id":123}}`, 200},
	} {
		r := httptest.NewRequest("POST", "/api/billing/webhook?data.id="+tc.query, strings.NewReader(tc.body))
		r.Header.Set("x-signature", tc.signature)
		r.Header.Set("x-request-id", "request-1")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Fatalf("%s: got %d want %d", tc.body, w.Code, tc.want)
		}
	}
}
func signBilling(id string) string {
	mac := hmac.New(sha256.New, []byte("webhook-secret"))
	mac.Write([]byte("id:" + id + ";request-id:request-1;ts:1704908010;"))
	return "ts=1704908010,v1=" + hex.EncodeToString(mac.Sum(nil))
}
func TestBillingRoutesRequireAccountAndSameOrigin(t *testing.T) {
	handler := testHandler().WithBilling(&billing.Service{}).Routes()
	r := httptest.NewRequest("POST", "/api/billing/checkout", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != 401 {
		t.Fatal(w.Code)
	}
	cookie := login(t, handler)
	r = httptest.NewRequest("POST", "/api/billing/checkout", nil)
	r.AddCookie(cookie)
	r.Header.Set("Origin", "https://other.test")
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
	r = httptest.NewRequest("POST", "/api/billing/checkout", nil)
	r.AddCookie(cookie)
	r.Header.Set("Origin", "http://localhost:5173")
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != 503 {
		t.Fatal(w.Code)
	}
}

func TestBillingExplicitAdditionalOrigin(t *testing.T) {
	handler := testHandler().WithBilling(&billing.Service{}).WithAdditionalWebOrigin("https://preview.example").Routes()
	cookie := login(t, handler)
	r := httptest.NewRequest("POST", "/api/billing/checkout", nil)
	r.AddCookie(cookie)
	r.Header.Set("Origin", "https://preview.example")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != 503 {
		t.Fatalf("configured origin rejected: %d", w.Code)
	}
	if w.Header().Get("Access-Control-Allow-Origin") != "https://preview.example" {
		t.Fatal("missing explicit CORS origin")
	}
	r = httptest.NewRequest("POST", "/api/billing/checkout", nil)
	r.AddCookie(cookie)
	r.Header.Set("Origin", "https://preview.example.evil.test")
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal("unconfigured origin allowed", w.Code)
	}
}
