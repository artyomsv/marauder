# Clean up topics whose Sonarr series is gone — design

Source: artyomsv/marauder#297. Builds on the topic-to-series links of
artyomsv/marauder#281 (`2026-12-16-sonarr-series-identity-design.md`).

## 1. Problem

A topic linked to a Sonarr series keeps running after the series is removed
from Sonarr. Every tracker update still goes to the download client, and Sonarr
can no longer import it. The user has to find and delete such topics by hand.

The request: an opt-in setting that removes a linked topic when its series is
no longer in Sonarr. It must cover every linked topic (from a grab or linked by
hand), act only on a successful Sonarr answer, wait a grace period, and leave
torrents and files alone.

## 2. Decisions

1. **Per Sonarr instance, off by default.** Three fields: a switch, a grace
   period in days (default 7, range 1 to 90), and the action.
2. **The action is a setting: delete the topic (default) or pause it.** Decided
   on 2026-12-18. See 4.4 for what pause means.
3. **Torrents and files are never touched** in this version. See 9.
4. **"Missing" is read from the whole library, in one request.** A new
   component asks `GET /api/v3/series` once an hour per instance. This replaces
   the idea of reusing `revalidateLinks`, for three reasons:
   - One answer covers all links at the same moment. Only that makes a check
     for an empty or foreign library possible (see 5).
   - `revalidateLinks` looks at a link once in 24 h, 20 links per tick. The
     clock of the grace period would start late and unevenly.
   - The poller has no event bus and no audit log. The new component gets both.
5. **The state is on the link**: `topic_sonarr_links.missing_since`, and
   `missing_handled_at` for a topic that was already paused for this absence.
   `missing_since` is written only while the switch is on. So the grace period never starts
   before the admin turned the switch on.
6. **A second, different request confirms each action.** Right before a topic
   is deleted or paused, `GET /api/v3/series?tvdbId=` must also say the series is absent.
7. **Topics without a link are out of scope.** See 10.

## 3. Verified facts

Read in the code on 2026-12-18.

| Fact | Where |
|---|---|
| `SeriesByTVDBID` returns `nil, nil` for an absent series; `ListSeries` returns the whole library | `backend/internal/sonarr/client.go` |
| `revalidateLinks` treats "not found" and "found, but `toDomain()` refused it" the same way | `backend/internal/sonarr/links.go` |
| Deleting a topic cascades to `topic_deliveries`, `topic_sonarr_links` and `topic_events` | migrations `0001`, `0006`, `0022` |
| Deleting an instance deletes its links (not the topics). A detached link names no instance and stays | migrations `0022`, `0024` |
| `Bus.Emit` persists only when `TopicID` is set, and the row has a foreign key to the topic | `backend/internal/events/bus.go`, migration `0001` |
| `audit_log` has no foreign key to topics (`target_id` is text) | migration `0001`, `repo/audit.go` |
| `topics.notifier_id` is `ON DELETE SET NULL` towards notifiers, so the id read from a deleted topic still names a notifier | migration `0007` |
| `RecordCheckResult`, `MarkEpisodeDownloaded` and `VerifyCheckState` return `ErrStaleCheckResult` when the topic row is gone | `backend/internal/db/repo/topics.go` |
| The poller's cursor only moves forward, and a new instance starts at "now" | `backend/internal/sonarr/poller.go` (`pollOnce`) |
| `Assign` returns `ErrNotFound` when the topic does not exist | `backend/internal/db/repo/sonarr_links.go` |
| `RecordCheckResult` always writes `status` (`active` or `error`), guarded only by the pair `(last_checked_at, next_check_at)`. `UpdateStatus` moves neither, so a check that is running when a topic is paused sets it back to active | `backend/internal/db/repo/topics.go` |
| `SonarrInstances.Update` is the only statement that writes `enabled`, `url` and the API key | `backend/internal/db/repo/sonarr_instances.go` |
| A notifier with a non-empty `events` list gets only the listed types. The form stores an explicit list | `backend/internal/notify/dispatcher.go`, `frontend/src/lib/events.ts` |
| An SSE reconnect replays persisted events only and does not refetch the topic list | `frontend/src/lib/hooks/useEventStream.ts` |

## 4. Behaviour

### 4.1 The sweep

A new goroutine, `sonarr.Cleaner` (`backend/internal/sonarr/cleanup.go`), built
like `ImportWatcher`. It ticks every 5 minutes. An instance is due when it is
enabled, has the switch on, has a URL and a key, and its last sweep in this
process is older than 1 hour. Nothing runs when no instance has the switch on.

One sweep of one instance:

1. `ListSeries`. **Any error ends the sweep. Nothing is written.**
2. Build the set of TVDB ids in the answer. A series counts as present by its
   TVDB id alone, also when its title is empty. This is the fix for the
   `toDomain()` case: a series Sonarr returned is never "gone".
3. Checks of section 5. A failed check puts the sweep **on hold**: nothing is
   marked, cleared or deleted.
