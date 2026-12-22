-- +goose Up
-- +goose StatementBegin
-- The newest release each user has seen in the "What's new" dialog or on the
-- changelog page (artyomsv/marauder#300). NULL means none is recorded yet: such
-- a user is shown nothing and gets the newest release recorded at once, so
-- nobody is handed the whole history. A display marker only; it grants nothing.
-- The CHECK mirrors changelogVersion in handlers/changelog.go, and keeps the
-- integer comparison in Users.MarkChangelogSeen from failing on a stored value.
ALTER TABLE users
    ADD COLUMN changelog_seen_version TEXT
        CONSTRAINT users_changelog_seen_version_valid
        CHECK (changelog_seen_version ~ '^[0-9]{1,6}\.[0-9]{1,6}\.[0-9]{1,6}$');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE users DROP COLUMN changelog_seen_version;
-- +goose StatementEnd
