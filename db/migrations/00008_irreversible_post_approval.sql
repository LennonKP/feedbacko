-- A aprovação passa a concluir o post inteiro. Normaliza decisões criadas pela
-- regra anterior, na qual um carrossel podia ficar parcialmente aprovado.
WITH latest_revisions AS (
  SELECT DISTINCT ON (tenant_id, post_id) tenant_id, post_id, id
  FROM revisions
  ORDER BY tenant_id, post_id, number DESC
), approved_posts AS (
  SELECT DISTINCT lr.tenant_id, lr.post_id, lr.id AS revision_id
  FROM latest_revisions lr
  JOIN pieces pc
    ON pc.tenant_id = lr.tenant_id
   AND pc.revision_id = lr.id
  WHERE EXISTS (
    SELECT 1
    FROM piece_feedback pf
    WHERE pf.tenant_id = pc.tenant_id
      AND pf.piece_id = pc.id
      AND pf.decision = 'aprovado'
      AND NOT EXISTS (
        SELECT 1
        FROM piece_feedback newer
        WHERE newer.tenant_id = pf.tenant_id
          AND newer.piece_id = pf.piece_id
          AND newer.decision IN ('aprovado', 'ajustes')
          AND (newer.created_at, newer.id) > (pf.created_at, pf.id)
      )
  )
), pieces_to_approve AS (
  SELECT ap.tenant_id, ap.post_id, pc.id AS piece_id
  FROM approved_posts ap
  JOIN pieces pc
    ON pc.tenant_id = ap.tenant_id
   AND pc.revision_id = ap.revision_id
)
INSERT INTO piece_feedback (tenant_id, piece_id, reviewer_name, decision)
SELECT tenant_id, piece_id, 'Cliente', 'aprovado'
FROM pieces_to_approve;

UPDATE posts p
SET status = 'aprovado', updated_at = now()
WHERE EXISTS (
  SELECT 1
  FROM revisions rv
  JOIN pieces pc
    ON pc.tenant_id = rv.tenant_id
   AND pc.revision_id = rv.id
  JOIN piece_feedback pf
    ON pf.tenant_id = pc.tenant_id
   AND pf.piece_id = pc.id
   AND pf.decision = 'aprovado'
  WHERE rv.tenant_id = p.tenant_id
    AND rv.post_id = p.id
    AND rv.number = (
      SELECT MAX(latest.number)
      FROM revisions latest
      WHERE latest.tenant_id = p.tenant_id
        AND latest.post_id = p.id
    )
    AND NOT EXISTS (
      SELECT 1
      FROM piece_feedback newer
      WHERE newer.tenant_id = pf.tenant_id
        AND newer.piece_id = pf.piece_id
        AND newer.decision IN ('aprovado', 'ajustes')
        AND (newer.created_at, newer.id) > (pf.created_at, pf.id)
    )
);
