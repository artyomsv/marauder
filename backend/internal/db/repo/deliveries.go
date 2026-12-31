package repo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/artyomsv/marauder/backend/internal/domain"
)

// deliveriesPool is the minimal subset of *pgxpool.Pool used by
// Deliveries, defined as an interface so tests can substitute a mock.
type deliveriesPool interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Deliveries is the repository for topic_deliveries — the record of every
// torrent Marauder has pushed to a client for a topic.
type Deliveries struct {
	pool deliveriesPool
}

// NewDeliveries constructs the repository.
func NewDeliveries(pool *pgxpool.Pool) *Deliveries {
	return &Deliveries{pool: pool}
}

// Record inserts a delivery, idempotently: re-detecting the same release
// (same topic + infohash) is a no-op rather than a duplicate row. Returns
// true when a new row was inserted, false when the delivery already
// existed. The label and file list are only set on first insert — an
// infohash's file list cannot change, so there is nothing to update.
func (r *Deliveries) Record(ctx context.Context, d *domain.TopicDelivery) (bool, error) {
	const q = `
INSERT INTO topic_deliveries (topic_id, infohash, label, client_id, files)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (topic_id, infohash) DO NOTHING`
	files, err := encodeFiles(d.Files)
	if err != nil {
		return false, err
	}
	ct, err := r.pool.Exec(ctx, q, d.TopicID, d.Infohash, d.Label, d.ClientID, files)
	if err != nil {
		return false, fmt.Errorf("deliveries: record: %w", err)
	}
	return ct.RowsAffected() > 0, nil
}

// LatestFiles returns the baseline the download-only-new-files policy (issue
// #205) compares an update with: the file list of the topic's newest delivery
// whose infohash is not excludeInfohash (the update being delivered).
//
// The exclusion matters on a retry: when a tick delivers a release but its
// check result is discarded (a shutdown mid-selection, a stale check-state
// token), last_hash stays on the old release and the next tick delivers the
// same one again — with its own row already recorded. Comparing the update
// with itself would skip every file.
//
// (nil, nil) means no baseline: no other delivery, or the newest one has no
// known list (a magnet, a pre-0017 row, an unreadable torrent). Such a row is
// NOT skipped in favour of an older list: the user may have picked that
// version's files by hand, and comparing with an older version would download
// them again. No baseline adds the update paused.
func (r *Deliveries) LatestFiles(ctx context.Context, topicID uuid.UUID, excludeInfohash string) ([]domain.TorrentFile, error) {
	const q = `
SELECT files FROM topic_deliveries
WHERE topic_id = $1 AND infohash <> $2
ORDER BY delivered_at DESC
LIMIT 1`
	var raw []byte
	err := r.pool.QueryRow(ctx, q, topicID, excludeInfohash).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("deliveries: latest files: %w", err)
	}
	if raw == nil {
		return nil, nil
	}
	var files []domain.TorrentFile
	if err := json.Unmarshal(raw, &files); err != nil {
		return nil, fmt.Errorf("deliveries: decode files: %w", err)
	}
	if files == nil {
		files = []domain.TorrentFile{}
	}
	return files, nil
}

// LatestOther returns the topic's newest delivery whose infohash is not
// excludeInfohash, or (nil, nil) when there is none. Keep mode (issue #225)
// reads the previous version's folder name from it, and its file list (nil
// when unknown) confirms that folder; the exclusion passes over a retried
// delivery's own row, as LatestFiles does.
func (r *Deliveries) LatestOther(ctx context.Context, topicID uuid.UUID, excludeInfohash string) (*domain.TopicDelivery, error) {
	const q = `
SELECT id, topic_id, infohash, label, client_id, delivered_at, files
FROM topic_deliveries
WHERE topic_id = $1 AND infohash <> $2
ORDER BY delivered_at DESC
LIMIT 1`
	var d domain.TopicDelivery
	var raw []byte
	err := r.pool.QueryRow(ctx, q, topicID, excludeInfohash).
		Scan(&d.ID, &d.TopicID, &d.Infohash, &d.Label, &d.ClientID, &d.DeliveredAt, &raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("deliveries: latest other: %w", err)
	}
	if raw != nil {
		if err := json.Unmarshal(raw, &d.Files); err != nil {
			return nil, fmt.Errorf("deliveries: decode files: %w", err)
		}
	}
	return &d, nil
}

