-- +goose Up
-- +goose StatementBegin
-- Give delivered torrents a name Sonarr can match to the linked series
-- (artyomsv/marauder#283). The instance column is the default for topics this
-- instance creates from now on; it is copied onto the link at create time, so
-- changing it never touches an existing topic.
ALTER TABLE sonarr_instances
    ADD COLUMN default_normalize_title BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE topic_sonarr_links
    ADD COLUMN normalize_title BOOLEAN NOT NULL DEFAULT false;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE topic_sonarr_links DROP COLUMN normalize_title;
ALTER TABLE sonarr_instances DROP COLUMN default_normalize_title;
-- +goose StatementEnd
