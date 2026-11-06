ALTER TABLE posts
    ADD COLUMN IF NOT EXISTS description text NOT NULL DEFAULT '';

-- Links anteriores eram criados junto com o post. Esses posts já estavam
-- expostos para o cliente e, portanto, não são rascunhos privados.
UPDATE posts p
SET status = 'em_revisao'
WHERE p.status = 'rascunho'
  AND EXISTS (
      SELECT 1
      FROM revisions rv
      JOIN review_links rl
        ON rl.tenant_id = rv.tenant_id
       AND rl.revision_id = rv.id
      WHERE rv.tenant_id = p.tenant_id
        AND rv.post_id = p.id
        AND rl.revoked_at IS NULL
  );