// SetFiles stores the file list of one delivery (issue #205). A delivery's
// files mean "the version Marauder offered the user". A delivery that runs an
// only-new-files selection has offered nothing definite until the selection
// finishes, so its row is recorded with NULL before the selection starts and filled in
// here once it succeeds. A failed selection, or a stop between the two,
// leaves NULL: the next update has no baseline and arrives paused, once.
func (r *Deliveries) SetFiles(ctx context.Context, topicID uuid.UUID, infohash string, files []domain.TorrentFile) error {
	const q = `UPDATE topic_deliveries SET files = $3 WHERE topic_id = $1 AND infohash = $2`
	raw, err := encodeFiles(files)
	if err != nil {
		return err
	}
	if _, err := r.pool.Exec(ctx, q, topicID, infohash, raw); err != nil {
		return fmt.Errorf("deliveries: set files: %w", err)
	}
	return nil
}

// encodeFiles turns a file list into the files column's value. A nil list is
// NULL ("unknown": no baseline for LatestFiles); an empty list is a known
// torrent with no content files and is stored as [].
func encodeFiles(files []domain.TorrentFile) (any, error) {
	if files == nil {
		return nil, nil
	}
	raw, err := json.Marshal(files)
	if err != nil {
		return nil, fmt.Errorf("deliveries: marshal files: %w", err)
	}
	return raw, nil
}

// ListForTopic returns a topic's deliveries, newest first. Files is read only
// for a delivery labelled as an episode (s01e01), where it tells a season pack
// from one episode; elsewhere it stays nil, because a list can hold thousands
// of files and the status endpoint polls this query.
func (r *Deliveries) ListForTopic(ctx context.Context, topicID uuid.UUID) ([]*domain.TopicDelivery, error) {
	// A pending import that nobody asks about any more would be a promise
	// without an answer, so it reads as not watched.
	const q = `
SELECT id, topic_id, infohash, label, client_id, delivered_at,
       CASE WHEN d.import_state = 'pending' AND NOT (` + importWatched + `) THEN '' ELSE d.import_state END,
       import_detail,
       CASE WHEN d.label ~* '^s[0-9]+e[0-9]+$' THEN d.files END,
       d.completed_at IS NOT NULL
FROM topic_deliveries d
WHERE topic_id = $1
ORDER BY delivered_at DESC`
	rows, err := r.pool.Query(ctx, q, topicID)
	if err != nil {
		return nil, fmt.Errorf("deliveries: list: %w", err)
	}
	defer rows.Close()
	var out []*domain.TopicDelivery
	for rows.Next() {
		var d domain.TopicDelivery
		var clientID *uuid.UUID
		var deliveredAt time.Time
		var files []byte
		if err := rows.Scan(&d.ID, &d.TopicID, &d.Infohash, &d.Label, &clientID, &deliveredAt, &d.ImportState, &d.ImportDetail, &files, &d.Completed); err != nil {
			return nil, fmt.Errorf("deliveries: scan: %w", err)
		}
		if files != nil {
			if err := json.Unmarshal(files, &d.Files); err != nil {
				return nil, fmt.Errorf("deliveries: decode files: %w", err)
			}
		}
		d.ClientID = clientID
		d.DeliveredAt = deliveredAt
		out = append(out, &d)
	}
	return out, rows.Err()
}

