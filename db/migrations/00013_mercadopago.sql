INSERT INTO plans(code,title) VALUES('feedbacko','Feedbacko · R$ 50/mês');
-- Administrative grants remain separate: billing only owns rows carrying this reference.
CREATE TABLE billing_subscriptions (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 user_id uuid NOT NULL REFERENCES users(id),
 provider_id text UNIQUE,
 status text NOT NULL DEFAULT 'creating' CHECK(status IN ('creating','pending','authorized','paused','cancelled')),
 checkout_url text NOT NULL DEFAULT '',
 created_at timestamptz NOT NULL DEFAULT now(),
 synced_at timestamptz,
 cancel_requested boolean NOT NULL DEFAULT false
);
CREATE UNIQUE INDEX billing_one_open ON billing_subscriptions(user_id) WHERE status<>'cancelled';
ALTER TABLE subscriptions ADD COLUMN billing_id uuid REFERENCES billing_subscriptions(id);
CREATE TABLE billing_invoices (
 id text PRIMARY KEY,
 billing_id uuid NOT NULL REFERENCES billing_subscriptions(id),
 payment_id text,
 status text NOT NULL,
 period_start timestamptz NOT NULL,
 period_end timestamptz NOT NULL,
 updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX billing_invoice_payment ON billing_invoices(payment_id);
CREATE TABLE billing_webhooks (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 topic text NOT NULL,
 resource_id text NOT NULL,
 available_at timestamptz NOT NULL DEFAULT now(),
 attempts integer NOT NULL DEFAULT 0,
 created_at timestamptz NOT NULL DEFAULT now()
);
