package repo

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/artyomsv/marauder/backend/internal/domain"
)

// importWatched says whether Sonarr is still asked about delivery d: the topic
// has a link to an enabled instance and the download is not too old.
const importWatched = `d.completed_at > now() - interval '7 days' AND EXISTS (
    SELECT 1 FROM topic_sonarr_links wl JOIN sonarr_instances wi ON wi.id = wl.instance_id AND wi.enabled
    WHERE wl.topic_id = d.topic_id AND NOT wl.detached)`

// ListOpenImports returns the completed deliveries whose import result is due
// for a look, the longest unchecked first. In the first hour after completion
// a delivery is due every minute, later every ten, and after seven days never
// again. Only topics with a link to an enabled instance are returned.
func (r *Deliveries) ListOpenImports(ctx context.Context, limit int) ([]*domain.OpenImport, error) {
	const q = `
SELECT d.id, d.topic_id, t.user_id, t.notifier_id, d.infohash, t.display_name, t.url,
       d.delivered_at, d.completed_at, d.import_state, d.import_detail, l.instance_id, l.tvdb_id, l.series_title
FROM topic_deliveries d
JOIN topics t ON t.id = d.topic_id
JOIN topic_sonarr_links l ON l.topic_id = d.topic_id AND NOT l.detached
WHERE d.import_state IN ('pending', 'blocked')
  AND ` + importWatched + `
  AND (d.import_checked_at IS NULL OR d.import_checked_at < now() -
       CASE WHEN d.completed_at > now() - interval '1 hour'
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
			&d.DeliveredAt, &d.CompletedAt, &d.State, &d.Detail, &d.InstanceID, &d.SeriesTVDB, &d.SeriesTitle); err != nil {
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