4. Clear `missing_since` of links whose series is in the set. Emit
   `series.returned` for each.
5. Set `missing_since = now()` on live links whose series is not in the set and
   that have no mark yet. Emit `series.missing` for each.
6. Read up to 20 links whose mark is older than the grace period. For each:
   - `SeriesByTVDBID`. An error ends the sweep. A series that is found clears
     the mark (`series.returned`).
   - Otherwise run the instance's action with a guarded statement of 6.3:
     `RemoveMissingTopic` or `PauseMissingTopic`. When it changed a topic: log
     at Info, write the audit entry, count it, emit `topic.removed` or
     `topic.paused`.

Requests use the client's own timeout. A sweep is bounded by the batch of 20,
so a slow Sonarr cannot hold it for long, and the poll loop is not involved.

### 4.2 The life of a mark

| Situation | Result |
|---|---|
| Switch turned on, some series already gone | Marked at the first sweep. The full grace period follows |
| Series added again within the grace period | Mark cleared at the next sweep. The stored local series id is refreshed by `revalidateLinks` as today |
| User links the topic to another series (`Assign`) | Mark cleared in the same statement |
| User removes the link (`Detach`) | Mark cleared. The topic has no link and is never removed. **This is the way to keep a topic** |
| Switch turned off, or instance disabled | Marks of the instance cleared in the same statement. Turning it on again starts new grace periods |
| URL changed, or a new API key entered | Marks cleared: it may be another Sonarr now |
| Instance deleted | Its links are deleted by the cascade. The topics stay, without a link |
| Grace period made shorter | Applies to existing marks at the next sweep. This is the admin's own choice |
| Action changed before the grace period ends | The action set at that moment is used |
| Action changed from pause to delete | Topics that were already paused stay paused. They are not deleted: their absence is handled |
| Sonarr unreachable for days | Marks stay. Nothing is deleted without two fresh answers |
| Marauder was down | Same. The mark's age counts, and both requests must still say "gone" |

`revalidateLinks` does not write the mark. One writer keeps the rules simple.
Its only change is to tell the two cases apart (see 6.5).

### 4.3 What the user is told

Five new event types in `backend/internal/events/event.go`:

| Type | Persist | Notifiable | SSE | When |
|---|---|---|---|---|
| `series.missing` | yes | yes | yes | A link got its mark |
| `series.returned` | yes | yes | yes | A mark was cleared by the sweep |
| `topic.paused` | yes | yes | yes | The topic was paused by the cleanup |
| `topic.removed` | no | yes | yes | The topic was deleted |
| `cleanup.held` | no | yes | yes | A sweep went on hold (once per hold, see 5) |

- `topic.removed` cannot be persisted: its history row would be deleted with
  the topic, and an insert after the delete fails on the foreign key. The
  durable records are the **audit entry** and the Info log line.
- The event still carries `TopicID`, so open pages can drop the row. `Emit`
  skips the insert because the policy says `Persist: false`.
- `NotifierID` is the topic's own override, returned by the delete statement.
- `SourceURL` is the topic's tracker URL. The message is then enough to add the
  topic again.
- `cleanup.held` has no topic. It goes to the owner of the instance
  (`resolveOwner` logic: configured owner, else the first admin).

Texts (English, like all notification texts today):

- `series.missing`, warn. Title: `Series no longer in Sonarr: <series>`. Body:
  `"<topic>" will be <deleted/paused> after <date> unless the series returns to <instance>. To prevent this, link the topic to another series or remove the link.`
- `topic.removed`, warn. Title: `Topic deleted: <topic>`. Body:
  `"<series>" has been missing from <instance> since <date>. Torrents and files were not touched.`
- `topic.paused`, warn. Title: `Topic paused: <topic>`. Body: as for
  `topic.removed`, plus `Resume the topic to keep it running.`
- `series.returned`, info. Title: `Series is back in Sonarr: <series>`. Body:
  `"<topic>" stays as it is.` When the topic is paused:
  `"<topic>" is still paused. Resume it to get updates again.`
- `cleanup.held`, warn. Title: `Sonarr cleanup on hold: <instance>`. Body
  names the reason and the counts.

Telegram icons (`plugins/notifiers/telegram/telegram.go`): `🕓` for
`series.missing`, `↩️` for `series.returned`, `🗑️` for `topic.removed`, `⏸️` for
`topic.paused`, `✋` for `cleanup.held`.

**Existing notifiers.** Without help they would stay silent, because their
stored lists do not name the new types. Migration `0027` appends the five
types to every list that contains `check.failed`. Legacy rows with
`error` get them through `legacyAliases["error"]`. The events fire only after
an admin turns the switch on, so nobody gets new messages by surprise. See
open decision 11.2.

Audit entry: `audit.Generic(&ownerID, action, "topic",
topicID, "success", details)`, where `action` is `topic_removed_series_missing`
or `topic_paused_series_missing`, with display name, public URL (no apikey), series title, TVDB id,
instance name and `missing_since`.

### 4.4 The pause action

