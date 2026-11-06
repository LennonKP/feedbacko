CREATE TABLE client_share_links (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    client_id uuid NOT NULL,
    token_hash bytea NOT NULL UNIQUE,
    token text NOT NULL UNIQUE,
    revoked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (tenant_id, client_id)
        REFERENCES clients(tenant_id, id)
        ON DELETE CASCADE
);

CREATE UNIQUE INDEX client_share_links_active_client_idx
    ON client_share_links (tenant_id, client_id)
    WHERE revoked_at IS NULL;
