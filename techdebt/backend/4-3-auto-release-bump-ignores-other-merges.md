# An auto-release can hold a merge its version does not count

| Field | Value |
|-------|-------|
| Criticality | Low |
| Complexity | Moderate |
| Location | `.github/workflows/auto-release.yml` (`Determine bump and next version`) |
| Found during | Review of artyomsv/marauder#274 |
| Date | 2026-12-12 |

## Issue

The job releases the tip of master but takes the bump level from one pull
request. When a second pull request merges before the job reads master, its code
is in the first release too. The previous trigger also released the tip.

## Risks

A patch release can hold a feature or a breaking change. The second merge's own
run then cuts the correct version right after it, so the wrong label is
short-lived.

## Suggested Solutions

1. Take the highest bump level of all squash subjects since the latest tag.
2. With that in place, skip a merge whose commit is already in a release tag,
   and carry its issue numbers into that tag so reporters are still notified.