- The topic gets `status = 'paused'`, and `missing_handled_at` is set on its
  link in the same statement.
- **It happens once per absence.** A link with `missing_handled_at` is never due
  again. So a user who resumes the topic while the series is still gone keeps it
  running. Without this, each sweep would pause it again.
- **The same statement sets `next_check_at = now()`.** This moves the
  check-state token. A check that is running then cannot write `active` over the
  pause, and cannot send a torrent that has not passed `VerifyCheckState` yet.
- A topic that is already paused is only marked as handled. No event is sent.
- **When the series returns, the topic stays paused.** The mark is cleared and
  `series.returned` tells the user to resume it. Marauder does not resume it by
  itself: it cannot tell its own pause from a later one by the user.
- A handled series no longer counts for the mass-missing hold (section 5).
  Otherwise a few old paused topics would keep the cleanup on hold forever.

The manual pause button has the same race with a running check. That bug is
older than this feature and is not fixed here; it needs its own issue.

## 5. Safeguards against mass deletion

1. **Errors never count.** Only a decoded 200 answer is read.
2. **Empty library: hold.** Zero series with a TVDB id means a new or wrong
   database, not a user who removed everything. A user who really emptied the
   library deletes the topics by hand.
3. **Most links missing: hold.** Count the distinct series of the instance's
   live links (`linked`, without handled ones) and those absent from the answer (`missing`, marked or
   not). Hold when `missing >= 5` and `missing * 2 > linked`. This catches
   another Sonarr behind the same URL. Constants: `massMissingMin = 5`.
   - A hold deletes nothing, pauses nothing and marks nothing. Existing marks stay.
   - The hold is announced once (`cleanup.held`), remembered per instance in
     memory. A passed sweep resets it. After a restart it may be sent once more.
   - The way out, when the removal was real: delete the topics by hand, or
     remove their links. The notification says so.
4. **Two requests must agree**, at least one grace period apart in time: the
   library sweep that set the mark, and the per-series lookup before deletion.
5. **Marks do not survive a change of the connection** (4.2).
6. **The delete and pause statements check everything again** in the database (6.3).
7. **Notice before the act.** `series.missing` reaches the user a full grace
   period earlier, and the topic shows the date.

Known gaps, accepted:

- **A restored older Sonarr backup.** Series added after the backup are really
  absent. They are marked, the user is told, and has the grace period to add
  them again. This is the correct reading of "no longer in Sonarr".
- **A changed TVDB id of the same series.** The link then looks missing. The
  existing revalidation has the same blind spot. Notice and grace period apply.
- **A key change during a running sweep** is not seen by the statement guard
  (the URL is). The window is seconds and the URL is the same.

## 6. Backend changes

The code differs from the sketches below in these points. The code is right:

- `SonarrInstances.Update` joins the old row into the update
  (`UPDATE ... FROM prev`), so it is read before it changes.
- `Update` first locks the instance in a statement of its own, and `MarkMissing`
  locks it `FOR SHARE`. One waits for the other, so no mark stays behind when the
  cleanup is switched off during a sweep.
- A grace period of `0` in a request is a 422. Only an absent field means 7.
- `RemoveMissingTopic` locks the link row first (`FOR UPDATE`). Postgres then
  checks the condition again when a link change was running at the same moment.
- There is no `ClearMissing`: `ClearReturned` with one TVDB id does the same.
- `MissingLink` has no `CleanupAfter`; the cleaner adds the days itself.
- `SonarrLink` has no `MissingSince`: the UI needs only the date of the action.
- Wrong days or a wrong action is a 422, like the other checks of this form.
- `cleanup_links_total` outcomes: `marked`, `returned`, `removed`, `paused`,
  `unchanged`. Errors are counted per sweep.
- An instance without linked topics gets no `cleanup.held` message.

### 6.1 Migration `backend/internal/db/migrations/0027_add_sonarr_cleanup.sql`

```sql
-- +goose Up
-- +goose StatementBegin
-- Cleanup of topics whose series left Sonarr (artyomsv/marauder#297). Off:
-- nothing changes until an admin turns it on for an instance.
ALTER TABLE sonarr_instances
    ADD COLUMN cleanup_missing BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN cleanup_grace_days INTEGER NOT NULL DEFAULT 7
        CONSTRAINT sonarr_instances_cleanup_grace_days_range CHECK (cleanup_grace_days BETWEEN 1 AND 90),
    ADD COLUMN cleanup_action TEXT NOT NULL DEFAULT 'delete'
        CONSTRAINT sonarr_instances_cleanup_action_valid CHECK (cleanup_action IN ('delete', 'pause'));
-- When a sweep first saw the series absent. NULL: present, or not watched.
ALTER TABLE topic_sonarr_links
    ADD COLUMN missing_since TIMESTAMPTZ,
    -- When the pause action ran for this absence, so it runs only once.
    ADD COLUMN missing_handled_at TIMESTAMPTZ,
    ADD CONSTRAINT topic_sonarr_links_handled_is_missing
        CHECK (missing_handled_at IS NULL OR missing_since IS NOT NULL),
    ADD CONSTRAINT topic_sonarr_links_detached_not_missing
        CHECK (NOT detached OR missing_since IS NULL);
CREATE INDEX topic_sonarr_links_missing_idx
    ON topic_sonarr_links (instance_id, missing_since) WHERE missing_since IS NOT NULL;
-- A notifier that reports problems also reports these.
UPDATE notifiers
SET events = events || ARRAY['series.missing', 'series.returned', 'topic.removed', 'topic.paused', 'cleanup.held']
WHERE 'check.failed' = ANY(events) AND NOT ('topic.removed' = ANY(events));
-- +goose StatementEnd
```

