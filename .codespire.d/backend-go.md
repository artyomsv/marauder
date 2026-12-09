---
paths: ["backend/**/*.go", "backend/go.mod"]
blocking: true
---
# Backend (Go) rules

## HTTP API
- Handlers return errors only through `problem.Write` with a `*problem.Error` built by `problem.New` or a `problem.Err*` factory. No `http.Error`, no raw strings, no `json.NewEncoder(w).Encode(err)`. Exceptions already in place: the SSE stream handler and the router's health probe.
- Never hand `problem.Write` a raw internal error: a non-`*problem.Error` becomes a 500 whose `detail` is `err.Error()`, which leaks SQL, hostnames or plugin output. Map it to a `problem.Err*` with a fixed detail and log the cause.
- Package-private JSON response structs in `internal/api/handlers` are named `*View` and built by a `to...View` constructor. They are never decoded from a request body.
- Every read or write of a user-owned row (topics, clients, notifiers, tracker_credentials, topic_deliveries, topic_events) is scoped by the caller's user id in the SQL statement itself (`WHERE ... AND user_id = $n`, or a join to `topics` keyed on the owner). A not-owned id answers 404, the same as a missing one. Exception: a background job that acts for no user (the scheduler's `Topics.DueForCheck`, cleanup sweeps) may read across users, and its rows never go back to an HTTP response unfiltered.
- A nullable FK on a user-owned table that the request body sets (`client_id`, `notifier_id`) is re-scoped by user id wherever it is used (`Clients.GetByID(id, uid)`, `Notifiers.ListForUser`). A new consumer that reads it back without that filter is an IDOR.
- Admin-only endpoints are registered inside the router's `middleware.RequireAdmin` group. Settings writes are admin-only; settings reads fail open to the built-in defaults on a DB error.
- A per-resource action that must not run twice concurrently uses the existing `sync.Map` single-flight pattern (429), placed after the ownership check and released with `defer`.

## Layering
- `internal/db/repo` returns `domain` types or repo-local structs. No `pgx.Rows`, `pgconn` or SQL types escape the repo package.
- Consumers (scheduler, poller, handlers) depend on small consumer-side interfaces, not concrete repo structs, so they stay unit-testable without a DB.
- `domain.Topic.Extra` / `Check.Extra` are read only through `internal/extra` (`extra.Int`, `extra.String`, `extra.StringSlice`). No new local type-assertion helpers.
- Logic shared by the HTTP handler and the Sonarr poller lives in one package (`topics.BuildAndCreate`, `topics.CanonicalTopicURL`, `trackercreds.Warm`, `clientremove`). Do not reimplement it inline in either caller.

## Configuration
- A new setting is a field on `config.Config` with an `env:"MARAUDER_..."` tag, and is added to `deploy/.env.example` (and to the Helm chart's configmap/values when it matters in Kubernetes).
- Secrets have no default. `MARAUDER_MASTER_KEY` and `MARAUDER_DB_URL` stay `required`.

## Errors and outbound calls
- Wrap with `fmt.Errorf("...: %w", err)`; test sentinels with `errors.Is` / `errors.As`, never by string compare, except inside the scheduler's `classifyError` fallback.
- Every outbound HTTP request is built with `http.NewRequestWithContext` from the caller's context, and every response body is read through `io.LimitReader` with an explicit cap.
- Raw client, tracker or solver error text never reaches a notification body, a `download.submitted` note or a user-facing message: it can be an HTML error page. It goes to the log only.
- FlareSolverr answers HTTP 200 on a failed command; a call must check the JSON envelope `status`.

## Events, notifications, metrics
- New event kinds are `events.Type` constants with an entry in the `policies` map (Persist / Notifiable / SSE) and are emitted only through `events.Bus.Emit`. A user's own action is not Notifiable.
- Topic-scoped notifiable emissions stamp `SourceURL`. Notifiers omit empty `SourceURL` / `AuthorComment` fields.
- Telegram messages use `parse_mode: HTML` and pass every interpolated field through `html.EscapeString`.
- Metric names follow `marauder_<subsystem>_<name>_<unit>`. Label values are bounded sets (tracker name, client name with `clientremove.ClientLabel`'s `"unknown"` fallback, a fixed result enum). Never a user id, topic id, URL or error string.

## Dependencies (go.mod)
- `github.com/jackc/pgx/v5` stays below v5.12.0 and `github.com/pressly/goose/v3` below v3.30.0 until pgxmock v6 is stable (pgxmock v5 does not implement `BatchResults.Tx`).

## Tests
- A changed tracker or client plugin is tested against recorded fixtures through `httptest` (with `plugins/e2etest.HostRewriteTransport` for tracker e2e), never against a live site in the default test run.
- A test that reads the effect of a background goroutine waits for it (channel, `Eventually`-style poll); it never asserts right after the call returns.
