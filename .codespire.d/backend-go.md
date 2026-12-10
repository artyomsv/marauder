---
paths: ["backend/**/*.go", "backend/go.mod"]
blocking: true
---
# Backend (Go) rules

## HTTP API
- Handlers return errors only through `problem.Write` with a `*problem.Error` built by `problem.New` or a `problem.Err*` factory. No `http.Error`, no raw strings, no `json.NewEncoder(w).Encode(err)`. Exceptions already in place: the SSE stream handler and the router's health probe.
- Never hand `problem.Write` a bare error: it becomes a 500 whatever the cause, with the error's text as `detail`. Use the `problem.Err*` whose status matches the failure. `detail` reaches the caller verbatim, so new code gives an internal failure a fixed detail and logs the cause; it does not pass `err.Error()` (a database, crypto or client error) into it.
- New package-private JSON response structs in `internal/api/handlers` are named `*View`. A `*View` is never decoded from a request body.
- Every read or write of a user-owned row (topics, clients, notifiers, tracker_credentials, topic_deliveries, topic_events) made for a request is scoped by the caller's user id: in the SQL statement (`WHERE ... AND user_id = $n`, or a join to `topics` keyed on the owner), or, for a topic's child rows read by topic id (`Deliveries.ListForTopic`), only after the handler loaded that topic with the caller's id (`Topics.GetByID(id, &uid)`). A not-owned id answers 404, the same as a missing one. Exception: a background job that acts for no user may read and write across users for its own bounded work (the scheduler's `Topics.DueForCheck` and its per-topic writes, the progress watcher's `Deliveries.ListInFlight`, the retention pruner's `TopicEvents.DeleteOlderThan`); its rows never go back to an HTTP response unfiltered.
- A nullable FK on a user-owned table that the request body sets (`client_id`, `notifier_id`) is re-scoped by user id wherever it is used (`Clients.GetByID(id, uid)`, `Notifiers.ListForUser`). A new consumer that reads it back without that filter is an IDOR.
- Admin-only endpoints are registered inside the router's `middleware.RequireAdmin` group. Settings writes are admin-only. A settings read that only fills defaults (topic create's `topicDefaults`) fails open to the built-ins on a DB error.
- A per-resource action that must not run twice concurrently uses the existing `sync.Map` single-flight pattern (429), placed after the ownership check and released with `defer`.

## Layering
- `internal/db/repo` returns `domain` types or repo-local structs. No `pgx.Rows`, `pgconn` or SQL types escape the repo package.
- Consumers (scheduler, poller, handlers) depend on small consumer-side interfaces, not concrete repo structs, so they stay unit-testable without a DB.
- `domain.Topic.Extra` / `Check.Extra` are read only through `internal/extra` (`extra.Int`, `extra.String`, `extra.StringSlice`). No new local type-assertion helpers.
- Logic shared by the HTTP handler and the Sonarr poller lives in one package (`topics.BuildAndCreate`, `topics.CanonicalTopicURL`, `trackercreds.Warm`, `clientremove`). Do not reimplement it inline in either caller.

## Configuration
- A new setting is a field on `config.Config` with an `env:"MARAUDER_..."` tag, and is documented in `deploy/.env.example`.
- A credential never lands in a ConfigMap: the chart renders `.Values.config` into one verbatim. A secret setting the chart supplies is a key in the chart's Secret, injected by `secretKeyRef` (as `MARAUDER_MASTER_KEY` and `PGPASSWORD` are); non-secret settings may go through `.Values.config`.
- A secret setting has no non-empty default. `MARAUDER_MASTER_KEY` and `MARAUDER_DB_URL` stay `required`.

## Errors and outbound calls
- Wrap with `fmt.Errorf("...: %w", err)`; test sentinels with `errors.Is` / `errors.As`, never by string compare, except inside the scheduler's `classifyError` fallback.
- Every outbound HTTP request is built with `http.NewRequestWithContext` from the caller's context. New code reads a response body through `io.LimitReader` with an explicit cap (some client plugins still read unbounded; do not copy them).
- A `download.submitted` delivery note names the failed step only. Use a safe, actionable summary for the `check.failed` body and `last_error`. Keep the typed cause for classification and redact credentials before logging diagnostics.
- New or changed code never puts a credential from an outbound URL into an error or log: strip the entire userinfo, redact secret query parameters such as `apikey` and `passkey`, and for endpoints with credentials in the path (Telegram's bot token) log the origin (scheme and host) only. This applies to URLs carried inside wrapped transport errors too. Decrypted client config, passwords and session cookies are never logged.
- FlareSolverr answers HTTP 200 on a failed command; a call must check the JSON envelope `status`.

## Events, notifications, metrics
- New event kinds are `events.Type` constants with an entry in the `policies` map (Persist / Notifiable / SSE) and are emitted only through `events.Bus.Emit`. A user's own action is not Notifiable. A new Notifiable event is also added to the subscription groups and defaults in `frontend/src/lib/events.ts`; one the UI consumes over SSE gets its handling in `frontend/src/lib/events-stream.ts` in the same change (a state update, a cache patch or a query invalidation, as the event needs); a persisted topic event sent over SSE is also added to `PERSISTED` there, so an open topic history refetches. When extending a notifier group, check existing explicit subscriptions and legacy aliases: the picker shows a partly selected group when stored subscriptions cover only some members, and dispatch matches the displayed selection.
- Notifiers send `SourceURL` to third parties verbatim (the webhook's `source_url`), so it holds only a verified public link or a URL with credentials removed from every component, including the path and fragment (Torznab/Newznab topic URLs carry `apikey`); when the tracker cannot give a safe link, it stays empty. Notifiers omit empty `SourceURL` / `AuthorComment` fields.
- Telegram messages use `parse_mode: HTML` and pass every interpolated field through `html.EscapeString`.
- Metric names follow `marauder_<subsystem>_<name>_<unit>`. Label values are bounded sets (tracker name, client name with `clientremove.ClientLabel`'s `"unknown"` fallback, a fixed result enum). Never a user id, topic id, URL or error string.

## Dependencies (go.mod)
- `github.com/jackc/pgx/v5` stays below v5.12.0 and `github.com/pressly/goose/v3` below v3.30.0 until pgxmock v6 is stable (pgxmock v5 does not implement `BatchResults.Tx`).

## Tests
- A changed HTTP tracker or client plugin is tested against recorded fixtures through `httptest` (with `plugins/e2etest.HostRewriteTransport` for tracker e2e); a filesystem-only client (`downloadfolder`) is tested against `t.TempDir()`. No live site or service in the default test run.
- A test that reads the effect of a background goroutine waits for it (channel, `Eventually`-style poll); it never asserts right after the call returns.
