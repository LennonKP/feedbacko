DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'piece_feedback_tenant_id_id_unique') THEN
        ALTER TABLE piece_feedback
            ADD CONSTRAINT piece_feedback_tenant_id_id_unique UNIQUE (tenant_id, id);
    END IF;
END $$;

ALTER TABLE piece_feedback
    DROP CONSTRAINT IF EXISTS piece_feedback_parent_id_fkey;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'piece_feedback_parent_tenant_fkey') THEN
        ALTER TABLE piece_feedback
            ADD CONSTRAINT piece_feedback_parent_tenant_fkey
            FOREIGN KEY (tenant_id, parent_id)
            REFERENCES piece_feedback (tenant_id, id);
    END IF;
END $$;
