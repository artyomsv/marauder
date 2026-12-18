package repo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/artyomsv/marauder/backend/internal/domain"
)

// Cleanup of topics whose series left Sonarr (artyomsv/marauder#297). A link
// carries the mark missing_since while its series is absent. Every change that
// makes the mark invalid (Assign, Detach, SonarrInstances.Update, a returned
// series) clears it, so the delete and the pause use it as a version token.

// MissingLink is a link whose series is or was absent, with what is needed to
// tell the topic's owner. MissingSince is nil once the mark is cleared.
type MissingLink struct {
	TopicID      uuid.UUID
	UserID       uuid.UUID
	NotifierID   *uuid.UUID
	DisplayName  string
	URL          string
	TopicStatus  domain.TopicStatus
	TVDBID       int
	SeriesTitle  string
	MissingSince *time.Time
}

const missingLinkCols = `t.id, t.user_id, t.notifier_id, t.display_name, t.url, t.status,
       l.tvdb_id, l.series_title, l.missing_since`

func scanMissingLink(row rowScanner) (MissingLink, error) {
	var m MissingLink
	err := row.Scan(&m.TopicID, &m.UserID, &m.NotifierID, &m.DisplayName, &m.URL, &m.TopicStatus,
		&m.TVDBID, &m.SeriesTitle, &m.MissingSince)
	return m, err
}

func (r *SonarrLinks) queryMissing(ctx context.Context, what, q string, args ...any) ([]MissingLink, error) {
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("sonarr_links: %s: %w", what, err)
	}
	defer rows.Close()
	var out []MissingLink
	for rows.Next() {
		m, serr := scanMissingLink(rows)
		if serr != nil {
			return nil, fmt.Errorf("sonarr_links: %s: scan: %w", what, serr)
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("sonarr_links: %s: rows: %w", what, err)
	}
	return out, nil
}

