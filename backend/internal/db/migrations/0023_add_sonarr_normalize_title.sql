-- +goose Up
-- +goose StatementBegin
-- Give delivered torrents a name Sonarr can match to the linked series
-- (artyomsv/marauder#283). Off by default, so existing topics do not change.
ALTER TABLE sonarr_instances
    ADD COLUMN default_normalize_title BOOLEAN NOT NULL DEFAULT false;
-- Per-topic override; NULL follows the instance.
ALTER TABLE topic_sonarr_links
    ADD COLUMN normalize_title BOOLEAN NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE topic_sonarr_links DROP COLUMN normalize_title;
ALTER TABLE sonarr_instances DROP COLUMN default_normalize_title;
-- +goose StatementEnd
