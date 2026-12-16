-- +goose Up
-- +goose StatementBegin
-- A link the user removed (artyomsv/marauder#284). The row stays as a marker:
-- without it the next grab or the backfill would link the topic again.
-- Existing links stay in use.
ALTER TABLE topic_sonarr_links
    ADD COLUMN detached BOOLEAN NOT NULL DEFAULT false;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Without the marker a removed link would come back to life.
DELETE FROM topic_sonarr_links WHERE detached;
ALTER TABLE topic_sonarr_links DROP COLUMN detached;
-- +goose StatementEnd