Down: `array_remove` the five types, drop the index, the two constraints and the
five columns.

### 6.2 Domain and instance API

- `domain.SonarrInstance`: `CleanupMissing bool`, `CleanupGraceDays int`,
  `CleanupAction string` (`delete` or `pause`).
- `domain.SonarrLink`: `MissingSince *time.Time`, `MissingHandledAt *time.Time`,
  `CleanupAfter *time.Time`, `CleanupAction string`. `CleanupAfter` is nil unless
  the instance is enabled with the switch on and the link is not handled.
- `handlers/sonarr.go`: `cleanup_missing`, `cleanup_grace_days` and `cleanup_action` in
  `instanceReq` and `instanceView`. Absent days in a request mean 7. Outside
  1 to 90 is a 400, like the other field checks there. An empty action means
  `delete`; any other unknown value is a 400.
- `repo/sonarr_instances.go`: the three columns in `sonarrCols`, `Create`, `Update`.
  `Update` clears marks in the same statement:

```sql
WITH old AS (
    SELECT url FROM sonarr_instances WHERE id = $id FOR UPDATE
), upd AS (
    UPDATE sonarr_instances SET ... WHERE id = $id RETURNING *
), cleared AS (
    UPDATE topic_sonarr_links l SET missing_since = NULL, missing_handled_at = NULL, updated_at = now()
    FROM old, upd
    WHERE l.instance_id = upd.id AND l.missing_since IS NOT NULL
      AND (NOT upd.enabled OR NOT upd.cleanup_missing
           OR upd.url IS DISTINCT FROM old.url OR $key_entered)
)
SELECT <sonarrCols> FROM upd
```

  `$key_entered` is `inst.APIKey != ""`. A key typed again counts as changed.

### 6.3 Link repository — new file `backend/internal/db/repo/sonarr_cleanup.go`

Methods on `*SonarrLinks`. `MissingLink` holds topic id, owner, notifier id,
display name, URL, TVDB id, series title, `MissingSince`, `CleanupAfter`.

`LinkedSeries(ctx, instanceID) ([]int, error)`:
`SELECT DISTINCT tvdb_id FROM topic_sonarr_links WHERE instance_id = $1 AND NOT detached AND missing_handled_at IS NULL`.

`ClearReturned(ctx, instanceID, present []int) ([]MissingLink, error)`:

```sql
UPDATE topic_sonarr_links l SET missing_since = NULL, missing_handled_at = NULL, updated_at = now()
FROM topics t
WHERE l.instance_id = $1 AND l.missing_since IS NOT NULL
  AND l.tvdb_id = ANY($2::int[]) AND t.id = l.topic_id
RETURNING l.topic_id, t.user_id, t.notifier_id, t.display_name, t.url, l.tvdb_id, l.series_title, t.status
```

`MarkMissing(ctx, instanceID, url string, present []int) ([]MissingLink, error)`:

```sql
UPDATE topic_sonarr_links l SET missing_since = now(), updated_at = now()
FROM topics t, sonarr_instances i
WHERE l.instance_id = $1 AND NOT l.detached AND l.missing_since IS NULL
  AND NOT (l.tvdb_id = ANY($3::int[]))
  AND t.id = l.topic_id
  AND i.id = l.instance_id AND i.enabled AND i.cleanup_missing AND i.url = $2
RETURNING l.topic_id, t.user_id, t.notifier_id, t.display_name, t.url, l.tvdb_id, l.series_title,
          l.missing_since, l.missing_since + make_interval(days => i.cleanup_grace_days)
```

`present` is never empty here (section 5.2). Pass a non-nil slice anyway: a nil
slice encodes as NULL, and `ANY(NULL)` matches no row.

`ClearMissing(ctx, topicID, since time.Time) error`: clears one mark, only when
`missing_since = $2`. Used when the lookup before deletion finds the series.

`ListDueForCleanup(ctx, instanceID, limit) ([]MissingLink, error)`:

```sql
SELECT l.topic_id, l.tvdb_id, l.series_title, l.missing_since
FROM topic_sonarr_links l JOIN sonarr_instances i ON i.id = l.instance_id
WHERE l.instance_id = $1 AND NOT l.detached AND i.enabled AND i.cleanup_missing
  AND l.missing_handled_at IS NULL
  AND l.missing_since <= now() - make_interval(days => i.cleanup_grace_days)
ORDER BY l.missing_since
LIMIT $2
```

