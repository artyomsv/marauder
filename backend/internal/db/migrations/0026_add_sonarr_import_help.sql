-- +goose Up
-- +goose StatementBegin
-- Help for imports that Sonarr blocks (artyomsv/marauder#286). Off: nothing
-- changes until an admin turns it on for an instance.
ALTER TABLE sonarr_instances
    ADD COLUMN import_help BOOLEAN NOT NULL DEFAULT false;
-- import_since is when the user asked to look at an old download again; NULL
-- counts from the completion. The other two describe the help so far.
ALTER TABLE topic_deliveries
    ADD COLUMN import_since TIMESTAMPTZ,
    ADD COLUMN import_help_tries INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN import_help_note TEXT NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE topic_deliveries
    DROP COLUMN import_help_note,
    DROP COLUMN import_help_tries,
    DROP COLUMN import_since;
ALTER TABLE sonarr_instances DROP COLUMN import_help;
-- +goose StatementEnd
