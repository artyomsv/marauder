# The major-version signal is read from the editable PR body

| Field | Value |
|-------|-------|
| Criticality | Low |
| Complexity | Simple |
| Location | `.github/workflows/auto-release.yml` (`Determine bump and next version`) |
| Found during | Review of artyomsv/marauder#274 |
| Date | 2026-12-12 |

## Issue

`bump-level` takes the title from the squash commit, which cannot change after
the merge. It takes a `BREAKING CHANGE:` line from the live pull request body,
because the squash message is the pull request title alone and holds no body.

## Risks

An edit to the body between the merge and the release run, normally seconds
apart, can add or remove a major bump. A `!` in the title is not affected.

## Suggested Solutions

1. Accept only the `!` title form as the breaking signal, and fail the pull
   request check when the body has the marker and the title has no `!`.
2. Or set the squash message to the pull request body and read the marker from
   the commit. This conflicts with the blank body that keeps CI-skip tokens out,
   see `4-2-skip-token-suppresses-auto-release.md`.