`RemoveMissingTopic(ctx, instanceID, url string, m MissingLink) (*MissingLink, error)`.
`nil, nil` means nothing was deleted: something changed, and the next sweep
decides again.

```sql
DELETE FROM topics t
USING topic_sonarr_links l, sonarr_instances i
WHERE t.id = $1
  AND l.topic_id = t.id AND NOT l.detached
  AND l.instance_id = $2 AND l.tvdb_id = $3
  AND l.missing_since = $4 AND l.missing_handled_at IS NULL
  AND i.cleanup_action = 'delete'
  AND i.id = l.instance_id AND i.enabled AND i.cleanup_missing AND i.url = $5
  AND l.missing_since <= now() - make_interval(days => i.cleanup_grace_days)
RETURNING t.id, t.user_id, t.notifier_id, t.display_name, t.url, l.series_title, l.missing_since
```

`PauseMissingTopic(ctx, instanceID, url string, m MissingLink) (*MissingLink, error)`.
`nil, nil` means no topic was paused: something changed, or it was paused already.

```sql
WITH handled AS (
    UPDATE topic_sonarr_links l SET missing_handled_at = now(), updated_at = now()
    FROM sonarr_instances i
    WHERE l.topic_id = $1 AND NOT l.detached
      AND l.instance_id = $2 AND l.tvdb_id = $3
      AND l.missing_since = $4 AND l.missing_handled_at IS NULL
      AND i.id = l.instance_id AND i.enabled AND i.cleanup_missing AND i.url = $5
      AND i.cleanup_action = 'pause'
      AND l.missing_since <= now() - make_interval(days => i.cleanup_grace_days)
    RETURNING l.topic_id, l.series_title, l.missing_since
)
UPDATE topics t SET status = 'paused', next_check_at = now(), updated_at = now()
FROM handled h
WHERE t.id = h.topic_id AND t.status <> 'paused'
RETURNING t.id, t.user_id, t.notifier_id, t.display_name, t.url, h.series_title, h.missing_since
```

`l.missing_since = $4` is the version token. `Assign`, `Detach`, the instance
update and `ClearReturned` all set the column to NULL, so any of them landing
first makes both statements match no row. The same pattern guards
`RecordCheckResult` with `next_check_at`.

Existing statements in `sonarr_links.go`:

- `Assign`: add `missing_since = NULL, missing_handled_at = NULL` to the `DO UPDATE SET` list.
- `Detach`: add the same two (the new constraints require it).
- `sonarrLinkCols`: add `l.missing_since`, `l.missing_handled_at`,
  the instance's `cleanup_action` (read the same way) and

```sql
(SELECT l.missing_since + make_interval(days => i.cleanup_grace_days)
 FROM sonarr_instances i
 WHERE i.id = l.instance_id AND i.enabled AND i.cleanup_missing
   AND l.missing_handled_at IS NULL)
```

  A scalar subquery, so `Get`, `ListForUser` and `ListStale` keep their shape.
  `GET /topics` then returns the four new fields of `SonarrLink`.

### 6.4 `backend/internal/sonarr/cleanup.go`

```go
func NewCleaner(log zerolog.Logger, master *crypto.MasterKey, instances instancesStore,
    admin adminResolver, store cleanupStore, emit eventEmitter, audit auditRecorder,
    baseURL string, httpTimeout time.Duration) *Cleaner
func (c *Cleaner) Start(ctx context.Context)
func (c *Cleaner) sweep(ctx context.Context, inst domain.SonarrInstance)
func judgeLibrary(linked, present []int) (missing []int, hold string) // pure
```

- `cleanupStore` is the consumer-side interface over the seven methods of 6.3.
- `auditRecorder` has one method, `Generic(...)`; `*audit.Logger` satisfies it.
- `judgeLibrary` returns hold `"empty_library"` or `"mass_missing"`, or `""`.
- Constants: `cleanupTick = 5 * time.Minute`, `sweepEvery = time.Hour`,
  `cleanupBatch = 20`, `massMissingMin = 5`.
- Wiring in `backend/cmd/server/main.go`, next to the import watcher:
  `go sonarr.NewCleaner(...).Start(rootCtx)`.

### 6.5 `revalidateLinks` (`backend/internal/sonarr/links.go`)

Three branches where there are two today:

- `found == nil`: as today (log, `missing_series`, `MarkValidated`).
- `found != nil` and `toDomain()` refuses it: Warn "sonarr returned the series
  without the fields that identify it", new outcome `invalid_series`,
  `MarkValidated`. Not counted as missing.
- usable: `refreshLink`, as today.

This part is a fix of its own and can ship first (section 13).

### 6.6 Other backend touch points

