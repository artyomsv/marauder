# Sonarr series identity and import titles — design and phase plan

Source: artyomsv/marauder#281.

## Problem

A season torrent on a forum tracker gets a new infohash with every new episode.
Sonarr has grab history for the first infohash only. For the next one it must
read the series from the torrent's name in the client, and a localized name
("Медленные лошади (Сезон 4)") does not match. The import stops until the user
assigns the series by hand, again after every update.

## Measured behaviour

Throwaway Sonarr 4.0.17.2952 and qBittorrent 5.2.1, 2026-12-16, with real
completed torrents and the `sonarr` category.

| Case | Result |
|---|---|
| Localized torrent name, good file names | `importBlocked`: "Series title mismatch" |
| The same torrent **renamed after** it was blocked | Stays blocked. Sonarr keeps its first reading |
| Name set **at add time**: `<Series> S04 1080p WEB-DL` | Files import, but the queue entry stays `importBlocked` ("One or more episodes expected in this release were not imported") because a season title promises the whole season |
| Name set at add time with the real range: `S04E01-E04` | Imports, the queue entry clears |
| Range title, files named `S02/E01.mkv` | Imports |
| Files named `01. Серия.mkv` | Blocked: the file name carries no episode token |
| Title `S01-S02`, files with `SxxEyy` | Files of both seasons import, queue entry stays blocked |
| An update that contains already imported files | Sonarr imports the same-quality files again (old file deleted, new one imported) |
| `ManualImport` command on files whose preview has a **permanent rejection** | Imports them anyway. The command does not apply rejections |
| Setting a torrent's name in qBittorrent | File paths do not change |

Consequences:

1. The name must be right **when the torrent is added**. A later rename is not a fix.
2. The episode range comes from the torrent's own file list, on every delivery.
   Nobody maintains it by hand, and no number is guessed from free text.
3. Normalization alone cannot fix file names without an episode token. That
   needs the import help of phase 5.
4. Phase 5 must check rejections itself before it sends `ManualImport`.

## Phases

Each phase is one pull request and is useful alone. Everything that changes a
delivery or an import is off by default, so existing topics do not change.

### Phase 1 — remember the series

- Migration `0022`: table `topic_sonarr_links`, one row per topic: instance,
  `series_id`, `tvdb_id`, canonical title, year, series type (numbering mode),
  original grabbed title and original download id. Deleted with the topic or
  the instance. A table, not `topics.extra`: `extra` is rewritten by several
  callers from values they read earlier.
- The poller asks for `includeSeries=true` and writes the link when it creates a
  topic, and for a Sonarr-created topic that has none when a new grab names it.
- A link never moves to another series or instance by itself. A grab that
  disagrees is logged and ignored.
- Backfill for older Sonarr-created topics from the original infohash in
  `extra.sonarr_infohash`, through `GET /api/v3/history?downloadId=`. Only when
  every grab names the same series, on the same instance.
- Revalidation: when the stored `series_id` is gone from Sonarr or has another
  `tvdb_id`, find the series by `tvdb_id` and update `series_id`.
- `GET /topics` returns the link; the topic's Sonarr badge shows the series.

### Phase 2 — readable title on delivery

- Pure package that builds
  `<canonical title> S04E01-E04 <evidence>-<group>` from the link, the delivered
  file list and the tracker title. Seasons and episodes come only from explicit
  tokens (`S04E01`, `S04/E01`, "Сезон: 4"). Anything else is reported as
  ambiguous and the original name is kept.
- Source, resolution, codec, HDR/DV, languages, voice, group and
  proper/repack/version markers are carried over. A dropped marker could turn a
  rejected release into an accepted one.
- With only-new-files, the range covers the selected files.
- Client capability "set the name at add time": qBittorrent (`rename` field) and
  Deluge (`name` option). Transmission has no name apart from the folder, so it
  is reported as unsupported.
- Before use, Sonarr's `GET /api/v3/parse` must resolve the title to the linked
  series. If it does not, or Sonarr is down, the original name is kept and the
  notification says why.
- Per-instance default and per-topic override, both off.
- Absolute-numbered and date-based series are reported as unsupported.

### Phase 3 — choose and preview

- Topic form: pick an instance and a series, correct it, or turn it off. Also
  for topics added by hand.
- Preview: tracker title, proposed title, target series, seasons and episodes,
  and what is uncertain.

### Phase 4 — report the real import

- After `download.completed`, read the result from Sonarr's history and queue
  for that download id. Events `import.completed` and `import.blocked` with
  Sonarr's reason. A title that was set is never reported as an import.
- Survives restarts, no duplicate events, bounded polling, metrics.

### Phase 5 — import help (separate opt-in)

- For a download that stays blocked: `GET /manualimport?downloadId=`, the linked
  series and validated episode ids, then the `ManualImport` command. This is
  also the recovery for downloads blocked before phase 2.
- Every rejection stops the file, except the ones that the explicit assignment
  answers. Files already imported are skipped. No mapping is guessed.
- Copy/hardlink settings stay Sonarr's (`importMode: auto`). Source data is
  never deleted.

## Testing

Unit tests per package, repo integration tests for SQL, and the lab above for
each phase that touches Sonarr or a client. The acceptance check is an episode
file in the right series and season, not a parser result.
