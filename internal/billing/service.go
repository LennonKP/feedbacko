package billing

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	Pool              *pgxpool.Pool
	Provider          *Provider
	WebOrigin, Secret string
}
type Subscription struct {
	ID              string  `json:"-"`
	ProviderID      *string `json:"-"`
	Status          string  `json:"status"`
	Checkout        string  `json:"checkoutUrl,omitempty"`
	CancelRequested bool    `json:"cancelRequested"`
}
type Account struct {
	Enabled      bool          `json:"enabled"`
	Amount       int           `json:"amount"`
	Currency     string        `json:"currency"`
	Subscription *Subscription `json:"subscription"`
	PaidThrough  *time.Time    `json:"paidThrough"`
}

func (s *Service) Enabled() bool {
	return s.Provider != nil && s.Provider.Token != "" && s.Secret != ""
}
func lock(ctx context.Context, tx pgx.Tx, user string) error {
	_, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,38217))`, user)
	return e
}
func latest(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, user string) (Subscription, error) {
	var v Subscription
	e := q.QueryRow(ctx, `SELECT id::text,provider_id,status,checkout_url,cancel_requested FROM billing_subscriptions WHERE user_id=$1 ORDER BY created_at DESC,id DESC LIMIT 1`, user).Scan(&v.ID, &v.ProviderID, &v.Status, &v.Checkout, &v.CancelRequested)
	return v, e
}
func (s *Service) Account(ctx context.Context, user string) (Account, error) {
	a := Account{Enabled: s.Enabled(), Amount: Amount, Currency: "BRL"}
	v, e := latest(ctx, s.Pool, user)
	if e != nil && !errors.Is(e, pgx.ErrNoRows) {
		return a, e
	}
	if e == nil {
		a.Subscription = &v
	}
	e = s.Pool.QueryRow(ctx, `SELECT max(period_end) FROM billing_invoices i JOIN billing_subscriptions b ON b.id=i.billing_id WHERE b.user_id=$1 AND i.status='approved' AND i.period_start<=now()`, user).Scan(&a.PaidThrough)
	return a, e
}
func (s *Service) Checkout(ctx context.Context, user string) (string, error) {
	if !s.Enabled() {
		return "", ErrUnavailable
	}
	tx, e := s.Pool.Begin(ctx)
	if e != nil {
		return "", e
	}
	defer tx.Rollback(ctx)
	if e = lock(ctx, tx, user); e != nil {
		return "", e
	}
	var hasAccess bool
	e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM subscriptions WHERE user_id=$1 AND starts_at<=now() AND(ends_at IS NULL OR ends_at>now()))`, user).Scan(&hasAccess)
	if e != nil {
		return "", e
	}
	if hasAccess {
		return "", ErrConflict
	}
	v, e := latest(ctx, tx, user)
	fresh := errors.Is(e, pgx.ErrNoRows) || (e == nil && v.Status == "cancelled")
	if e != nil && !errors.Is(e, pgx.ErrNoRows) {
		return "", e
	}
	if !fresh && (v.CancelRequested || v.Status == "authorized" || v.Status == "paused") {
		return "", ErrConflict
	}
	if !fresh && v.Checkout != "" {
		return v.Checkout, tx.Commit(ctx)
	}
	var email string
	if e = tx.QueryRow(ctx, `SELECT email FROM users WHERE id=$1`, user).Scan(&email); e != nil {
		return "", e
	}
	if fresh {
		// A durable reference is committed before calling MP. An ambiguous POST is
		// recovered by search; never create another subscription blindly on retry.
		v = Subscription{ID: uuid.NewString(), Status: "creating"}
		_, e = tx.Exec(ctx, `INSERT INTO billing_subscriptions(id,user_id) VALUES($1,$2)`, v.ID, user)
		if e != nil {
			return "", e
		}
	}
	if e = tx.Commit(ctx); e != nil {
		return "", e
	}
	var remote Preapproval
	if fresh {
		remote, e = s.Provider.Create(ctx, v.ID, email, s.WebOrigin+"/times?checkout=return")
	} else {
		var found []Preapproval
		found, e = s.Provider.Find(ctx, v.ID)
		if e == nil {
			if len(found) != 1 {
				return "", ErrUnavailable
			}
			remote = found[0]
		}
	}
	if e != nil {
		var rejection *providerFailure
		if fresh && errors.As(e, &rejection) && (rejection.Status == 400 || rejection.Status == 401 || rejection.Status == 403 || rejection.Status == 422) {
			// A definitive rejection cannot have created a subscription. An ambiguous
			// timeout/5xx is deliberately left in creating for search-based recovery.
			if _, saveErr := s.Pool.Exec(ctx, `UPDATE billing_subscriptions SET status='cancelled' WHERE id=$1 AND provider_id IS NULL`, v.ID); saveErr != nil {
				return "", saveErr
			}
		}
		return "", e
	}
	if !validPreapproval(remote, v.ID) || !validCheckout(remote.Checkout) {
		return "", fmt.Errorf("resposta de checkout inválida")
	}
	if e = s.bind(ctx, user, v.ID, remote); e != nil {
		return "", e
	}
	return remote.Checkout, nil
}
func (s *Service) bind(ctx context.Context, user, id string, v Preapproval) error {
	tx, e := s.Pool.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	if e = lock(ctx, tx, user); e != nil {
		return e
	}
	// Binding does not activate access. Only verified paid invoices do.
	_, e = tx.Exec(ctx, `UPDATE billing_subscriptions SET provider_id=$2,checkout_url=$3 WHERE id=$1 AND(provider_id IS NULL OR provider_id=$2)`, id, v.ID, v.Checkout)
	if e != nil {
		return e
	}
	return tx.Commit(ctx)
}
func (s *Service) Cancel(ctx context.Context, user string) error {
	if !s.Enabled() {
		return ErrUnavailable
	}
	// Persist intent first, so a provider timeout or a lost response is retried.
	tag, e := s.Pool.Exec(ctx, `UPDATE billing_subscriptions SET cancel_requested=true WHERE user_id=$1 AND status<>'cancelled'`, user)
	if e != nil {
		return e
	}
	if tag.RowsAffected() == 0 {
		return nil
	}
	return s.SyncUser(ctx, user)
}
func (s *Service) SyncUser(ctx context.Context, user string) error {
	if !s.Enabled() {
		return ErrUnavailable
	}
	tx, e := s.Pool.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	// Serialize fetch + apply: delayed notifications cannot overwrite newer data.
	if e = lock(ctx, tx, user); e != nil {
		return e
	}
	rows, e := tx.Query(ctx, `SELECT id::text,provider_id,status,cancel_requested FROM billing_subscriptions WHERE user_id=$1 ORDER BY created_at`, user)
	if e != nil {
		return e
	}
	var all []Subscription
	for rows.Next() {
		var v Subscription
		if e = rows.Scan(&v.ID, &v.ProviderID, &v.Status, &v.CancelRequested); e != nil {
			rows.Close()
			return e
		}
		all = append(all, v)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return e
	}
	for _, v := range all {
		if v.Status == "cancelled" && v.ProviderID == nil {
			continue
		}
		var remote Preapproval
		if v.ProviderID == nil {
			found, err := s.Provider.Find(ctx, v.ID)
			if err != nil {
				return err
			}
			if len(found) == 0 {
				if v.CancelRequested {
					return ErrUnavailable
				}
				continue
			}
			if len(found) != 1 {
				return errors.New("referência de cobrança duplicada")
			}
			remote = found[0]
		} else {
			remote, e = s.Provider.Get(ctx, *v.ProviderID)
			if e != nil {
				return e
			}
		}
		if !validPreapproval(remote, v.ID) || (v.ProviderID != nil && remote.ID != *v.ProviderID) {
			return errors.New("assinatura divergente")
		}
		if v.CancelRequested && remote.Status != "cancelled" {
			remote, e = s.Provider.Cancel(ctx, remote.ID)
			if e != nil {
				return e
			}
			if !validPreapproval(remote, v.ID) || remote.Status != "cancelled" {
				return errors.New("cancelamento não confirmado")
			}
		}
		switch remote.Status {
		case "pending", "authorized", "paused", "cancelled":
		default:
			return errors.New("status de assinatura desconhecido")
		}
		checkout := ""
		if validCheckout(remote.Checkout) {
			checkout = remote.Checkout
		}
		_, e = tx.Exec(ctx, `UPDATE billing_subscriptions SET provider_id=$2,status=$3,checkout_url=$4,synced_at=now() WHERE id=$1`, v.ID, remote.ID, remote.Status, checkout)
		if e != nil {
			return e
		}
		invoices, err := s.Provider.Invoices(ctx, remote.ID)
		if err != nil {
			return err
		}
		// Also revisit stored invoices: refunds/chargebacks may disappear from search.
		known, err := tx.Query(ctx, `SELECT id FROM billing_invoices WHERE billing_id=$1`, v.ID)
		if err != nil {
			return err
		}
		ids := map[string]bool{}
		for _, i := range invoices {
			ids[i.ID.String()] = true
		}
		var missing []string
		for known.Next() {
			var id string
			if err = known.Scan(&id); err != nil {
				known.Close()
				return err
			}
			if !ids[id] {
				missing = append(missing, id)
			}
		}
		err = known.Err()
		known.Close()
		if err != nil {
			return err
		}
		for _, id := range missing {
			i, err := s.Provider.Invoice(ctx, id)
			if err != nil {
				return err
			}
			invoices = append(invoices, i)
		}
		for _, i := range invoices {
			if i.PreapprovalID != remote.ID || i.ID.String() == "" || i.DebitDate.IsZero() {
				return errors.New("fatura divergente")
			}
			status := "pending"
			paymentID := i.Payment.ID.String()
			if paymentID != "" && paymentID != "0" {
				p, err := s.Provider.Payment(ctx, paymentID)
				if err != nil {
					return err
				}
				if p.ID.String() != paymentID {
					return errors.New("pagamento divergente")
				}
				status = p.Status
				if status == "approved" && (p.Amount != Amount || p.Currency != "BRL" || p.Refunded != 0) {
					status = "invalid"
				}
			}
			_, err = tx.Exec(ctx, `INSERT INTO billing_invoices(id,billing_id,payment_id,status,period_start,period_end) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(id) DO UPDATE SET payment_id=EXCLUDED.payment_id,status=EXCLUDED.status,updated_at=now() WHERE billing_invoices.billing_id=EXCLUDED.billing_id`, i.ID.String(), v.ID, paymentID, status, i.DebitDate, periodEnd(i.DebitDate))
			if err != nil {
				return err
			}
		}
	}
	// Recompute from the ledger; duplicate events never extend an already paid month.
	var end *time.Time
	var source *string
	e = tx.QueryRow(ctx, `SELECT i.period_end,i.billing_id::text FROM billing_invoices i JOIN billing_subscriptions b ON b.id=i.billing_id WHERE b.user_id=$1 AND i.status='approved' AND i.period_start<=now() AND i.period_end>now() ORDER BY i.period_end DESC LIMIT 1`, user).Scan(&end, &source)
	if errors.Is(e, pgx.ErrNoRows) {
		_, e = tx.Exec(ctx, `DELETE FROM subscriptions WHERE user_id=$1 AND billing_id IS NOT NULL`, user)
	} else if e == nil {
		_, e = tx.Exec(ctx, `INSERT INTO subscriptions(user_id,plan_code,ends_at,billing_id) VALUES($1,'feedbacko',$2,$3) ON CONFLICT(user_id) DO UPDATE SET plan_code='feedbacko',starts_at=now(),ends_at=EXCLUDED.ends_at,billing_id=EXCLUDED.billing_id WHERE subscriptions.billing_id IS NOT NULL OR subscriptions.ends_at<=now()`, user, end, source)
	}
	if e != nil {
		return e
	}
	return tx.Commit(ctx)
}
func (s *Service) Enqueue(ctx context.Context, topic, id string) error {
	_, e := s.Pool.Exec(ctx, `INSERT INTO billing_webhooks(topic,resource_id) VALUES($1,$2)`, topic, id)
	return e
}
func (s *Service) process(ctx context.Context, topic, id string) error {
	var user string
	switch topic {
	case "subscription_preapproval":
		remote, e := s.Provider.Get(ctx, id)
		if e != nil {
			return e
		}
		e = s.Pool.QueryRow(ctx, `SELECT user_id::text FROM billing_subscriptions WHERE id::text=$1 AND(provider_id IS NULL OR provider_id=$2)`, remote.Reference, id).Scan(&user)
		if errors.Is(e, pgx.ErrNoRows) {
			return nil
		}
		if e != nil {
			return e
		}
	case "subscription_authorized_payment":
		i, e := s.Provider.Invoice(ctx, id)
		if e != nil {
			return e
		}
		remote, e := s.Provider.Get(ctx, i.PreapprovalID)
		if e != nil {
			return e
		}
		e = s.Pool.QueryRow(ctx, `SELECT user_id::text FROM billing_subscriptions WHERE id::text=$1`, remote.Reference).Scan(&user)
		if errors.Is(e, pgx.ErrNoRows) {
			return nil
		}
		if e != nil {
			return e
		}
	case "payment":
		e := s.Pool.QueryRow(ctx, `SELECT b.user_id::text FROM billing_invoices i JOIN billing_subscriptions b ON b.id=i.billing_id WHERE i.payment_id=$1 LIMIT 1`, id).Scan(&user)
		if errors.Is(e, pgx.ErrNoRows) {
			return nil
		}
		if e != nil {
			return e
		}
	default:
		return nil
	}
	return s.SyncUser(ctx, user)
}

