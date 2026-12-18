package repo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/artyomsv/marauder/backend/internal/domain"
)

// SonarrLinks is the repository for topic_sonarr_links: which Sonarr series a
// topic belongs to, at most one per topic. A detached row is a link the user
// removed: every read passes over it, and because it keeps the topic's place
// no grab or backfill links the topic again. It names no instance, so it also
// survives the deletion of that instance.
type SonarrLinks struct {
	pool sonarrInstancesPool
}

// NewSonarrLinks constructs the repository.
func NewSonarrLinks(pool *pgxpool.Pool) *SonarrLinks {
	return &SonarrLinks{pool: pool}
}

const sonarrLinkCols = `l.topic_id, l.instance_id, l.series_id, l.tvdb_id, l.series_title,
       l.series_year, l.series_type, l.grabbed_title, l.grabbed_download_id,
       l.normalize_title, l.validated_at, l.missing_handled_at,
       (SELECT l.missing_since + make_interval(days => i.cleanup_grace_days) ` + cleanupPending + `),
       COALESCE((SELECT i.cleanup_action ` + cleanupPending + `), '')`

// cleanupPending selects the instance of a link whose topic the cleanup is
// going to act on, and nothing for any other link.
const cleanupPending = `FROM sonarr_instances i
        WHERE i.id = l.instance_id AND i.enabled AND i.cleanup_missing
          AND l.missing_since IS NOT NULL AND l.missing_handled_at IS NULL`

func scanSonarrLink(row rowScanner) (*domain.SonarrLink, error) {
	var l domain.SonarrLink
	if err := row.Scan(&l.TopicID, &l.InstanceID, &l.Series.ID, &l.Series.TVDBID, &l.Series.Title,
		&l.Series.Year, &l.Series.Type, &l.GrabbedTitle, &l.GrabbedDownloadID,
		&l.NormalizeTitle, &l.ValidatedAt, &l.MissingHandledAt, &l.CleanupAfter, &l.CleanupAction); err != nil {
		return nil, err
	}
	return &l, nil
}

// Create links a topic to a series without being asked by the user. An
// existing link, also a detached one, is never replaced: it returns false and
// changes nothing, so a later grab cannot move a topic to another series.
func (r *SonarrLinks) Create(ctx context.Context, l *domain.SonarrLink) (bool, error) {
	ct, err := r.pool.Exec(ctx, `
INSERT INTO topic_sonarr_links
    (topic_id, instance_id, series_id, tvdb_id, series_title, series_year, series_type,
     grabbed_title, grabbed_download_id, normalize_title)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
ON CONFLICT (topic_id) DO NOTHING`,
		l.TopicID, l.InstanceID, l.Series.ID, l.Series.TVDBID, l.Series.Title, l.Series.Year,
		l.Series.Type, l.GrabbedTitle, l.GrabbedDownloadID, l.NormalizeTitle)
	if err != nil {
		return false, fmt.Errorf("sonarr_links: create: %w", err)
	}
	return ct.RowsAffected() > 0, nil
}

