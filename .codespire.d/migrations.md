---
paths: ["backend/internal/db/migrations/**", "backend/internal/db/repo/**", "backend/internal/db/db.go"]
blocking: true
---
# Database migrations and repository SQL

Migrations are goose files embedded into the binary (`//go:embed migrations/*.sql`) and applied on every boot.

## Migration files
- Name: `NNNN_snake_case.sql`, the next unused four-digit number. No gaps, no reuse.
- A migration that is on master is never edited, renamed or renumbered. A fix is a new migration.
- Each file has `-- +goose Up` and `-- +goose Down`, every statement inside a `-- +goose StatementBegin` / `-- +goose StatementEnd` pair. `Down` reverses `Up` exactly (drop what was added, in reverse order).
- A column added to an existing table is `NOT NULL DEFAULT <value>` or nullable with a documented meaning for NULL. The default must make every existing row behave exactly as before the migration (for example `follow_tracker_title DEFAULT false`, `replace_on_update DEFAULT false`).
- A change that would make the running system act on old rows (notify, re-download, re-import) backfills those rows first, as `0011` marks existing deliveries complete and `0013` carries the Sonarr singleton and its cursor forward.
- A new column whose range Go enforces gets a named `CHECK` with the same bounds, as `settings_check_interval_sec_default_range` (0021) mirrors `topics.MinCheckIntervalSec`..`MaxCheckIntervalSec`. Changing one side changes the other.
- Secrets are stored only as `<name>_enc BYTEA` plus `<name>_nonce BYTEA` (AES-256-GCM via `internal/crypto`). No plaintext password, API key, token or cookie column.
- A table owned directly by a user has `user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE`; a child of a user-owned row references its parent `ON DELETE CASCADE` (`topic_deliveries.topic_id`). An optional reference to another user-owned row (`client_id`, `notifier_id`, `default_client_id`) is `ON DELETE SET NULL`.
- An instance-wide default goes on the singleton `settings` row (`id = 1`) as `<field>_default`, not as a new table.

## Repository SQL
- A query run for a user that touches user-owned rows filters on the owner in the statement itself, except a topic-child read by topic id (`Deliveries.ListForTopic`) whose caller has already loaded the topic with the owner's id. A background-job query that acts for no user may read and write across users for its own work (`Topics.DueForCheck`, `Deliveries.ListInFlight` / `MarkCompleted`, `TopicEvents.DeleteOlderThan`).
- `topic_deliveries` stays unique on `(topic_id, infohash)`; `Deliveries.Record` uses `ON CONFLICT DO NOTHING`. A scheduler retry of the same infohash keeps the existing row (`LatestFiles` / `LatestOther` exclude it by infohash); only an explicit topic reset clears a topic's rows (`DeleteForTopic`), and replace-on-update prunes rows whose torrent it removed (`DeleteByInfohashes`).
- `files` JSONB on `topic_deliveries`: NULL means unknown, `[]` means a known empty list. Code must not collapse the two.
- `ANY($n::uuid[])` never receives a nil slice; send an empty array.
- A new or changed statement that uses JSONB operators, a `CASE`, `IS NOT DISTINCT FROM`, `COALESCE`/`LEAST`/`GREATEST` on a write, or a partial unique index gets a `//go:build integration` test under `internal/db/repo/*_integration_test.go` that runs it against real Postgres. A pgxmock test only pins SQL text and does not count.
- Integration tests create their own throwaway user and do not depend on test order or on rows another test made.
