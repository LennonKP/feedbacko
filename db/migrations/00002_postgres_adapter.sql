-- Compatibilidade para volumes locais criados antes do adapter PostgreSQL.
INSERT INTO tenants (id, name, slug)
VALUES ('00000000-0000-4000-8000-000000000001', 'Estúdio Maré', 'estudio-mare')
ON CONFLICT DO NOTHING;

ALTER TABLE pieces ADD COLUMN IF NOT EXISTS headline text NOT NULL DEFAULT '';
ALTER TABLE pieces ADD COLUMN IF NOT EXISTS palette text NOT NULL DEFAULT 'lavanda';

ALTER TABLE review_links ADD COLUMN IF NOT EXISTS token text;
UPDATE review_links SET token = id::text WHERE token IS NULL;
ALTER TABLE review_links ALTER COLUMN token SET NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS review_links_token_idx ON review_links (token);
