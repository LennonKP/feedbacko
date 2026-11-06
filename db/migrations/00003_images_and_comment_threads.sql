ALTER TABLE piece_feedback
    ADD COLUMN IF NOT EXISTS author_role text NOT NULL DEFAULT 'cliente'
        CHECK (author_role IN ('cliente', 'designer')),
    ADD COLUMN IF NOT EXISTS parent_id uuid REFERENCES piece_feedback(id),
    ADD COLUMN IF NOT EXISTS resolved boolean NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS resolved_at timestamptz;

CREATE INDEX IF NOT EXISTS piece_feedback_parent_idx
    ON piece_feedback (tenant_id, parent_id)
    WHERE parent_id IS NOT NULL;

ALTER TABLE posts ALTER COLUMN format SET DEFAULT '';
