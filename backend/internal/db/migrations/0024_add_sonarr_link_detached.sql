-- +goose Up
-- +goose StatementBegin
-- A link the user removed (artyomsv/marauder#284). The row stays as a marker:
-- without it the next grab or the backfill would link the topic again. It
-- names no instance, or deleting that instance would delete the marker too.
-- Existing links stay in use.
ALTER TABLE topic_sonarr_links
    ADD COLUMN detached BOOLEAN NOT NULL DEFAULT false,
    ALTER COLUMN instance_id DROP NOT NULL,
    ADD CONSTRAINT topic_sonarr_links_detached_has_no_instance
        CHECK (detached = (instance_id IS NULL));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Without the marker a removed link would come back to life.
DELETE FROM topic_sonarr_links WHERE detached;
ALTER TABLE topic_sonarr_links
    DROP CONSTRAINT topic_sonarr_links_detached_has_no_instance,
    ALTER COLUMN instance_id SET NOT NULL,
    DROP COLUMN detached;
-- +goose StatementEnd
