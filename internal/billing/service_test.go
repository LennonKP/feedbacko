package billing

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestSignature(t *testing.T) {
	secret := "test-secret"
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("id:abc123;request-id:request-1;ts:1704908010;"))
	sig := "ts=1704908010,v1=" + hex.EncodeToString(mac.Sum(nil))
	if !Verify(sig, "request-1", "ABC123", secret) {
		t.Fatal("valid signature rejected")
	}
	for _, args := range [][4]string{{sig, "request-1", "different", secret}, {sig, "other", "ABC123", secret}, {sig, "request-1", "ABC123", "wrong"}, {sig, "", "ABC123", secret}, {"ts=bad,v1=xx", "request-1", "ABC123", secret}} {
		if Verify(args[0], args[1], args[2], args[3]) {
			t.Fatal("forged signature accepted")
		}
	}
}
func TestCalendarPeriods(t *testing.T) {
	for _, row := range [][2]string{{"2026-01-31T12:00:00Z", "2026-02-28T12:00:00Z"}, {"2028-01-31T12:00:00Z", "2028-02-29T12:00:00Z"}, {"2026-12-09T12:00:00Z", "2027-01-09T12:00:00Z"}} {
		start, _ := time.Parse(time.RFC3339, row[0])
		if got := periodEnd(start).Format(time.RFC3339); got != row[1] {
			t.Fatalf("%s -> %s", row[0], got)
		}
	}
}
func TestCheckoutURL(t *testing.T) {
	for _, u := range []string{"http://www.mercadopago.com.br/", "https://www.mercadopago.com.br.evil.test/", "https://evil.test/", "https://user@www.mercadopago.com.br/"} {
		if validCheckout(u) {
			t.Fatal(u)
		}
	}
	if !validCheckout("https://www.mercadopago.com.br/subscriptions/checkout?preapproval_id=123") {
		t.Fatal("valid URL rejected")
	}
}

type fakeMP struct {
	mu                    sync.Mutex
	sub                   Preapproval
	invoices              []Invoice
	payments              map[string]Payment
	posts                 int
	loseCreate, failReads bool
	rejectCreate          bool
}

