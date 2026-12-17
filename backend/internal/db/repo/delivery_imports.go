package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/artyomsv/marauder/backend/internal/domain"
)

// importLinked says whether there is an instance to ask about delivery d.
const importLinked = `EXISTS (
    SELECT 1 FROM topic_sonarr_links wl JOIN sonarr_instances wi ON wi.id = wl.instance_id AND wi.enabled
    WHERE wl.topic_id = d.topic_id AND NOT wl.detached)`

// importSince is when the watch of delivery d began.
const importSince = `COALESCE(d.import_since, d.completed_at)`

// importWatched says whether Sonarr is still asked about delivery d.
const importWatched = importSince + ` > now() - interval '7 days' AND ` + importLinked

// ListOpenImports returns the completed deliveries whose import result is due
// for a look, the longest unchecked first. In the first hour of its watch a
// delivery is due every minute, later every ten, and after seven days never
// again. Only topics with a link to an enabled instance are returned.
func (r *Deliveries) ListOpenImports(ctx context.Context, limit int) ([]*domain.OpenImport, error) {
	const q = `
SELECT d.id, d.topic_id, t.user_id, t.notifier_id, d.infohash, t.display_name, t.url,
       d.delivered_at, ` + importSince + `, d.import_state, d.import_detail, d.import_help_tries, d.import_help_note,
       l.instance_id, l.tvdb_id, l.series_title
FROM topic_deliveries d
JOIN topics t ON t.id = d.topic_id
JOIN topic_sonarr_links l ON l.topic_id = d.topic_id AND NOT l.detached
WHERE d.import_state IN ('pending', 'blocked')
  AND ` + importWatched + `
  AND (d.import_checked_at IS NULL OR d.import_checked_at < now() -
       CASE WHEN ` + importSince + ` > now() - interval '1 hour'
            THEN interval '50 seconds' ELSE interval '10 minutes' END)
ORDER BY d.import_checked_at NULLS FIRST
LIMIT $1`
	rows, err := r.pool.Query(ctx, q, limit)
	if err != nil {
		return nil, fmt.Errorf("deliveries: list open imports: %w", err)
	}
	defer rows.Close()
	var out []*domain.OpenImport
	for rows.Next() {
		var d domain.OpenImport
		if err := rows.Scan(&d.DeliveryID, &d.TopicID, &d.UserID, &d.NotifierID, &d.Infohash, &d.DisplayName, &d.URL,
			&d.DeliveredAt, &d.Since, &d.State, &d.Detail, &d.HelpTries, &d.HelpNote, &d.InstanceID, &d.SeriesTVDB, &d.SeriesTitle); err != nil {
			return nil, fmt.Errorf("deliveries: scan open import: %w", err)
		}
		out = append(out, &d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("deliveries: open import rows: %w", err)
	}
	return out, nil
}

// SetImportResult moves a delivery from one import state to another and
// reports whether this call did it: the caller that gets true is the only one
// that may announce the result.
func (r *Deliveries) SetImportResult(ctx context.Context, id uuid.UUID, from, to domain.ImportState, detail string) (bool, error) {
	ct, err := r.pool.Exec(ctx, `
UPDATE topic_deliveries SET import_state = $3, import_detail = $4, import_checked_at = now()
WHERE id = $1 AND import_state = $2`, id, string(from), string(to), detail)
	if err != nil {
		return false, fmt.Errorf("deliveries: set import result: %w", err)
	}
	return ct.RowsAffected() > 0, nil
}

// MarkImportChecked records a look that changed nothing.
func (r *Deliveries) MarkImportChecked(ctx context.Context, id uuid.UUID) error {
	if _, err := r.pool.Exec(ctx,
		`UPDATE topic_deliveries SET import_checked_at = now() WHERE id = $1`, id); err != nil {
		return fmt.Errorf("deliveries: mark import checked: %w", err)
	}
	return nil
}

// SetImportHelp records an attempt to help with a blocked import. since is the
// start of the watch the attempt belongs to. It reports false when the user
// began a new watch in the meantime; that one keeps its own attempts.
func (r *Deliveries) SetImportHelp(ctx context.Context, id uuid.UUID, since time.Time, tries int, note string) (bool, error) {
	ct, err := r.pool.Exec(ctx, `
UPDATE topic_deliveries d SET import_help_tries = $3, import_help_note = $4
WHERE d.id = $1 AND `+importSince+` = $2`, id, since, tries, note)
	if err != nil {
		return false, fmt.Errorf("deliveries: set import help: %w", err)
	}
	return ct.RowsAffected() == 1, nil
}

// ReopenImport starts a new watch of the topic's newest finished download, so
// that also a download from before the watch existed gets a result. ErrNotFound
// means the user has no such topic, or it has no finished download to ask
// about: nothing finished, already imported, or no link to an enabled instance.
func (r *Deliveries) ReopenImport(ctx context.Context, topicID, userID uuid.UUID) error {
	ct, err := r.pool.Exec(ctx, `
UPDATE topic_deliveries d
SET import_state = 'pending', import_detail = '', import_checked_at = NULL, import_since = now(),
    import_help_tries = 0, import_help_note = ''
WHERE d.id = (
    SELECT n.id FROM topic_deliveries n JOIN topics t ON t.id = n.topic_id
    WHERE n.topic_id = $1 AND t.user_id = $2 AND n.completed_at IS NOT NULL
    ORDER BY n.delivered_at DESC LIMIT 1)
  AND d.import_state <> 'imported' AND `+importLinked, topicID, userID)
	if err != nil {
		return fmt.Errorf("deliveries: reopen import: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
