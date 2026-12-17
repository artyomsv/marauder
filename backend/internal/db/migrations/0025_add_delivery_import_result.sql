-- +goose Up
-- +goose StatementBegin
-- What Sonarr did with a delivery (artyomsv/marauder#285): '' means nobody
-- asks, 'pending' is set when the download of a linked topic completes. Every
-- existing row stays '', so no old download is reported.
ALTER TABLE topic_deliveries
    ADD COLUMN import_state TEXT NOT NULL DEFAULT ''
        CONSTRAINT topic_deliveries_import_state_known
        CHECK (import_state IN ('', 'pending', 'imported', 'blocked')),
    ADD COLUMN import_detail TEXT NOT NULL DEFAULT '',
    ADD COLUMN import_checked_at TIMESTAMPTZ;
CREATE INDEX idx_topic_deliveries_import_open ON topic_deliveries (completed_at)
    WHERE import_state IN ('pending', 'blocked');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX idx_topic_deliveries_import_open;
ALTER TABLE topic_deliveries
    DROP COLUMN import_checked_at,
    DROP COLUMN import_detail,
    DROP COLUMN import_state;
-- +goose StatementEnd