// LinkedSeries returns the distinct TVDB ids an instance's topics are linked
// to. A handled link is left out: its absence is settled and says nothing about
// the library the instance answers with now.
func (r *SonarrLinks) LinkedSeries(ctx context.Context, instanceID uuid.UUID) ([]int, error) {
	rows, err := r.pool.Query(ctx, `
SELECT DISTINCT tvdb_id FROM topic_sonarr_links
WHERE instance_id = $1 AND NOT detached AND missing_handled_at IS NULL`, instanceID)
	if err != nil {
		return nil, fmt.Errorf("sonarr_links: linked series: %w", err)
	}
	defer rows.Close()
	var out []int
	for rows.Next() {
		var id int
		if serr := rows.Scan(&id); serr != nil {
			return nil, fmt.Errorf("sonarr_links: linked series: scan: %w", serr)
		}
		out = append(out, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("sonarr_links: linked series: rows: %w", err)
	}
	return out, nil
}

// ClearReturned removes the mark of an instance's links whose series is
// present, and returns those that had one.
func (r *SonarrLinks) ClearReturned(ctx context.Context, instanceID uuid.UUID, present []int) ([]MissingLink, error) {
	return r.queryMissing(ctx, "clear returned", `
UPDATE topic_sonarr_links l
SET missing_since = NULL, missing_handled_at = NULL, updated_at = now()
FROM topics t
WHERE l.instance_id = $1 AND l.missing_since IS NOT NULL
  AND l.tvdb_id = ANY($2::int[]) AND t.id = l.topic_id
RETURNING `+missingLinkCols, instanceID, nonNilInts(present))
}

// MarkMissing marks an instance's links whose series is not among the present
// ones and returns the new marks. It writes nothing when the instance changed
// since the caller read the library from url. The instance row is locked against
// SonarrInstances.Update: without that, a mark could be written while the
// cleanup is switched off and keep an old date for the day it is on again.
func (r *SonarrLinks) MarkMissing(ctx context.Context, instanceID uuid.UUID, url string, present []int) ([]MissingLink, error) {
	return r.queryMissing(ctx, "mark missing", `
WITH inst AS (
    SELECT id FROM sonarr_instances
    WHERE id = $1 AND enabled AND cleanup_missing AND url = $2
    FOR SHARE
)
UPDATE topic_sonarr_links l SET missing_since = now(), updated_at = now()
FROM topics t, inst i
WHERE l.instance_id = i.id AND NOT l.detached AND l.missing_since IS NULL
  AND NOT (l.tvdb_id = ANY($3::int[]))
  AND t.id = l.topic_id
RETURNING `+missingLinkCols, instanceID, url, nonNilInts(present))
}

// nonNilInts keeps a nil slice from encoding as NULL: a comparison with
// ANY(NULL) is never true, also under NOT.
func nonNilInts(in []int) []int {
	if in == nil {
		return []int{}
	}
	return in
}

// ListDueForCleanup returns an instance's links whose series has been absent
// for the whole grace period and that were not handled yet, oldest first.
func (r *SonarrLinks) ListDueForCleanup(ctx context.Context, instanceID uuid.UUID, limit int) ([]MissingLink, error) {
	return r.queryMissing(ctx, "list due for cleanup", `
SELECT `+missingLinkCols+`
FROM topic_sonarr_links l
JOIN sonarr_instances i ON i.id = l.instance_id
JOIN topics t ON t.id = l.topic_id
WHERE l.instance_id = $1 AND NOT l.detached AND l.missing_handled_at IS NULL
  AND i.enabled AND i.cleanup_missing
  AND l.missing_since <= now() - make_interval(days => i.cleanup_grace_days)
ORDER BY l.missing_since
LIMIT $2`, instanceID, limit)
}

// cleanupGuard is the condition under which a topic may still be deleted or
// paused: the same link, the same mark, the same Sonarr, the grace period over
// and the action still the chosen one ($6).
const cleanupGuard = `l.topic_id = $1 AND NOT l.detached
      AND l.instance_id = $2 AND l.tvdb_id = $3
      AND l.missing_since = $4 AND l.missing_handled_at IS NULL
      AND i.id = l.instance_id AND i.enabled AND i.cleanup_missing AND i.url = $5
      AND i.cleanup_action = $6
      AND l.missing_since <= now() - make_interval(days => i.cleanup_grace_days)`

// RemoveMissingTopic deletes the topic of a due link. Nil means nothing was
// deleted, because something changed since the link was read. The link row is
// locked first: Postgres then checks the condition again on a row that a
// concurrent Assign, Detach or instance update just changed.
func (r *SonarrLinks) RemoveMissingTopic(ctx context.Context, instanceID uuid.UUID, url string, m MissingLink) (*MissingLink, error) {
	return r.cleanUp(ctx, "remove missing topic", `
WITH due AS (
    SELECT l.topic_id, l.tvdb_id, l.series_title, l.missing_since
    FROM topic_sonarr_links l, sonarr_instances i
    WHERE `+cleanupGuard+`
    FOR UPDATE OF l
)
DELETE FROM topics t USING due l WHERE t.id = l.topic_id
RETURNING `+missingLinkCols, instanceID, url, m, domain.SonarrCleanupDelete)
}

// PauseMissingTopic pauses the topic of a due link and marks the link as
// handled, so it happens once per absence. Nil means no topic was paused:
// something changed, or it was paused already. next_check_at moves the
// check-state token, or a check that is running now would write its own status
// over the pause (see RecordCheckResult).
func (r *SonarrLinks) PauseMissingTopic(ctx context.Context, instanceID uuid.UUID, url string, m MissingLink) (*MissingLink, error) {
	return r.cleanUp(ctx, "pause missing topic", `
WITH handled AS (
    UPDATE topic_sonarr_links l SET missing_handled_at = now(), updated_at = now()
    FROM sonarr_instances i
    WHERE `+cleanupGuard+`
    RETURNING l.topic_id, l.tvdb_id, l.series_title, l.missing_since
)
UPDATE topics t SET status = 'paused', next_check_at = now(), updated_at = now()
FROM handled l
WHERE t.id = l.topic_id AND t.status <> 'paused'
RETURNING `+missingLinkCols, instanceID, url, m, domain.SonarrCleanupPause)
}

func (r *SonarrLinks) cleanUp(ctx context.Context, what, q string, instanceID uuid.UUID, url string, m MissingLink, action string) (*MissingLink, error) {
	done, err := scanMissingLink(r.pool.QueryRow(ctx, q, m.TopicID, instanceID, m.TVDBID, m.MissingSince, url, action))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("sonarr_links: %s: %w", what, err)
	}
	return &done, nil
}
