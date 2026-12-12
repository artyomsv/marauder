# A renamed squash merge is missed when the GitHub API lags

| Field | Value |
|-------|-------|
| Criticality | Low |
| Complexity | Simple |
| Location | `.github/workflows/auto-release.yml` (`Find the merged pull request`) |
| Found during | Review of artyomsv/marauder#274 |
| Date | 2026-12-12 |

## Issue

The job asks GitHub which pull request a commit merged, five times over 40
seconds. If GitHub has no answer yet, it falls back to the number in the commit
subject. A maintainer who deletes `(#N)` from the squash subject removes that
fallback, and the run then passes as "no pull request".

A subject without `(#N)` also makes the job use the live pull request title,
which can be edited after the merge.

## Risks

A merged `fix` or `feat` gets no release and no failed run. Both conditions
must happen together. Recover with the manual start described in
`auto-release.yml`.

## Suggested Solutions

1. Keep `(#N)` in the squash subject.
2. Or add a scheduled run that looks for merged pull requests with no release.
