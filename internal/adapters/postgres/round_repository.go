package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"feedbacko/internal/collaboration"
	"github.com/jackc/pgx/v5"
	"strings"
)

const visiblePostSQL = `SELECT p.id::text FROM posts p JOIN tenant_members m ON m.tenant_id=p.tenant_id AND m.user_id=$2 LEFT JOIN LATERAL(SELECT id,visibility FROM review_rounds WHERE tenant_id=p.tenant_id AND post_id=p.id ORDER BY number DESC LIMIT 1) rr ON true WHERE p.tenant_id=$1 AND (m.role='owner' OR ((m.role='creator' OR p.status<>'draft') AND (rr.id IS NULL AND m.role='creator' OR rr.visibility='team' OR EXISTS(SELECT 1 FROM round_participants rp WHERE rp.round_id=rr.id AND rp.user_id=$2))))`

func (c *CollaborationRepository) VisiblePostIDs(ctx context.Context, user, team string) ([]string, error) {
	return objectKeys(ctx, c.pool, visiblePostSQL, team, user)
}
func visible(ctx context.Context, db database, user, team, post string) error {
	var ok bool
	err := db.QueryRow(ctx, `SELECT EXISTS(`+visiblePostSQL+` AND p.id=$3)`, team, user, post).Scan(&ok)
	if err != nil {
		return err
	}
	if !ok {
		return collaboration.ErrNotFound
	}
	return nil
}
func roundActive(ctx context.Context, tx pgx.Tx, user, team, post string) (string, string, error) {
	if err := lockTeam(ctx, tx, team); err != nil {
		return "", "", err
	}
	var role string
	err := tx.QueryRow(ctx, `SELECT m.role FROM tenant_members m JOIN tenants t ON t.id=m.tenant_id JOIN subscriptions s ON s.user_id=t.owner_id WHERE m.tenant_id=$1 AND m.user_id=$2 AND s.starts_at<=now() AND(s.ends_at IS NULL OR s.ends_at>now()) FOR SHARE OF m,t,s`, team, user).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", collaboration.ErrForbidden
	}
	if err != nil {
		return "", "", err
	}
	var cycle string
	err = tx.QueryRow(ctx, `SELECT review_cycle FROM posts WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, team, post).Scan(&cycle)
	if errors.Is(err, pgx.ErrNoRows) {
		err = collaboration.ErrNotFound
	}
	return role, cycle, err
}
func (c *CollaborationRepository) StartRound(ctx context.Context, user, team, post string, input collaboration.RoundInput) (collaboration.Round, error) {
	if (input.Policy != "all" && input.Policy != "specific") || (input.Visibility != "team" && input.Visibility != "specific") || len(input.Approvers) > 100 || len(input.Viewers) > 100 {
		return collaboration.Round{}, collaboration.ErrInvalid
	}
	tx, err := c.pool.Begin(ctx)
	if err != nil {
		return collaboration.Round{}, err
	}
	defer tx.Rollback(ctx)
	role, cycle, err := roundActive(ctx, tx, user, team, post)
	if err != nil {
		return collaboration.Round{}, err
	}
	if role == "reviewer" || cycle == "closed" {
		return collaboration.Round{}, collaboration.ErrForbidden
	}
	if err = visible(ctx, tx, user, team, post); err != nil {
		return collaboration.Round{}, err
	}
	p, err := scanPost(tx.QueryRow(ctx, postSelect+` WHERE p.tenant_id=$1 AND p.id=$2`, team, post))
	if err != nil {
		return collaboration.Round{}, err
	}
	p.Pieces, err = loadPieces(ctx, tx, team, post)
	if err != nil {
		return collaboration.Round{}, err
	}
	if len(p.Pieces) == 0 {
		return collaboration.Round{}, collaboration.ErrInvalid
	}
	rows, err := tx.Query(ctx, `SELECT u.id::text,u.name FROM tenant_members m JOIN users u ON u.id=m.user_id WHERE m.tenant_id=$1 ORDER BY u.id`, team)
	if err != nil {
		return collaboration.Round{}, err
	}
	names := map[string]string{}
	for rows.Next() {
		var id, name string
		if err = rows.Scan(&id, &name); err != nil {
			rows.Close()
			return collaboration.Round{}, err
		}
		names[id] = name
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return collaboration.Round{}, err
	}
	required := map[string]bool{}
	viewers := map[string]bool{}
	for _, id := range input.Approvers {
		if _, ok := names[id]; !ok {
			return collaboration.Round{}, collaboration.ErrInvalid
		}
		required[id] = true
	}
	if input.Policy == "all" {
		for id := range names {
			required[id] = true
		}
	}
	if len(required) == 0 {
		return collaboration.Round{}, collaboration.ErrInvalid
	}
	for _, id := range input.Viewers {
		if _, ok := names[id]; !ok {
			return collaboration.Round{}, collaboration.ErrInvalid
		}
		viewers[id] = true
	}
	for id := range required {
		viewers[id] = true
	}
	viewers[user] = true
	if input.Visibility == "team" {
		for id := range names {
			viewers[id] = true
		}
	}
	// Freeze content as well as the participant set. Later edits cannot rewrite a previous round.
	snapshot, err := json.Marshal(p)
	if err != nil {
		return collaboration.Round{}, err
	}
	if _, err = tx.Exec(ctx, `UPDATE review_rounds SET closed_at=COALESCE(closed_at,now()) WHERE tenant_id=$1 AND post_id=$2`, team, post); err != nil {
		return collaboration.Round{}, err
	}
	var round collaboration.Round
	err = tx.QueryRow(ctx, `INSERT INTO review_rounds(tenant_id,post_id,number,policy,visibility,snapshot,created_by) SELECT $1,$2,COALESCE(MAX(number),0)+1,$3,$4,$5,$6 FROM review_rounds WHERE tenant_id=$1 AND post_id=$2 RETURNING id::text,number,created_at`, team, post, input.Policy, input.Visibility, snapshot, user).Scan(&round.ID, &round.Number, &round.CreatedAt)
	if err != nil {
		return round, err
	}
	for id := range viewers {
		if _, err = tx.Exec(ctx, `INSERT INTO round_participants(round_id,user_id,name,required) VALUES($1,$2,$3,$4)`, round.ID, id, names[id], required[id]); err != nil {
			return round, err
		}
	}
	for _, piece := range p.Pieces {
		if _, err = tx.Exec(ctx, `INSERT INTO round_files(round_id,object_key) VALUES($1,$2) ON CONFLICT DO NOTHING`, round.ID, piece.ObjectKey); err != nil {
			return round, err
		}
	}
	if _, err = tx.Exec(ctx, `UPDATE posts SET review_cycle='sent',status='in_review',updated_at=now() WHERE tenant_id=$1 AND id=$2`, team, post); err != nil {
		return round, err
	}
	if err = tx.Commit(ctx); err != nil {
		return round, err
	}
	rounds, err := c.Rounds(ctx, user, team, post)
	if err != nil {
		return round, err
	}
	return rounds[0], nil
}
func (c *CollaborationRepository) Rounds(ctx context.Context, user, team, post string) ([]collaboration.Round, error) {
	if err := visible(ctx, c.pool, user, team, post); err != nil {
		return nil, err
	}
	rows, err := c.pool.Query(ctx, `SELECT rr.id::text,rr.number,rr.policy,rr.visibility,rr.snapshot,rr.created_at,rr.closed_at FROM review_rounds rr JOIN tenant_members m ON m.tenant_id=rr.tenant_id AND m.user_id=$3 WHERE rr.tenant_id=$1 AND rr.post_id=$2 AND(m.role='owner' OR rr.visibility='team' OR EXISTS(SELECT 1 FROM round_participants rp WHERE rp.round_id=rr.id AND rp.user_id=$3)) ORDER BY rr.number DESC`, team, post, user)
	if err != nil {
		return nil, err
	}
	out := []collaboration.Round{}
	for rows.Next() {
		var r collaboration.Round
		var snapshot []byte
		if err = rows.Scan(&r.ID, &r.Number, &r.Policy, &r.Visibility, &snapshot, &r.CreatedAt, &r.ClosedAt); err != nil {
			rows.Close()
			return nil, err
		}
		if err = json.Unmarshal(snapshot, &r.Snapshot); err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, r)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	for i := range out {
		r := &out[i]
		r.Participants = []collaboration.Participant{}
		r.Decisions = []collaboration.Decision{}
		r.Comments = []collaboration.Comment{}
		rows, err = c.pool.Query(ctx, `SELECT rp.user_id::text,rp.name,rp.required,EXISTS(SELECT 1 FROM tenant_members m WHERE m.user_id=rp.user_id AND m.tenant_id=$2) FROM round_participants rp WHERE rp.round_id=$1 ORDER BY rp.name,rp.user_id`, r.ID, team)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var p collaboration.Participant
			if err = rows.Scan(&p.ID, &p.Name, &p.Required, &p.Active); err != nil {
				rows.Close()
				return nil, err
			}
			r.Participants = append(r.Participants, p)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, err
		}
		rows, err = c.pool.Query(ctx, `SELECT sequence,user_id::text,author_name,decision,reason,created_at FROM review_decisions WHERE round_id=$1 ORDER BY sequence`, r.ID)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var d collaboration.Decision
			if err = rows.Scan(&d.Sequence, &d.UserID, &d.Author, &d.Decision, &d.Reason, &d.CreatedAt); err != nil {
				rows.Close()
				return nil, err
			}
			r.Decisions = append(r.Decisions, d)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, err
		}
		rows, err = c.pool.Query(ctx, `SELECT id::text,piece_id,author_name,content,created_at FROM round_comments WHERE round_id=$1 ORDER BY created_at,id`, r.ID)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var comment collaboration.Comment
			if err = rows.Scan(&comment.ID, &comment.PieceID, &comment.Author, &comment.Text, &comment.CreatedAt); err != nil {
				rows.Close()
				return nil, err
			}
			r.Comments = append(r.Comments, comment)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, err
		}
		r.Result = collaboration.Result(r.Participants, r.Decisions)
	}
	return out, nil
}
func (c *CollaborationRepository) Decide(ctx context.Context, user, team, round, decision, reason string) error {
	reason = strings.TrimSpace(reason)
	if (decision != "approved" && decision != "changes_requested") || len(reason) > 5000 {
		return collaboration.ErrInvalid
	}
	tx, err := c.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var post string
	if err = tx.QueryRow(ctx, `SELECT post_id::text FROM review_rounds WHERE id=$1 AND tenant_id=$2`, round, team).Scan(&post); err != nil {
		return collaboration.ErrNotFound
	}
	_, cycle, err := roundActive(ctx, tx, user, team, post)
	if err != nil {
		return err
	}
	if cycle != "sent" {
		return collaboration.ErrConflict
	}
	var author string
	err = tx.QueryRow(ctx, `SELECT u.name FROM review_rounds rr JOIN round_participants rp ON rp.round_id=rr.id JOIN users u ON u.id=rp.user_id WHERE rr.id=$1 AND rp.user_id=$2 AND rp.required AND rr.closed_at IS NULL FOR UPDATE OF rr`, round, user).Scan(&author)
	if errors.Is(err, pgx.ErrNoRows) {
		return collaboration.ErrForbidden
	}
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO review_decisions(round_id,user_id,author_name,decision,reason) VALUES($1,$2,$3,$4,$5)`, round, user, author, decision, reason)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}
func (c *CollaborationRepository) AddRoundComment(ctx context.Context, user, team, round, piece, text string) error {
	text = strings.TrimSpace(text)
	if len(text) < 2 || len(text) > 5000 {
		return collaboration.ErrInvalid
	}
	tx, err := c.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var post string
	var snapshot []byte
	err = tx.QueryRow(ctx, `SELECT post_id::text,snapshot FROM review_rounds WHERE id=$1 AND tenant_id=$2 AND closed_at IS NULL`, round, team).Scan(&post, &snapshot)
	if err != nil {
		return collaboration.ErrNotFound
	}
	_, cycle, err := roundActive(ctx, tx, user, team, post)
	if err != nil {
		return err
	}
	if cycle != "sent" {
		return collaboration.ErrConflict
	}
	if err = visible(ctx, tx, user, team, post); err != nil {
		return err
	}
	var valid bool
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM review_rounds rr, jsonb_array_elements(rr.snapshot->'pecas') p WHERE rr.id=$1 AND p->>'id'=$2 AND rr.closed_at IS NULL)`, round, piece).Scan(&valid)
	if err != nil {
		return err
	}
	if !valid {
		return collaboration.ErrNotFound
	}
	_, err = tx.Exec(ctx, `INSERT INTO round_comments(round_id,piece_id,user_id,author_name,content) SELECT $1,$2,id,name,$3 FROM users WHERE id=$4`, round, piece, text, user)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}
func (c *CollaborationRepository) SetCycle(ctx context.Context, user, team, post, cycle string) error {
	if cycle != "draft" && cycle != "closed" && cycle != "sent" {
		return collaboration.ErrInvalid
	}
	tx, err := c.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	role, current, err := roundActive(ctx, tx, user, team, post)
	if err != nil {
		return err
	}
	if role == "reviewer" {
		return collaboration.ErrForbidden
	}
	if err = visible(ctx, tx, user, team, post); err != nil {
		return err
	}
	if cycle == "sent" {
		if current != "closed" {
			return collaboration.ErrConflict
		}
		res, e := tx.Exec(ctx, `UPDATE review_rounds SET closed_at=NULL WHERE tenant_id=$1 AND post_id=$2 AND number=(SELECT max(number) FROM review_rounds WHERE tenant_id=$1 AND post_id=$2)`, team, post)
		if e != nil {
			return e
		}
		if res.RowsAffected() == 0 {
			return collaboration.ErrConflict
		}
	} else {
		if _, err = tx.Exec(ctx, `UPDATE review_rounds SET closed_at=COALESCE(closed_at,now()) WHERE tenant_id=$1 AND post_id=$2`, team, post); err != nil {
			return err
		}
	}
	if cycle == "closed" && current != "sent" {
		return collaboration.ErrConflict
	}
	status := "in_review"
	if cycle == "draft" {
		status = "draft"
	}
	_, err = tx.Exec(ctx, `UPDATE posts SET review_cycle=$3,status=$4,updated_at=now() WHERE tenant_id=$1 AND id=$2`, team, post, cycle, status)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}
func (c *CollaborationRepository) MediaAllowed(ctx context.Context, user, team, key, areaToken string) (bool, error) {
	var allowed bool
	// Legacy shared areas work only for deliveries that have not moved to authenticated rounds.
	err := c.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pieces pc JOIN revisions rv ON rv.id=pc.revision_id AND rv.tenant_id=pc.tenant_id JOIN posts p ON p.id=rv.post_id AND p.tenant_id=rv.tenant_id JOIN client_share_links l ON l.client_id=p.client_id AND l.tenant_id=p.tenant_id WHERE pc.object_key=$1 AND l.token=$4 AND l.revoked_at IS NULL AND p.status<>'draft' AND NOT EXISTS(SELECT 1 FROM review_rounds rr WHERE rr.post_id=p.id AND rr.tenant_id=p.tenant_id)) OR EXISTS(SELECT 1 FROM (`+strings.NewReplacer("$1", "$2", "$2", "$3").Replace(visiblePostSQL)+`) visible JOIN revisions rv ON rv.post_id=visible.id::uuid AND rv.tenant_id=$2 JOIN pieces pc ON pc.revision_id=rv.id AND pc.tenant_id=rv.tenant_id WHERE pc.object_key=$1) OR EXISTS(SELECT 1 FROM round_files f JOIN review_rounds rr ON rr.id=f.round_id JOIN tenant_members m ON m.tenant_id=rr.tenant_id AND m.user_id=$3 WHERE f.object_key=$1 AND rr.tenant_id=$2 AND(m.role='owner' OR rr.visibility='team' OR EXISTS(SELECT 1 FROM round_participants rp WHERE rp.round_id=rr.id AND rp.user_id=$3)))`, key, nullableString(team), nullableString(user), areaToken).Scan(&allowed)
	return allowed, err
}