func (f *fakeMP) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.Header.Get("Authorization") != "Bearer fake-local-only" {
		w.WriteHeader(401)
		return
	}
	if f.failReads && r.Method == "GET" {
		w.WriteHeader(503)
		return
	}
	var out any
	switch {
	case r.Method == "POST" && r.URL.Path == "/preapproval":
		if f.rejectCreate {
			w.WriteHeader(422)
			return
		}
		var in struct {
			Reference  string     `json:"external_reference"`
			Email      string     `json:"payer_email"`
			Back       string     `json:"back_url"`
			Recurrence Recurrence `json:"auto_recurring"`
		}
		if json.NewDecoder(r.Body).Decode(&in) != nil || in.Recurrence != (Recurrence{1, "months", 50, "BRL"}) || in.Email == "" || in.Back != "https://feedbacko.example/times?checkout=return" || r.Header.Get("X-Idempotency-Key") != in.Reference {
			w.WriteHeader(400)
			return
		}
		f.posts++
		f.sub = Preapproval{"mp-subscription", in.Reference, "pending", "https://www.mercadopago.com.br/subscriptions/checkout?preapproval_id=mp-subscription", in.Recurrence}
		if f.loseCreate {
			w.WriteHeader(502)
			return
		}
		out = f.sub
	case r.URL.Path == "/preapproval/search":
		list := []Preapproval{}
		if f.sub.ID != "" && r.URL.Query().Get("external_reference") == f.sub.Reference {
			list = append(list, f.sub)
		}
		out = map[string]any{"results": list}
	case r.URL.Path == "/preapproval/mp-subscription":
		if r.Method == "PUT" {
			f.sub.Status = "cancelled"
		}
		out = f.sub
	case r.URL.Path == "/authorized_payments/search":
		out = map[string]any{"results": f.invoices, "paging": map[string]int{"total": len(f.invoices)}}
	case strings.HasPrefix(r.URL.Path, "/authorized_payments/"):
		id := strings.TrimPrefix(r.URL.Path, "/authorized_payments/")
		for _, i := range f.invoices {
			if i.ID.String() == id {
				out = i
			}
		}
	case strings.HasPrefix(r.URL.Path, "/v1/payments/"):
		out = f.payments[strings.TrimPrefix(r.URL.Path, "/v1/payments/")]
	}
	if out == nil {
		w.WriteHeader(404)
		return
	}
	json.NewEncoder(w).Encode(out)
}
func fixture(t *testing.T) (*Service, *fakeMP, string) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires disposable TEST_DATABASE_URL")
	}
	ctx := context.Background()
	admin, e := pgxpool.New(ctx, dsn)
	if e != nil {
		t.Fatal(e)
	}
	schema := "billing_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, e = admin.Exec(ctx, `CREATE SCHEMA `+schema); e != nil {
		t.Fatal(e)
	}
	config, e := pgxpool.ParseConfig(dsn)
	if e != nil {
		t.Fatal(e)
	}
	config.ConnConfig.RuntimeParams["search_path"] = schema + ",public"
	pool, e := pgxpool.NewWithConfig(ctx, config)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { pool.Close(); admin.Exec(ctx, `DROP SCHEMA `+schema+` CASCADE`); admin.Close() })
	files, e := os.ReadDir("../../db/migrations")
	if e != nil {
		t.Fatal(e)
	}
	for _, f := range files {
		if strings.HasSuffix(f.Name(), ".sql") {
			body, e := os.ReadFile("../../db/migrations/" + f.Name())
			if e != nil {
				t.Fatal(e)
			}
			if _, e = pool.Exec(ctx, string(body)); e != nil {
				t.Fatalf("%s: %v", f.Name(), e)
			}
		}
	}
	user := uuid.NewString()
	if _, e = pool.Exec(ctx, `INSERT INTO users(id,name,email,password_hash) VALUES($1,'Teste',$2,'not-a-password')`, user, user+"@example.test"); e != nil {
		t.Fatal(e)
	}
	fake := &fakeMP{invoices: []Invoice{}, payments: map[string]Payment{}}
	server := httptest.NewServer(http.HandlerFunc(fake.serve))
	t.Cleanup(server.Close)
	return &Service{Pool: pool, Provider: &Provider{Token: "fake-local-only", BaseURL: server.URL, HTTP: server.Client()}, Secret: "fake-webhook-only", WebOrigin: "https://feedbacko.example"}, fake, user
}
func active(t *testing.T, s *Service, u string) bool {
	t.Helper()
	var v bool
	if e := s.Pool.QueryRow(context.Background(), `SELECT EXISTS(SELECT 1 FROM subscriptions WHERE user_id=$1 AND starts_at<=now() AND(ends_at IS NULL OR ends_at>now()))`, u).Scan(&v); e != nil {
		t.Fatal(e)
	}
	return v
}
func addInvoice(f *fakeMP, status string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sub.Status = "authorized"
	i := Invoice{ID: "123", PreapprovalID: f.sub.ID, DebitDate: time.Now().UTC().Add(-time.Hour)}
	i.Payment.ID = "456"
	f.invoices = []Invoice{i}
	f.payments["456"] = Payment{ID: "456", Status: status, Amount: 50, Currency: "BRL"}
}
func syncUser(t *testing.T, s *Service, u string) {
	t.Helper()
	if e := s.SyncUser(context.Background(), u); e != nil {
		t.Fatal(e)
	}
}
func TestPaidLifecycleAndRefund(t *testing.T) {
	s, f, u := fixture(t)
	ctx := context.Background()
	checkout, e := s.Checkout(ctx, u)
	if e != nil || checkout == "" {
		t.Fatal(checkout, e)
	}
	if _, e = s.Checkout(ctx, u); e != nil {
		t.Fatal(e)
	}
	if f.posts != 1 {
		t.Fatal("duplicate checkout")
	}
	syncUser(t, s, u)
	if active(t, s, u) {
		t.Fatal("pending checkout activated access")
	}
	addInvoice(f, "rejected")
	syncUser(t, s, u)
	if active(t, s, u) {
		t.Fatal("rejection activated access")
	}
	f.payments["456"] = Payment{ID: "456", Status: "approved", Amount: 50, Currency: "BRL"}
	syncUser(t, s, u)
	if !active(t, s, u) {
		t.Fatal("paid plan not active")
	}
	before, e := s.Account(ctx, u)
	if e != nil {
		t.Fatal(e)
	}
	for n := 0; n < 3; n++ {
		if e = s.Enqueue(ctx, "subscription_authorized_payment", "123"); e != nil {
			t.Fatal(e)
		}
		ok, e := s.DeliverOne(ctx)
		if !ok || e != nil {
			t.Fatal(ok, e)
		}
	}
	after, _ := s.Account(ctx, u)
	if !before.PaidThrough.Equal(*after.PaidThrough) {
		t.Fatal("duplicate event extended access")
	}
	if _, e = s.Checkout(ctx, u); !errors.Is(e, ErrConflict) {
		t.Fatal("active owner could subscribe twice", e)
	}
	if e = s.Cancel(ctx, u); e != nil {
		t.Fatal(e)
	}
	if !active(t, s, u) {
		t.Fatal("cancellation removed paid access")
	}
	if _, e = s.Checkout(ctx, u); !errors.Is(e, ErrConflict) {
		t.Fatal("cancellation allowed overlapping payment")
	}
	f.payments["456"] = Payment{ID: "456", Status: "refunded", Amount: 50, Refunded: 50, Currency: "BRL"}
	syncUser(t, s, u)
	if active(t, s, u) {
		t.Fatal("refund retained access")
	}
}
func TestRecoveryAndConcurrentCheckout(t *testing.T) {
	s, f, u := fixture(t)
	ctx := context.Background()
	f.loseCreate = true
	if _, e := s.Checkout(ctx, u); e == nil {
		t.Fatal("expected lost response")
	}
	var wg sync.WaitGroup
	for n := 0; n < 6; n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, e := s.Checkout(ctx, u); e != nil {
				t.Error(e)
			}
		}()
	}
	wg.Wait()
	if f.posts != 1 {
		t.Fatal("retried ambiguous POST", f.posts)
	}
	addInvoice(f, "approved")
	syncUser(t, s, u)
	f.failReads = true
	if e := s.Cancel(ctx, u); e == nil {
		t.Fatal("expected provider outage")
	}
	var intent bool
	if e := s.Pool.QueryRow(ctx, `SELECT cancel_requested FROM billing_subscriptions WHERE user_id=$1`, u).Scan(&intent); e != nil || !intent {
		t.Fatal("cancel intent lost", e)
	}
	f.failReads = false
	syncUser(t, s, u)
	if f.sub.Status != "cancelled" {
		t.Fatal("cancel not recovered")
	}
}
func TestInvalidPaymentsAndMonthlyRenewal(t *testing.T) {
	s, f, u := fixture(t)
	ctx := context.Background()
	if _, e := s.Checkout(ctx, u); e != nil {
		t.Fatal(e)
	}
	addInvoice(f, "approved")
	f.invoices[0].DebitDate = time.Now().UTC().AddDate(0, -2, 0)
	for _, p := range []Payment{{ID: "456", Status: "pending", Amount: 50, Currency: "BRL"}, {ID: "456", Status: "approved", Amount: 1, Currency: "BRL"}, {ID: "456", Status: "approved", Amount: 50, Currency: "USD"}, {ID: "456", Status: "approved", Amount: 50, Refunded: 1, Currency: "BRL"}} {
		f.payments["456"] = p
		syncUser(t, s, u)
		if active(t, s, u) {
			t.Fatal("invalid payment activated access", p)
		}
	}
	f.payments["456"] = Payment{ID: "456", Status: "approved", Amount: 50, Currency: "BRL"}
	f.invoices[0].DebitDate = time.Now().UTC().AddDate(0, -2, 0)
	syncUser(t, s, u)
	if active(t, s, u) {
		t.Fatal("expired payment activated access")
	}
	second := Invoice{ID: "789", PreapprovalID: f.sub.ID, DebitDate: time.Now().UTC().Add(-time.Hour)}
	second.Payment.ID = "987"
	f.invoices = append(f.invoices, second)
	f.payments["987"] = Payment{ID: "987", Status: "approved", Amount: 50, Currency: "BRL"}
	syncUser(t, s, u)
	if !active(t, s, u) {
		t.Fatal("renewal didn't activate access")
	}
	f.sub.Reference = uuid.NewString()
	if e := s.SyncUser(ctx, u); e == nil {
		t.Fatal("foreign subscription accepted")
	}
}

