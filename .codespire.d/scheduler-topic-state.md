---
paths: ["backend/internal/scheduler/**", "backend/internal/db/repo/**", "backend/internal/topics/**", "backend/internal/sonarr/**", "backend/internal/clientremove/**", "backend/internal/progress/**", "backend/internal/domains/**", "backend/internal/api/handlers/topics*.go", "backend/internal/api/handlers/settings*.go"]
blocking: true
---
# Scheduler, topic state and delivery rules

## The check-state token
- `topics.last_checked_at` + `topics.next_check_at` together are an optimistic-concurrency token. Their only writers are `RecordCheckResult`, `ResetCheckState`, `QueueRecheck` and `Topics.Update` (shorter interval only). A new writer of either column is a new token mover and must be named as such.
- Every write a check worker makes to its topic row (`RecordCheckResult`, `MarkEpisodeDownloaded`, `MarkEpisodesDownloaded`, `SetFolderNameSeen`, and any new one) guards on `last_checked_at IS NOT DISTINCT FROM $a AND next_check_at = $b` with the token from the topic snapshot the worker actually checks, including the row refreshed by `awaitCheckTurn` for spaced trackers. A write whose outcome the worker acts on (`RecordCheckResult`, `MarkEpisode(s)Downloaded`, `VerifyCheckState`) returns `repo.ErrStaleCheckResult` on zero rows. `=` instead of `IS NOT DISTINCT FROM` breaks the post-reset NULL case.
- `repo.ErrStaleCheckResult` is logged at Info and dropped; it stops the episode loop. It is not an error result.
- `Topics.VerifyCheckState` runs immediately before `clientPlugin.Add` (after `planDelivery` / `planFolderName`) and before a notify-only announcement. A stale token aborts with nothing submitted to the client and no notify-only announcement. (Download-mode `release.found` is emitted earlier, before `downloadAllPending`, so this guard does not cover it.) Today a plain DB error there logs a Warn and proceeds; that fail-open is existing behaviour, not a requirement, and a change may make it fail closed (`errStatePersist`, retried next tick).
- `Topics.UpdateExtra` gains no new callers (it overwrites the whole blob without a token).
- `Deliveries.Record` is written right after a successful `Add` and before `finishDelivery`, unguarded by the token.

## Partial updates
- `Topics.Update` pointer parameters (interval, display name, follow-title flag, `*FolderNamePolicy`) mean nil = leave the column alone. A caller that is not changing a field passes nil, never the value it read. The Sonarr poller passes nil for all of them.
- Instance defaults (`settings.*_default`, Sonarr instance overrides) are materialised onto a topic at create time only: explicit choice, then instance override, then global setting, then built-in. Changing a default never rewrites existing topics; `handleExisting` / `needsRealign` never read settings.
- Policy combinations are validated by `topics.ValidUpdatePolicy` on the values the topic would store, on create and update, answering 422.

## Delivery
- The update policy (`AddPausedOnUpdate`, `OnlyNewFiles`) applies only to an update of a non-episodic topic that already has a `LastHash`; a first delivery, the first after a reset and per-episode trackers add normally (`planDelivery`). Within that scope, with `OnlyNewFiles` set and a client that can select files, no failure may let an already-delivered file download: a path that cannot prove which files are new leaves the torrent paused with a note, and never fails the check (the delivery succeeded). `AddPausedOnUpdate` alone only adds paused; it compares no file lists.
- A missing capability drops only the behaviour that needs it, with a note, and keeps the rest: under the update policy, no `WithFileSelection` adds unpaused with all files (`planDelivery`); no `WithRename` skips only the folder rename (`planFolderName`), and the update policy's pause and file selection still apply. Code never claims a pause or rename it could not perform.
- `Deliveries.SetFiles` is called only after a selection succeeded. A delivery with a selection is recorded with NULL files.
- `LatestFiles` / `LatestOther` exclude the delivery's own infohash (the retry case); the infohash is computed before the baseline read.
- Replace-on-update and folder rename never apply to per-episode trackers (`isEpisodic`) or notify-only topics. Removal is fail-open, logged and metered, and a delivery row is pruned only when its torrent was actually removed.
- Per-episode loops stop on `errors.Is(err, registry.ErrNoPendingEpisodes)` and respect `SchedulerMaxEpisodesPerTick`.

## Error classification and rotation
- A failure that is not the tracker's (client `Add`, Marauder's own storage) carries a typed sentinel (`errClientDelivery`, `errStatePersist`) applied at that exact call, so `classifyCause` does not report it as `timeout` / `unreachable`.
- Only `timeout` / `unreachable` call `domains.Store.ReportFailure`. New `last_error_code` values must not be added to that set without evidence they are network faults; `solver`, `solver_missing`, `auth`, `client`, `internal` never rotate.
- In `classifyError`, solver / clearance / Cloudflare matches stay before the HTTP-status, network and auth keyword passes.
- On the download path, `release.found` and `check.failed` are gated on the pre-check `ConsecutiveErrors == 0`. The notify-only path does not gate `release.found`.
- A failed download, and a notify-only check whose `MarkEpisodesDownloaded` fails, persist the OLD hash so the next tick retries; a successful notify-only check persists the new one. Notify-only bookkeeping runs before the announcement, so a failed mark announces nothing.

## Spacing and dispatch
- A `WithCheckSpacing` tracker's topics run on its own lane, never the shared worker queue. `awaitCheckTurn` runs before `check.started` is emitted, before `checkCtx` is created and before the duration metric starts, and re-reads the topic after the wait.
- `DueForCheck` passes the inflight ids as `NOT (id = ANY($n::uuid[]))`; a nil slice is sent as `'{}'`, never NULL.

## Credentials in background paths
- Background sign-in goes through `trackercreds.EnsureSession` or `trackercreds.Establish`. Topic creation and Sonarr use `trackercreds.Warm` for best-effort metadata. A failed scheduler sign-in stops the check and records the failure. `ErrSessionExpired` also triggers the deduplicated re-authentication notification.