- `events/event.go`: the five types and policies of 4.3.
- `notify/dispatcher.go`: add the five types to `legacyAliases["error"]`.
- `plugins/notifiers/telegram/telegram.go`: five icons.
- `metrics/metrics.go`:
  - `marauder_sonarr_cleanup_sweeps_total{result}`: `ok`, `error`,
    `hold_empty_library`, `hold_mass_missing`.
  - `marauder_sonarr_cleanup_links_total{outcome}`: `marked`, `returned`,
    `removed`, `paused`, `kept_present`, `stale`, `error`.

## 7. Races and side effects

| Case | What happens |
|---|---|
| User links another series while the sweep deletes | Whichever statement runs first wins. Link first: the token no longer matches, nothing is deleted. Delete first: `Assign` finds no topic and the API answers 404 |
| User edits the topic at that moment | The edit lands before the delete and is lost with the topic, or after it and gets 404. No guard: an edit of other fields says nothing about the series |
| A scheduler check is in flight | `VerifyCheckState` before `Add` and the write guards return `ErrStaleCheckResult` for the missing row. The worker drops its result |
| The check already passed `VerifyCheckState` | The torrent is added to the client and stays there. `Deliveries.Record` and the history insert fail on the foreign key and are logged. A `download.submitted` message can arrive after `topic.removed`. Accepted: the window is one client call wide, and torrents are left alone by design |
| A download is still running | Its delivery row goes with the topic. The torrent keeps downloading in the client. Marauder reports no completion for it. Removal does not wait: a delivery can stay unfinished forever (torrent deleted by hand) and would block the cleanup |
| An import is being watched | The row is gone, the watch ends. Sonarr cannot import for a series it does not have |
| Paused and notify-only topics | Deleted like any other linked topic. With the pause action, a paused topic is only marked as handled |
| User resumes a topic the cleanup paused | It runs again and is not paused a second time for the same absence (4.4) |
| Two topics linked to the same series | The action runs for both, each with its own events |

**Can the poller create the topic again?** No, not from old history. The
cursor only moves forward, and a new or re-created instance starts at "now".
A topic comes back only through a **new** grab.

**Series added again after the topic was deleted.** When Sonarr grabs the
release again through its indexer, the poller creates a new topic and links it,
as for any grab. A topic that was linked by hand does not come back by itself.
The user adds it again from the URL in the notification. The new topic starts
with an empty hash and delivers the current release.

## 8. Frontend changes

- `lib/api.ts`: `cleanup_missing`, `cleanup_grace_days`, `cleanup_action` on the
  instance types; `MissingHandledAt`, `CleanupAfter`, `CleanupAction` on
  `SonarrLink`.
- `components/integrations/SonarrCleanupFields.tsx` (new): a `CheckRow`
  and, when checked, a number input for the days (1 to 90, default 7)
  and a select for the action (delete, the default, or pause). Used in
  `SonarrInstanceForm.tsx`; defaults and mapping in `sonarrForm.ts`.
- `components/topics/SonarrBadge.tsx`: when `CleanupAfter` is set, the badge is
  amber, shows a clock icon and the tooltip `topics.sonarr.cleanupPendingDelete` or
  `topics.sonarr.cleanupPendingPause`. When `MissingHandledAt` is set and the topic
  is paused, the tooltip is `topics.sonarr.cleanupPaused`.
- `components/topics/SonarrLinkSection.tsx`: a notice above the series picker
  when `CleanupAfter` is set, with the date and the two ways to keep the topic.
  A topic the cleanup paused gets `topics.sonarr.cleanupPaused` there instead.
- `lib/events.ts`: one new checkbox `topic.removed` that stores
  `["series.missing", "series.returned", "topic.removed", "topic.paused", "cleanup.held"]`. Labels for the new
  types in the timeline.
- `lib/events-stream.ts`:
  - `series.missing`, `series.returned`, `topic.paused`: add to `PERSISTED`, invalidate
    `QK.topics`.
  - `topic.removed`: invalidate `QK.topics`, `useCheckStatus.clear(topicId)`,
    `qc.removeQueries` for `QK.topicStatus(topicId)` and `QK.topicEvents(topicId)`.
- `lib/hooks/useEventStream.ts`: on every open after the first, invalidate
  `QK.topics`. `topic.removed` has no id and is not replayed, so a tab that was
  offline would otherwise keep the deleted row.

Texts:

| Key | en | ru |
|---|---|---|
| `settings.sonarr.cleanup` | Clean up topics when their series leaves Sonarr | Очищать темы, когда сериал удалён из Sonarr |
| `settings.sonarr.cleanupHint` | Applies to every topic linked to a series of this instance. Marauder waits for the grace period, then deletes or pauses the topic. Torrents and files stay. | Действует для всех тем, связанных с сериалами этого экземпляра. Marauder ждёт указанный срок, затем удаляет тему или ставит её на паузу. Торренты и файлы остаются. |
| `settings.sonarr.cleanupDays` | Grace period (days) | Срок ожидания (дни) |
| `settings.sonarr.cleanupAction` | After the grace period | После срока ожидания |
| `settings.sonarr.cleanupActionDelete` | Delete the topic | Удалить тему |
| `settings.sonarr.cleanupActionPause` | Pause the topic | Поставить тему на паузу |
| `topics.sonarr.cleanupPendingDelete` | {series} is no longer in Sonarr. This topic will be deleted after {date}. | Сериала {series} больше нет в Sonarr. Тема будет удалена после {date}. |
| `topics.sonarr.cleanupPendingPause` | {series} is no longer in Sonarr. This topic will be paused after {date}. | Сериала {series} больше нет в Sonarr. Тема будет поставлена на паузу после {date}. |
| `topics.sonarr.cleanupPaused` | Marauder paused this topic because {series} is no longer in Sonarr. Resume it to keep it running. | Marauder поставил тему на паузу: сериала {series} больше нет в Sonarr. Возобновите её, чтобы она работала дальше. |
| `topics.sonarr.cleanupKeep` | To prevent this, add the series to Sonarr again, link another series or remove the link. | Чтобы этого не произошло, верните сериал в Sonarr, свяжите тему с другим сериалом или удалите связь. |
| `events.sonarr_cleanup` (the checkbox) | series removed from Sonarr | сериал удалён из Sonarr |
| `events.series_missing` | series no longer in Sonarr | сериала больше нет в Sonarr |
| `events.series_returned` | series is back in Sonarr | сериал снова в Sonarr |
| `events.topic_paused` | paused: series left Sonarr | пауза: сериал удалён из Sonarr |

## 9. Torrent removal: not in this version

The request asks for torrents and files to stay by default, and that default is
the whole of this version. Reasons to leave the option out:

- It is the one part that cannot be undone, and here nobody clicks a button.
- Sonarr already offers to delete the files when a series is removed.
- It needs `clientremove`, its warnings, and a rule for unreachable clients.
  That is a feature of its own.

If it is asked for later: a third instance field "also remove the torrents from
the client", files kept, built on `clientremove.GroupByClient`, run before the
delete statement.

## 10. Topics without a Sonarr link: no automatic cleanup

For a linked topic, Sonarr is an outside source that says "this is no longer
wanted". A topic added by hand has no such source. Every rule we could invent
is a guess:

- *No update for N days.* This is the normal state of a finished season that
  waits for the next one. Deleting it loses exactly the topic the user wants.
- *Errors for N days.* Trackers stay down or blocked for weeks, and accounts
  expire. The topic is fine.
- *The tracker says the topic is gone.* Our error codes cannot tell "deleted"
  from "moved", "merged" or "needs a login" reliably.

Recommendation: do not delete on a guess. Offer the reporter a follow-up issue
for a **view**, not an action: filter or sort the topic list by "no update for
N days" and "failing since", and use the bulk delete that exists. The user
decides. This is not part of artyomsv/marauder#297.

## 11. Open decisions

Delete or pause is decided: it is a setting, with delete as the default (4.4).

1. **Notify when the wait starts (`series.missing`)?** Recommended: **yes**. It
   is the only message that arrives while the removal can still be stopped.
   Cost: two messages per removed series.
2. **Add the new types to existing notifiers in the migration?** Recommended:
   **yes**, for lists that contain `check.failed`. Without it most users of
   the feature get no message. The alternative is to follow the `import.*`
   precedent (new types are opt-in) and say so in the docs.
3. **Numbers.** Sweep every hour, hold at 5 series and
   more than half. Recommended as written; all are constants.

## 12. Measured

Measured on 2026-12-18 with throwaway containers: Sonarr 4.0.17.2952, 4.0.20.3014
and 4.0.0.748, SQLite. The large library had 3000 series and 384,273 episodes.

1. **A removed series is gone at once.** It is absent from `GET /api/v3/series`,
   and `?tvdbId=` answers 200 with `[]`.
2. **No short list was seen.** `GET /api/v3/series` was sent one after the other
   through a cold start, two restarts, a kill, an image change and a database
   upgrade (schema 200 to 217). Until Sonarr was ready there was no HTTP answer
   at all. The first 200 always had the whole library. Not measured: a Sonarr on
   PostgreSQL, and one behind a reverse proxy (its error page is not a 200).
3. **An erased database keeps the API key** and answers 200 with `[]`. The
   empty-library hold (5.2) is needed.
4. **3000 series: 15.1 MB in 2.5 to 2.8 s**, against a timeout of 30 s and a body
   limit of 64 MiB. A library above about 12,000 series would pass the limit. The
   answer then cannot be decoded, and the sweep ends without a change.
5. **Sonarr deletes the history of a removed series** (one test row).
6. **A torrent that the client already has**, after a topic is added again:
   Transmission 4.1.2 answers `torrent-duplicate` with `success`. Deluge 2.2.0
   answers with the error `Torrent already in session`, for a file and for a
   magnet. The Deluge plugin reported that as a failed delivery; it now counts as
   delivered. qBittorrent was not measured here; its plugin already accepts a
   duplicate.