// Assign links a topic to the series its owner chose and replaces any link it
// had. The grab fields are cleared, because this link does not come from one.
// ErrNotFound means the user has no such topic.
func (r *SonarrLinks) Assign(ctx context.Context, userID uuid.UUID, l *domain.SonarrLink) error {
	ct, err := r.pool.Exec(ctx, `
INSERT INTO topic_sonarr_links
    (topic_id, instance_id, series_id, tvdb_id, series_title, series_year, series_type, normalize_title)
SELECT t.id, $3::uuid, $4::int, $5::int, $6::text, $7::int, $8::text, $9::boolean
FROM topics t
WHERE t.id = $1 AND t.user_id = $2
ON CONFLICT (topic_id) DO UPDATE
SET instance_id = EXCLUDED.instance_id, series_id = EXCLUDED.series_id, tvdb_id = EXCLUDED.tvdb_id,
    series_title = EXCLUDED.series_title, series_year = EXCLUDED.series_year, series_type = EXCLUDED.series_type,
    normalize_title = EXCLUDED.normalize_title, grabbed_title = '', grabbed_download_id = '',
    detached = false, missing_since = NULL, missing_handled_at = NULL,
    validated_at = now(), updated_at = now()`,
		l.TopicID, userID, l.InstanceID, l.Series.ID, l.Series.TVDBID, l.Series.Title, l.Series.Year,
		l.Series.Type, l.NormalizeTitle)
	if err != nil {
		return fmt.Errorf("sonarr_links: assign: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// Detach removes a topic's link for good (see SonarrLinks). ErrNotFound means
// the user has no such topic or the topic has no link.
func (r *SonarrLinks) Detach(ctx context.Context, topicID, userID uuid.UUID) error {
	ct, err := r.pool.Exec(ctx, `
UPDATE topic_sonarr_links l SET detached = true, instance_id = NULL,
    missing_since = NULL, missing_handled_at = NULL, updated_at = now()
FROM topics t
WHERE l.topic_id = $1 AND NOT l.detached AND t.id = l.topic_id AND t.user_id = $2`, topicID, userID)
	if err != nil {
		return fmt.Errorf("sonarr_links: detach: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// Get reads a topic's link, ErrNotFound when it has none. Callers check that
// the topic belongs to the user.
func (r *SonarrLinks) Get(ctx context.Context, topicID uuid.UUID) (*domain.SonarrLink, error) {
	l, err := scanSonarrLink(r.pool.QueryRow(ctx,
		`SELECT `+sonarrLinkCols+` FROM topic_sonarr_links l WHERE l.topic_id = $1 AND NOT l.detached`, topicID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("sonarr_links: get: %w", err)
	}
	return l, nil
}

// ListForUser returns the links of all the user's topics, by topic id.
func (r *SonarrLinks) ListForUser(ctx context.Context, userID uuid.UUID) (map[uuid.UUID]*domain.SonarrLink, error) {
	links, err := r.list(ctx, `SELECT `+sonarrLinkCols+`
FROM topic_sonarr_links l JOIN topics t ON t.id = l.topic_id
WHERE t.user_id = $1 AND NOT l.detached`, userID)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]*domain.SonarrLink, len(links))
	for _, l := range links {
		out[l.TopicID] = l
	}
	return out, nil
}

// ListStale returns an instance's links last validated before the given time,
// oldest first.
func (r *SonarrLinks) ListStale(ctx context.Context, instanceID uuid.UUID, before time.Time, limit int) ([]*domain.SonarrLink, error) {
	return r.list(ctx, `SELECT `+sonarrLinkCols+`
FROM topic_sonarr_links l
WHERE l.instance_id = $1 AND l.validated_at < $2 AND NOT l.detached
ORDER BY l.validated_at
LIMIT $3`, instanceID, before, limit)
}

func (r *SonarrLinks) list(ctx context.Context, q string, args ...any) ([]*domain.SonarrLink, error) {
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("sonarr_links: list: %w", err)
	}
	defer rows.Close()
	var out []*domain.SonarrLink
	for rows.Next() {
		l, serr := scanSonarrLink(rows)
		if serr != nil {
			return nil, fmt.Errorf("sonarr_links: scan: %w", serr)
		}
		out = append(out, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("sonarr_links: rows: %w", err)
	}
	return out, nil
}

// RefreshSeries stores what Sonarr now says about the linked series. The TVDB
// id and the instance are part of the condition, so this can update a local
// series id or a title but can never point the topic at another series.
func (r *SonarrLinks) RefreshSeries(ctx context.Context, topicID, instanceID uuid.UUID, s domain.SonarrSeries) error {
	if _, err := r.pool.Exec(ctx, `
UPDATE topic_sonarr_links
SET series_id = $4, series_title = $5, series_year = $6, series_type = $7,
    validated_at = now(), updated_at = now()
WHERE topic_id = $1 AND instance_id = $2 AND tvdb_id = $3`,
		topicID, instanceID, s.TVDBID, s.ID, s.Title, s.Year, s.Type); err != nil {
		return fmt.Errorf("sonarr_links: refresh series: %w", err)
	}
	return nil
}

// SetNormalizeTitle stores whether the topic's torrents get a name Sonarr can
// match. The owner is part of the statement; ErrNotFound means
// the user has no such topic or the topic has no link.
func (r *SonarrLinks) SetNormalizeTitle(ctx context.Context, topicID, userID uuid.UUID, on bool) error {
	ct, err := r.pool.Exec(ctx, `
UPDATE topic_sonarr_links l SET normalize_title = $3, updated_at = now()
FROM topics t
WHERE l.topic_id = $1 AND NOT l.detached AND t.id = l.topic_id AND t.user_id = $2`, topicID, userID, on)
	if err != nil {
		return fmt.Errorf("sonarr_links: set normalize title: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// MarkValidated records that a link was looked at without changing it.
func (r *SonarrLinks) MarkValidated(ctx context.Context, topicID uuid.UUID) error {
	if _, err := r.pool.Exec(ctx,
		`UPDATE topic_sonarr_links SET validated_at = now() WHERE topic_id = $1`, topicID); err != nil {
		return fmt.Errorf("sonarr_links: mark validated: %w", err)
	}
	return nil
}

// UnlinkedSonarrTopic is a Sonarr-created topic without a link, with the grab
// its extra blob remembers.
type UnlinkedSonarrTopic struct {
	TopicID      uuid.UUID
	UserID       uuid.UUID
	Infohash     string
	GrabbedTitle string
	// NormalizeTitle is the title choice the topic was created with.
	NormalizeTitle bool
}

// ListUnlinked returns Sonarr-created topics that have no link but remember a
// grabbed infohash, oldest first, passing over the excluded ids, topics whose
// link the user removed, and topics that Sonarr grabbed for more than one
// series.
func (r *SonarrLinks) ListUnlinked(ctx context.Context, exclude []uuid.UUID, limit int) ([]UnlinkedSonarrTopic, error) {
	if exclude == nil {
		// A nil slice encodes as NULL and `id = ANY(NULL)` filters every row.
		exclude = []uuid.UUID{}
	}
	rows, err := r.pool.Query(ctx, `
SELECT t.id, t.user_id, t.extra->>'`+domain.TopicExtraSonarrInfoHash+`',
       COALESCE(t.extra->>'`+domain.TopicExtraSonarrSourceTitle+`', ''),
       COALESCE(t.extra->>'`+domain.TopicExtraSonarrNormalizeTitle+`', '') = 'true'
FROM topics t
WHERE t.extra->>'source' = 'sonarr'
  AND COALESCE(t.extra->>'`+domain.TopicExtraSonarrInfoHash+`', '') <> ''
  AND t.extra->>'`+domain.TopicExtraSonarrAmbiguous+`' IS NULL
  AND NOT EXISTS (SELECT 1 FROM topic_sonarr_links l WHERE l.topic_id = t.id)
  AND NOT (t.id = ANY($1::uuid[]))
ORDER BY t.created_at
LIMIT $2`, exclude, limit)
	if err != nil {
		return nil, fmt.Errorf("sonarr_links: list unlinked: %w", err)
	}
	defer rows.Close()
	var out []UnlinkedSonarrTopic
	for rows.Next() {
		var t UnlinkedSonarrTopic
		if serr := rows.Scan(&t.TopicID, &t.UserID, &t.Infohash, &t.GrabbedTitle, &t.NormalizeTitle); serr != nil {
			return nil, fmt.Errorf("sonarr_links: scan unlinked: %w", serr)
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("sonarr_links: unlinked rows: %w", err)
	}
	return out, nil
}
