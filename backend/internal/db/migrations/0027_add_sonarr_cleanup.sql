-- +goose Up
-- +goose StatementBegin
-- Cleanup of topics whose series left Sonarr (artyomsv/marauder#297). Off:
-- nothing changes until an admin turns it on for an instance.
ALTER TABLE sonarr_instances
    ADD COLUMN cleanup_missing BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN cleanup_grace_days INTEGER NOT NULL DEFAULT 7
        CONSTRAINT sonarr_instances_cleanup_grace_days_range CHECK (cleanup_grace_days BETWEEN 1 AND 90),
    ADD COLUMN cleanup_action TEXT NOT NULL DEFAULT 'delete'
        CONSTRAINT sonarr_instances_cleanup_action_valid CHECK (cleanup_action IN ('delete', 'pause'));
-- missing_since is when a sweep first saw the series absent; NULL means present
-- or not watched. missing_handled_at is when the topic was paused for this
-- absence, so that happens only once.
ALTER TABLE topic_sonarr_links
    ADD COLUMN missing_since TIMESTAMPTZ,
    ADD COLUMN missing_handled_at TIMESTAMPTZ,
    ADD CONSTRAINT topic_sonarr_links_handled_is_missing
        CHECK (missing_handled_at IS NULL OR missing_since IS NOT NULL),
    ADD CONSTRAINT topic_sonarr_links_detached_not_missing
        CHECK (NOT detached OR missing_since IS NULL);
CREATE INDEX topic_sonarr_links_missing_idx
    ON topic_sonarr_links (instance_id, missing_since) WHERE missing_since IS NOT NULL;
-- A notifier that reports problems also reports these. They are sent only after
-- an admin turned the cleanup on.
UPDATE notifiers
SET events = events || ARRAY['series.missing', 'series.returned', 'topic.removed', 'topic.paused', 'cleanup.held']
WHERE 'check.failed' = ANY(events) AND NOT ('topic.removed' = ANY(events));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE notifiers
SET events = array_remove(array_remove(array_remove(array_remove(array_remove(events,
    'series.missing'), 'series.returned'), 'topic.removed'), 'topic.paused'), 'cleanup.held')
WHERE 'topic.removed' = ANY(events);
DROP INDEX topic_sonarr_links_missing_idx;
ALTER TABLE topic_sonarr_links
    DROP CONSTRAINT topic_sonarr_links_detached_not_missing,
    DROP CONSTRAINT topic_sonarr_links_handled_is_missing,
    DROP COLUMN missing_handled_at,
    DROP COLUMN missing_since;
ALTER TABLE sonarr_instances
    DROP COLUMN cleanup_action,
    DROP COLUMN cleanup_grace_days,
    DROP COLUMN cleanup_missing;
-- +goose StatementEnd