7. **The whole feature against a real Sonarr** (4.0.20.3014), in a separate
   Marauder with test topics. The grace period was passed by moving
   `missing_since` back by 8 days. Delete, pause once, a resumed topic, a
   returned series, a removed link, another series, the switch off, 5 of 5
   missing, an empty library and a 503 all gave the designed result. The empty
   library and the 503 came from a stub server.

## 13. Tests

Unit (`backend/internal/sonarr/cleanup_test.go`, fakes, `httptest` Sonarr):

- `judgeLibrary`, table-driven: all present; some missing; empty library;
  4 of 4 missing (no hold); 5 of 9 (hold); 5 of 10 (no hold).
- `ListSeries` error: no store call at all.
- Hold: no mark, no clear, no delete; `cleanup.held` once over two sweeps, and
  again after a passed sweep.
- A series with a TVDB id and no title counts as present.
- Mark and return emit the right events to the topic's owner and notifier.
- Before deletion: lookup error ends the sweep; found series clears the mark;
  absent series deletes, audits and emits `topic.removed` with the URL.
- A delete that matched no row emits nothing.
- Action pause: pauses, audits and emits `topic.paused`; never deletes.
- A returned series of a handled link says that the topic is still paused.
- An instance with the switch off, disabled or without a key is not swept.
- The per-instance hour is respected.

`links_test.go`: the three branches of `revalidateLinks`.
`events/policy_test.go`, `notify/dispatcher_test.go`, telegram tests: the new
types, aliases and icons.

Repo integration (`sonarr_cleanup_integration_test.go`, real Postgres):

- `MarkMissing` skips detached links, marked links and present series, and
  writes nothing when the URL differs or the switch is off.
- `ClearReturned` clears only present series.
- `ListDueForCleanup` honours the instance's days.
- `RemoveMissingTopic` deletes, and deliveries, link and events are gone. It
  matches no row after `Assign`, after `Detach`, after `ClearReturned`, with
  the switch off, with the instance disabled, with another URL, and before
  the grace period ends.
- `PauseMissingTopic`: same guards. It pauses once; after a resume, the link is
  not due again. An already paused topic is marked handled and returns no row.
  `RecordCheckResult` with the old token returns `ErrStaleCheckResult` and the
  topic stays paused.
- Changing the action to `delete` does not make a handled link due.
- `LinkedSeries` leaves out handled links.
- `SonarrInstances.Update` clears marks on switch off, disable, URL change and
  a new key, and keeps them on an unrelated edit.
- `Assign` and `Detach` clear the mark. `ListForUser` returns `CleanupAfter`
  only with the switch on.
- Migration `0027` up and down, with a notifier row of each kind.

Frontend (Vitest):

- `sonarrForm.test.ts`, `SonarrInstanceForm.test.tsx`: the three fields, the
  days and action inputs hidden while unchecked, range check.
- `SonarrBadge.test.tsx`, `SonarrLinkSection.test.tsx`: pending state shown
  only with `CleanupAfter`.
- `events-stream` test: `topic.removed` invalidates the list and drops the
  topic's queries; `series.*` invalidate the list.
- `EventPicker` test: the new checkbox stores five types.

CI runs all of them. Nothing is built or tested on the host.

## 14. Docs

Same pull request as the code they describe:

- `docs/sonarr-integration.md`: new section "When a series leaves Sonarr"
  (switch, grace period, delete or pause, how to keep a topic, the two holds, what is never
  touched), plus the three fields in "Configuration".
- `CLAUDE.md`: the `sonarr` and `db/repo` rows, the `events` row, the frontend
  tree (`SonarrCleanupFields.tsx`).
- `CHANGELOG.md`, `[Unreleased]`.
- No new environment variable, no Helm or Compose change.

## 15. Rollout

Two pull requests. The branch name must start with the issue number
(`297-...`), or the release does not comment on artyomsv/marauder#297.

1. `fix(sonarr): do not report a series without a title as gone` — section
   6.5 and its tests. Small, safe, a patch release.
2. `feat(sonarr): clean up topics whose series left Sonarr` — everything else,
   backend and frontend together, so the release that adds the API also has
   the form. Each body ends with `Ref artyomsv/marauder#297`.

Nothing changes for an existing install until an admin turns the switch on.
The lab checks of section 12 come before the second merge.

## 16. Acceptance

- Switch off: no request to `/api/v3/series` from the cleaner, no mark, no
  deletion.
- Switch on, series removed in Sonarr: within about an hour the topic shows
  the removal date and the user gets `series.missing`.
- Series added again in time: the date disappears, the topic stays.
- Link removed or changed in time: the topic stays.
- After the grace period, action pause: the topic is paused once, the user got
  `topic.paused`, and a resumed topic keeps running.
- After the grace period, action delete: the topic is gone, the torrent and its files are
  still in the client, the user got `topic.removed` with the tracker URL, and
  the audit log has the entry.
- Sonarr stopped, or answering errors, for longer than the grace period: no
  topic is deleted.
- Sonarr pointed at an empty database: no topic is marked or deleted, and the
  owner gets `cleanup.held` once.