func TestDefinitiveCheckoutRejectionCanBeRetried(t *testing.T) {
	s, f, u := fixture(t)
	ctx := context.Background()
	f.rejectCreate = true
	if _, e := s.Checkout(ctx, u); e == nil {
		t.Fatal("expected rejection")
	}
	f.rejectCreate = false
	if _, e := s.Checkout(ctx, u); e != nil {
		t.Fatal(e)
	}
	if f.posts != 1 {
		t.Fatal("expected exactly one created checkout")
	}
}
func TestWebhookFailureRetriesAndReconciliationRecoversMissedEvents(t *testing.T) {
	s, f, u := fixture(t)
	ctx := context.Background()
	if _, e := s.Checkout(ctx, u); e != nil {
		t.Fatal(e)
	}
	addInvoice(f, "approved")
	if e := s.Enqueue(ctx, "subscription_preapproval", f.sub.ID); e != nil {
		t.Fatal(e)
	}
	f.failReads = true
	ok, e := s.DeliverOne(ctx)
	if !ok || e == nil {
		t.Fatal(ok, e)
	}
	var attempts int
	if e = s.Pool.QueryRow(ctx, `SELECT attempts FROM billing_webhooks`).Scan(&attempts); e != nil || attempts != 1 {
		t.Fatal(attempts, e)
	}
	f.failReads = false
	if _, e = s.Pool.Exec(ctx, `UPDATE billing_webhooks SET available_at=now()`); e != nil {
		t.Fatal(e)
	}
	if ok, e = s.DeliverOne(ctx); !ok || e != nil {
		t.Fatal(ok, e)
	}
	if !active(t, s, u) {
		t.Fatal("retry didn't activate paid access")
	}
	f.payments["456"] = Payment{ID: "456", Status: "charged_back", Amount: 50, Currency: "BRL"}
	if e = s.Reconcile(ctx); e != nil {
		t.Fatal(e)
	}
	if active(t, s, u) {
		t.Fatal("missed chargeback event not recovered")
	}
}
