-- Todas as relações de negócio carregam tenant_id. As chaves compostas abaixo
-- impedem que um registro de um espaço aponte para dados de outro espaço.
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE tenants (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name text NOT NULL,
  slug text NOT NULL UNIQUE,
  created_at timestamptz NOT NULL DEFAULT now()
);

INSERT INTO tenants (id, name, slug)
VALUES ('00000000-0000-4000-8000-000000000001', 'Estúdio Maré', 'estudio-mare')
ON CONFLICT DO NOTHING;

CREATE TABLE users (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name text NOT NULL,
  email text NOT NULL UNIQUE,
  password_hash text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE tenant_members (
  tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
  user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  role text NOT NULL CHECK (role IN ('owner', 'creator', 'reviewer')),
  PRIMARY KEY (tenant_id, user_id)
);

CREATE TABLE clients (
  id uuid NOT NULL DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
  name text NOT NULL,
  contact text,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id)
);

CREATE TABLE posts (
  id uuid NOT NULL DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
  client_id uuid NOT NULL,
  title text NOT NULL,
  kind text NOT NULL,
  format text NOT NULL,
  status text NOT NULL CHECK (status IN ('rascunho', 'em_revisao', 'ajustes', 'aprovado')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  delivery_at date NOT NULL,
  PRIMARY KEY (tenant_id, id),
  FOREIGN KEY (tenant_id, client_id) REFERENCES clients(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE revisions (
  id uuid NOT NULL DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL,
  post_id uuid NOT NULL,
  number integer NOT NULL CHECK (number > 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  UNIQUE (tenant_id, post_id, number),
  FOREIGN KEY (tenant_id, post_id) REFERENCES posts(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE pieces (
  id uuid NOT NULL DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL,
  revision_id uuid NOT NULL,
  position integer NOT NULL CHECK (position > 0),
  object_key text NOT NULL,
  headline text NOT NULL DEFAULT '',
  caption text NOT NULL DEFAULT '',
  palette text NOT NULL DEFAULT 'lavanda',
  PRIMARY KEY (tenant_id, id),
  UNIQUE (tenant_id, revision_id, position),
  FOREIGN KEY (tenant_id, revision_id) REFERENCES revisions(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE review_links (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL,
  revision_id uuid NOT NULL,
  token_hash bytea NOT NULL UNIQUE,
  token text NOT NULL UNIQUE,
  expires_at timestamptz,
  revoked_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY (tenant_id, revision_id) REFERENCES revisions(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE piece_feedback (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL,
  piece_id uuid NOT NULL,
  reviewer_name text NOT NULL DEFAULT 'Cliente',
  decision text NOT NULL DEFAULT 'pendente' CHECK (decision IN ('pendente', 'aprovado', 'ajustes')),
  comment text,
  created_at timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY (tenant_id, piece_id) REFERENCES pieces(tenant_id, id) ON DELETE CASCADE
);

CREATE INDEX posts_tenant_delivery_idx ON posts (tenant_id, delivery_at, created_at DESC);
CREATE INDEX feedback_tenant_piece_idx ON piece_feedback (tenant_id, piece_id, created_at DESC);
