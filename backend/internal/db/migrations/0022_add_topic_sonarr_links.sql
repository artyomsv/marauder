-- +goose Up
-- +goose StatementBegin
-- Which Sonarr series a topic belongs to (artyomsv/marauder#281, phase 1).
-- Sonarr's own grab history knows the first infohash only; every tracker
-- update brings a new one, so Marauder has to remember the series itself.
-- A table rather than keys in topics.extra: extra is rewritten whole by
-- several callers from values they read earlier, which would undo a link.
CREATE TABLE topic_sonarr_links (
    topic_id            UUID        PRIMARY KEY REFERENCES topics(id) ON DELETE CASCADE,
    instance_id         UUID        NOT NULL REFERENCES sonarr_instances(id) ON DELETE CASCADE,
    -- series_id is local to the instance and changes when the series is
    -- deleted and added again; tvdb_id is the identity that survives that.
    series_id           INTEGER     NOT NULL,
    tvdb_id             INTEGER     NOT NULL,
    series_title        TEXT        NOT NULL,
    series_year         INTEGER     NOT NULL DEFAULT 0,
    -- Sonarr's numbering mode: standard, daily or anime.
    series_type         TEXT        NOT NULL DEFAULT 'standard',
    grabbed_title       TEXT        NOT NULL DEFAULT '',
    grabbed_download_id TEXT        NOT NULL DEFAULT '',
    validated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX topic_sonarr_links_instance_idx ON topic_sonarr_links (instance_id, validated_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE topic_sonarr_links;
-- +goose StatementEnd