// Run uses a durable retry queue and periodic reconciliation to recover missed webhooks.
func (s *Service) Run(ctx context.Context) {
	tick := time.NewTicker(3 * time.Second)
	defer tick.Stop()
	nextReconcile := time.Time{}
	for {
		if time.Now().After(nextReconcile) {
			if e := s.Reconcile(ctx); e != nil {
				log.Printf("billing reconcile: %v", e)
			}
			nextReconcile = time.Now().Add(5 * time.Minute)
		}
		for n := 0; n < 20; n++ {
			ok, e := s.DeliverOne(ctx)
			if e != nil {
				log.Printf("billing retry: %v", e)
			}
			if !ok {
				break
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
func (s *Service) DeliverOne(ctx context.Context) (bool, error) {
	var id int64
	var topic, resource string
	e := s.Pool.QueryRow(ctx, `UPDATE billing_webhooks SET available_at=now()+interval '5 minutes',attempts=attempts+1 WHERE id=(SELECT id FROM billing_webhooks WHERE available_at<=now() ORDER BY id FOR UPDATE SKIP LOCKED LIMIT 1) RETURNING id,topic,resource_id`).Scan(&id, &topic, &resource)
	if errors.Is(e, pgx.ErrNoRows) {
		return false, nil
	}
	if e != nil {
		return false, e
	}
	work, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	if e = s.process(work, topic, resource); e != nil {
		return true, e
	}
	_, e = s.Pool.Exec(ctx, `DELETE FROM billing_webhooks WHERE id=$1`, id)
	return true, e
}

// Reconcile also runs from a scheduled job when the host suspends background CPU.
func (s *Service) Reconcile(ctx context.Context) error {
	rows, e := s.Pool.Query(ctx, `SELECT DISTINCT user_id::text FROM billing_subscriptions`)
	if e != nil {
		return e
	}
	var users []string
	for rows.Next() {
		var u string
		if e = rows.Scan(&u); e != nil {
			rows.Close()
			return e
		}
		users = append(users, u)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return e
	}
	var failures []error
	for _, u := range users {
		work, cancel := context.WithTimeout(ctx, 2*time.Minute)
		e = s.SyncUser(work, u)
		cancel()
		if e != nil {
			failures = append(failures, e)
		}
	}
	return errors.Join(failures...)
}