// MarkCompleted atomically stamps completed_at for a delivery, but only if it
// was still NULL. Returns true when this call won the NULL→now() transition —
// the caller that gets true is the one (and only one) that should fire the
// download.completed event. Survives restarts: a completed row never fires again.
// The same statement opens the import watch when the topic is linked to a
// Sonarr series, so no restart can fall between the two.
func (r *Deliveries) MarkCompleted(ctx context.Context, deliveryID uuid.UUID) (bool, error) {
	const q = `
UPDATE topic_deliveries d
SET completed_at = now(),
    import_state = CASE WHEN EXISTS (
        SELECT 1 FROM topic_sonarr_links l WHERE l.topic_id = d.topic_id AND NOT l.detached
    ) THEN 'pending' ELSE d.import_state END
WHERE d.id = $1 AND d.completed_at IS NULL`
	ct, err := r.pool.Exec(ctx, q, deliveryID)
	if err != nil {
		return false, fmt.Errorf("deliveries: mark completed: %w", err)
	}
	return ct.RowsAffected() > 0, nil
}

// DeleteByInfohashes removes a topic's delivery rows whose infohash is in the
// supplied set. The scheduler's "replace previous version" policy (issue #101)
// calls this after the old torrents have been removed from the client, so the
// status view and progress watcher stop tracking torrents that no longer exist.
// A no-op for an empty set. Returns the number of rows removed.
func (r *Deliveries) DeleteByInfohashes(ctx context.Context, topicID uuid.UUID, hashes []string) (int64, error) {
	if len(hashes) == 0 {
		return 0, nil
	}
	const q = `DELETE FROM topic_deliveries WHERE topic_id = $1 AND infohash = ANY($2)`
	ct, err := r.pool.Exec(ctx, q, topicID, hashes)
	if err != nil {
		return 0, fmt.Errorf("deliveries: delete by infohashes: %w", err)
	}
	return ct.RowsAffected(), nil
}

// DeleteForTopic removes every delivery row for a topic. Used by the topic
// reset endpoint: the (topic_id, infohash) unique index plus Record's
// ON CONFLICT DO NOTHING means a surviving row would make the post-reset
// re-delivery record a silent no-op, leaving the status view permanently
// empty for that torrent. Returns the number of rows removed.
//
// The DELETE joins topics and keys on the owner, so ownership is enforced here
// rather than resting on caller discipline: passing a topic id belonging to
// another user deletes nothing. Callers still check ownership up front (the
// reset handler does, via a user-scoped Topics.GetByID) so they can return 404
// instead of a silent no-op — this is the second line of defence, not the first.
func (r *Deliveries) DeleteForTopic(ctx context.Context, topicID, userID uuid.UUID) (int64, error) {
	const q = `
DELETE FROM topic_deliveries d
USING topics t
WHERE d.topic_id = t.id AND t.id = $1 AND t.user_id = $2`
	ct, err := r.pool.Exec(ctx, q, topicID, userID)
	if err != nil {
		return 0, fmt.Errorf("deliveries: delete for topic: %w", err)
	}
	return ct.RowsAffected(), nil
}

// ListInFlight returns deliveries not yet marked complete, joined with their
// topic's owner, notifier override, display name and tracker URL. Bounded to
// the last 30 days and to deliveries with a known client, so rows that can
// never complete (client without WithStatus, removed torrents) age out of the
// working set instead of being polled forever.
func (r *Deliveries) ListInFlight(ctx context.Context) ([]*domain.InFlightDelivery, error) {
	const q = `
SELECT d.id, d.topic_id, t.user_id, t.notifier_id, d.client_id, d.infohash, d.label, t.display_name, t.url
FROM topic_deliveries d
JOIN topics t ON t.id = d.topic_id
WHERE d.completed_at IS NULL
  AND d.client_id IS NOT NULL
  AND d.delivered_at > now() - interval '30 days'`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("deliveries: list in-flight: %w", err)
	}
	defer rows.Close()
	var out []*domain.InFlightDelivery
	for rows.Next() {
		var d domain.InFlightDelivery
		if err := rows.Scan(&d.DeliveryID, &d.TopicID, &d.UserID, &d.NotifierID, &d.ClientID, &d.Infohash, &d.Label, &d.DisplayName, &d.URL); err != nil {
			return nil, fmt.Errorf("deliveries: scan in-flight: %w", err)
		}
		out = append(out, &d)
	}
	return out, rows.Err()
}
