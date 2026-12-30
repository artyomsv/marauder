# The same LostFilm series can be added twice, with and without a query

| Field | Value |
|-------|-------|
| Criticality | Low |
| Complexity | Simple |
| Location | `backend/internal/plugins/trackers/lostfilm/lostfilm.go` (`Parse`), `backend/internal/topics/create.go` |
| Found during | Review of artyomsv/marauder#309 |
| Date | 2026-12-31 |

## Issue

A topic is unique per `(user_id, url)`, and `Parse` stores the URL as the user
gave it. `/series/<slug>`, `/series/<slug>/seasons` and `/series/<slug>?ref=sq`
are one series, but they become separate topics.

## Risks

The scheduler checks each topic on its own, so it can send the same episodes to
the download client once per topic.

## Suggested Solutions

1. Store `https://<canonical domain>/series/<slug>` for every new LostFilm topic.
   Existing rows need a migration that also handles duplicates, or the new form
   does not match them.
