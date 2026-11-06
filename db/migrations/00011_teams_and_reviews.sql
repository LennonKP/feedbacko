-- Additive migration: existing clients/posts remain in their original space.
CREATE TABLE plans (
  code text PRIMARY KEY,
  title text NOT NULL,
  max_teams integer NOT NULL CHECK (max_teams > 0)
);
INSERT INTO plans VALUES ('individual', 'Individual', 5), ('studio', 'Estúdio', 25);
CREATE TABLE subscriptions (
  user_id uuid PRIMARY KEY REFERENCES users(id),
  plan_code text NOT NULL REFERENCES plans(code),
  starts_at timestamptz NOT NULL DEFAULT now(),
  ends_at timestamptz,
  CHECK (ends_at IS NULL OR ends_at > starts_at)
);
ALTER TABLE tenants ADD COLUMN owner_id uuid REFERENCES users(id);
UPDATE tenants t SET owner_id=(SELECT tm.user_id FROM tenant_members tm WHERE tm.tenant_id=t.id AND tm.role IN ('owner','creator') ORDER BY CASE tm.role WHEN 'owner' THEN 0 ELSE 1 END,tm.user_id LIMIT 1);
-- Existing administrators retain the ability to operate their current spaces.
INSERT INTO subscriptions(user_id,plan_code) SELECT DISTINCT owner_id,'studio' FROM tenants WHERE owner_id IS NOT NULL;
UPDATE tenant_members tm SET role='owner' FROM tenants t WHERE t.id=tm.tenant_id AND t.owner_id=tm.user_id;
UPDATE tenant_members tm SET role='creator' FROM tenants t WHERE t.id=tm.tenant_id AND tm.role='owner' AND tm.user_id<>t.owner_id;
CREATE UNIQUE INDEX tenant_single_owner ON tenant_members(tenant_id) WHERE role='owner';
CREATE INDEX tenants_owner_idx ON tenants(owner_id);
CREATE TABLE team_invitations (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
  email text NOT NULL,
  role text NOT NULL CHECK (role IN ('creator','reviewer')),
  token_hash bytea NOT NULL UNIQUE,
  invited_by uuid NOT NULL REFERENCES users(id),
  created_at timestamptz NOT NULL DEFAULT now(),
  expires_at timestamptz NOT NULL,
  accepted_at timestamptz,
  accepted_by uuid REFERENCES users(id),
  revoked_at timestamptz,
  sent_at timestamptz
);
CREATE INDEX invitations_team_idx ON team_invitations(tenant_id,created_at);
-- Queue stores encrypted messages; invitation bearer credentials never appear in plaintext at rest.
CREATE TABLE mail_outbox (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  invitation_id uuid NOT NULL REFERENCES team_invitations(id) ON DELETE CASCADE,
  payload bytea NOT NULL,
  attempts integer NOT NULL DEFAULT 0,
  available_at timestamptz NOT NULL DEFAULT now(),
  delivered_at timestamptz
);
ALTER TABLE posts ADD COLUMN review_cycle text NOT NULL DEFAULT 'draft' CHECK (review_cycle IN ('draft','sent','closed'));
UPDATE posts SET review_cycle='sent' WHERE status<>'draft';
CREATE TABLE review_rounds (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL,
  post_id uuid NOT NULL,
  number integer NOT NULL,
  policy text NOT NULL CHECK (policy IN ('all','specific')),
  visibility text NOT NULL CHECK (visibility IN ('team','specific')),
  snapshot jsonb NOT NULL,
  created_by uuid NOT NULL REFERENCES users(id),
  created_at timestamptz NOT NULL DEFAULT now(),
  closed_at timestamptz,
  UNIQUE(tenant_id,post_id,number),
  FOREIGN KEY(tenant_id,post_id) REFERENCES posts(tenant_id,id) ON DELETE CASCADE
);
CREATE TABLE round_participants (
  round_id uuid NOT NULL REFERENCES review_rounds(id) ON DELETE CASCADE,
  user_id uuid NOT NULL REFERENCES users(id),
  name text NOT NULL,
  required boolean NOT NULL,
  PRIMARY KEY(round_id,user_id)
);
CREATE TABLE round_files (
  round_id uuid NOT NULL REFERENCES review_rounds(id) ON DELETE CASCADE,
  object_key text NOT NULL,
  PRIMARY KEY(round_id,object_key)
);
CREATE INDEX round_files_key_idx ON round_files(object_key);
CREATE TABLE review_decisions (
  sequence bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  round_id uuid NOT NULL REFERENCES review_rounds(id) ON DELETE CASCADE,
  user_id uuid NOT NULL REFERENCES users(id),
  author_name text NOT NULL,
  decision text NOT NULL CHECK (decision IN ('approved','changes_requested')),
  reason text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE round_comments (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  round_id uuid NOT NULL REFERENCES review_rounds(id) ON DELETE CASCADE,
  piece_id text NOT NULL,
  user_id uuid NOT NULL REFERENCES users(id),
  author_name text NOT NULL,
  content text NOT NULL CHECK (length(content) BETWEEN 2 AND 5000),
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX round_decisions_idx ON review_decisions(round_id,sequence);
CREATE INDEX rounds_post_idx ON review_rounds(tenant_id,post_id,number DESC);
-- A projection only: no approval state is stored on the delivery.
CREATE VIEW post_review_state AS
SELECT p.tenant_id,p.id AS post_id,
 CASE WHEN rr.id IS NULL THEN '' ELSE outcome.approval END AS approval_status,
 CASE WHEN rr.id IS NULL OR p.status='draft' THEN p.status
      WHEN outcome.approval='approved' THEN 'approved'
      WHEN outcome.approval='changes_requested' THEN 'changes_requested'
      ELSE 'in_review' END AS effective_status
FROM posts p
LEFT JOIN LATERAL (SELECT id FROM review_rounds WHERE tenant_id=p.tenant_id AND post_id=p.id ORDER BY number DESC LIMIT 1) rr ON true
LEFT JOIN LATERAL (
 SELECT CASE WHEN bool_or(d.decision='changes_requested') THEN 'changes_requested'
  WHEN count(*)>0 AND bool_and(COALESCE(d.decision,'pending')='approved') THEN 'approved'
  ELSE 'pending' END AS approval
 FROM round_participants rp
 LEFT JOIN LATERAL(SELECT decision FROM review_decisions WHERE round_id=rp.round_id AND user_id=rp.user_id ORDER BY sequence DESC LIMIT 1) d ON true
 WHERE rp.round_id=rr.id AND rp.required
) outcome ON true;
