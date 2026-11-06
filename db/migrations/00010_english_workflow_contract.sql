-- Canonicalize persisted workflow values. HTTP aliases keep old public URLs
-- working, while storage and new contracts use the English vocabulary.
-- Drop the legacy checks before translating values. The migration runner wraps
-- each file in a transaction, so a failure rolls back both schema and data.
ALTER TABLE posts DROP CONSTRAINT IF EXISTS posts_status_check;
ALTER TABLE piece_feedback DROP CONSTRAINT IF EXISTS piece_feedback_decision_check;
ALTER TABLE piece_feedback DROP CONSTRAINT IF EXISTS piece_feedback_author_role_check;

UPDATE posts SET status = CASE status
  WHEN 'rascunho' THEN 'draft'
  WHEN 'em_revisao' THEN 'in_review'
  WHEN 'ajustes' THEN 'changes_requested'
  WHEN 'aprovado' THEN 'approved'
  ELSE status
END;

UPDATE piece_feedback SET decision = CASE decision
  WHEN 'pendente' THEN 'pending'
  WHEN 'ajustes' THEN 'changes_requested'
  WHEN 'aprovado' THEN 'approved'
  ELSE decision
END;

UPDATE piece_feedback SET author_role = 'client' WHERE author_role = 'cliente';

ALTER TABLE posts ADD CONSTRAINT posts_status_check
  CHECK (status IN ('draft', 'in_review', 'changes_requested', 'approved'));

ALTER TABLE piece_feedback ADD CONSTRAINT piece_feedback_decision_check
  CHECK (decision IN ('pending', 'approved', 'changes_requested'));

ALTER TABLE piece_feedback ADD CONSTRAINT piece_feedback_author_role_check
  CHECK (author_role IN ('client', 'designer'));

CREATE INDEX IF NOT EXISTS posts_tenant_status_delivery_idx
  ON posts (tenant_id, status, delivery_at, created_at DESC);
