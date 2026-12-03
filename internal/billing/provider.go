// Package billing owns recurring checkout, invoice reconciliation and paid access.
package billing

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const Amount = 50

var ErrUnavailable = errors.New("cobrança indisponível")
var ErrConflict = errors.New("assinatura já ativa ou alteração pendente")

type providerFailure struct{ Status int }

func (e *providerFailure) Error() string { return fmt.Sprintf("mercadopago: HTTP %d", e.Status) }

type Provider struct {
	Token, BaseURL string
	HTTP           *http.Client
}
type Recurrence struct {
	Frequency     int     `json:"frequency"`
	FrequencyType string  `json:"frequency_type"`
	Amount        float64 `json:"transaction_amount"`
	Currency      string  `json:"currency_id"`
}
type Preapproval struct {
	ID         string     `json:"id"`
	Reference  string     `json:"external_reference"`
	Status     string     `json:"status"`
	Checkout   string     `json:"init_point"`
	Recurrence Recurrence `json:"auto_recurring"`
}
type Invoice struct {
	ID            json.Number `json:"id"`
	PreapprovalID string      `json:"preapproval_id"`
	DebitDate     time.Time   `json:"debit_date"`
	Payment       struct {
		ID json.Number `json:"id"`
	} `json:"payment"`
}
type Payment struct {
	ID       json.Number `json:"id"`
	Status   string      `json:"status"`
	Amount   float64     `json:"transaction_amount"`
	Refunded float64     `json:"transaction_amount_refunded"`
	Currency string      `json:"currency_id"`
}

func (p *Provider) request(ctx context.Context, method, path, key string, body, out any) error {
	var data []byte
	var err error
	if body != nil {
		data, err = json.Marshal(body)
		if err != nil {
			return err
		}
	}
	base := p.BaseURL
	if base == "" {
		base = "https://api.mercadopago.com"
	}
	req, err := http.NewRequestWithContext(ctx, method, base+path, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+p.Token)
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("X-Idempotency-Key", key)
	}
	client := p.HTTP
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("mercadopago: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &providerFailure{Status: resp.StatusCode}
	} // Never expose tokens, payer details or provider bodies.
	return json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(out)
}
func (p *Provider) Get(ctx context.Context, id string) (Preapproval, error) {
	var v Preapproval
	e := p.request(ctx, "GET", "/preapproval/"+url.PathEscape(id), "", nil, &v)
	return v, e
}
func (p *Provider) Create(ctx context.Context, ref, email, back string) (Preapproval, error) {
	var v Preapproval
	e := p.request(ctx, "POST", "/preapproval", ref, map[string]any{"reason": "Feedbacko — assinatura mensal", "external_reference": ref, "payer_email": email, "back_url": back, "status": "pending", "auto_recurring": Recurrence{1, "months", Amount, "BRL"}}, &v)
	return v, e
}
func (p *Provider) Find(ctx context.Context, ref string) ([]Preapproval, error) {
	var v struct {
		Results []Preapproval `json:"results"`
	}
	e := p.request(ctx, "GET", "/preapproval/search?external_reference="+url.QueryEscape(ref), "", nil, &v)
	return v.Results, e
}
func (p *Provider) Cancel(ctx context.Context, id string) (Preapproval, error) {
	var v Preapproval
	e := p.request(ctx, "PUT", "/preapproval/"+url.PathEscape(id), "", map[string]string{"status": "cancelled"}, &v)
	return v, e
}
func (p *Provider) Invoice(ctx context.Context, id string) (Invoice, error) {
	var v Invoice
	e := p.request(ctx, "GET", "/authorized_payments/"+url.PathEscape(id), "", nil, &v)
	return v, e
}
func (p *Provider) Payment(ctx context.Context, id string) (Payment, error) {
	var v Payment
	e := p.request(ctx, "GET", "/v1/payments/"+url.PathEscape(id), "", nil, &v)
	return v, e
}
func (p *Provider) Invoices(ctx context.Context, id string) ([]Invoice, error) {
	out := []Invoice{}
	for offset := 0; ; {
		var page struct {
			Results []Invoice `json:"results"`
			Paging  struct {
				Total int `json:"total"`
			} `json:"paging"`
		}
		e := p.request(ctx, "GET", "/authorized_payments/search?preapproval_id="+url.QueryEscape(id)+"&limit=100&offset="+strconv.Itoa(offset), "", nil, &page)
		if e != nil {
			return nil, e
		}
		out = append(out, page.Results...)
		offset += len(page.Results)
		if len(page.Results) == 0 || offset >= page.Paging.Total {
			return out, nil
		}
	}
}

// Verify authenticates the signed query ID. The request body is never an authority.
// Replays are harmless: the worker always re-fetches current provider resources.
func Verify(signature, requestID, id, secret string) bool {
	if secret == "" || requestID == "" || id == "" {
		return false
	}
	var ts, digest string
	for _, part := range strings.Split(signature, ",") {
		k, v, ok := strings.Cut(strings.TrimSpace(part), "=")
		if ok {
			switch k {
			case "ts":
				ts = v
			case "v1":
				digest = v
			}
		}
	}
	if _, err := strconv.ParseInt(ts, 10, 64); err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	fmt.Fprintf(mac, "id:%s;request-id:%s;ts:%s;", strings.ToLower(id), requestID, ts)
	decoded, err := hex.DecodeString(digest)
	return err == nil && hmac.Equal(mac.Sum(nil), decoded)
}
func validCheckout(raw string) bool {
	u, e := url.Parse(raw)
	return e == nil && u.Scheme == "https" && u.Host == "www.mercadopago.com.br" && u.User == nil
}
func validPreapproval(v Preapproval, ref string) bool {
	return v.ID != "" && v.Reference == ref && v.Recurrence == (Recurrence{1, "months", Amount, "BRL"})
}

// Calendar month, clamped to the last day (Jan 31 -> Feb 28, never March 3).
func periodEnd(start time.Time) time.Time {
	first := time.Date(start.Year(), start.Month()+1, 1, start.Hour(), start.Minute(), start.Second(), start.Nanosecond(), start.Location())
	last := time.Date(first.Year(), first.Month()+1, 0, 0, 0, 0, 0, start.Location()).Day()
	day := start.Day()
	if day > last {
		day = last
	}
	return first.AddDate(0, 0, day-1)
}
