# Names for Sonarr do not support daily and anime numbering

| Field | Value |
|-------|-------|
| Criticality | Low |
| Complexity | Medium |
| Location | `backend/internal/sonarr/titles.go` (`proposeTitle`), `backend/internal/releasetitle/numbering.go` |
| Found during | Code review of artyomsv/marauder#288 (artyomsv/marauder#283) |
| Date | 2026-12-16 |

## Issue

`proposeTitle` answers `unsupported_numbering` for every series whose Sonarr type
is not `standard`. `releasetitle` reads only `SxxEyy` forms: no absolute episode
numbers (anime) and no air dates (daily).

## Risks

An update of such a topic keeps its localized name, so Sonarr can block the
import. The user sees the reason in the notification and in the preview.

## Suggested Solutions

1. Anime: read absolute numbers only when every video file has one at the same
   place, and let Sonarr's `/parse` confirm the absolute episode numbers. A bare
   number can also be a year, a resolution or a part, so nothing else is safe.
2. Daily: read `YYYY-MM-DD` and `YYYY.MM.DD` from the file names.

Measure both on a real Sonarr with a series of that type before building them.
