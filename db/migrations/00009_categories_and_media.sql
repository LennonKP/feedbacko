CREATE TABLE categories (
  id uuid NOT NULL DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
  name text NOT NULL CHECK (char_length(name) BETWEEN 2 AND 80),
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id)
);

CREATE UNIQUE INDEX categories_tenant_name_idx
  ON categories (tenant_id, lower(name));

INSERT INTO categories (tenant_id, name)
SELECT DISTINCT tenant_id, kind
FROM posts
WHERE btrim(kind) <> ''
ON CONFLICT DO NOTHING;

ALTER TABLE posts ADD COLUMN category_id uuid;

UPDATE posts p
SET category_id = c.id
FROM categories c
WHERE c.tenant_id = p.tenant_id
  AND lower(c.name) = lower(p.kind);

ALTER TABLE posts ADD CONSTRAINT posts_category_fk
  FOREIGN KEY (tenant_id, category_id)
  REFERENCES categories (tenant_id, id);

CREATE INDEX posts_tenant_category_idx
  ON posts (tenant_id, category_id, delivery_at);

ALTER TABLE pieces ADD COLUMN media_type text NOT NULL DEFAULT 'image/webp';

UPDATE pieces
SET media_type = CASE
  WHEN lower(object_key) LIKE '%.avif' THEN 'image/avif'
  WHEN lower(object_key) LIKE '%.gif' THEN 'image/gif'
  WHEN lower(object_key) LIKE '%.jpg' OR lower(object_key) LIKE '%.jpeg' THEN 'image/jpeg'
  WHEN lower(object_key) LIKE '%.png' THEN 'image/png'
  WHEN lower(object_key) LIKE '%.mp4' THEN 'video/mp4'
  WHEN lower(object_key) LIKE '%.webm' THEN 'video/webm'
  WHEN lower(object_key) LIKE '%.mov' THEN 'video/quicktime'
  ELSE 'image/webp'
END;
