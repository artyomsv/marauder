# A CI-skip token in a merge message silently skips the release

| Field | Value |
|-------|-------|
| Criticality | Low |
| Complexity | Simple |
| Location | `.github/workflows/auto-release.yml` (`on: push`) |
| Found during | Review of artyomsv/marauder#274 |
| Date | 2026-12-12 |

## Issue

`auto-release.yml` runs on push to master. GitHub starts no push workflow when
the pushed commit's message holds a CI-skip token such as `[skip ci]`. 
Since 2026-12-12 the repository's squash message is the pull request title with
a blank body (`squash_merge_commit_title=PR_TITLE`,
`squash_merge_commit_message=BLANK`), so a token in a branch commit no longer
reaches master. A token still does when it is in the pull request title, when
someone types it while merging, or when the last commit of a rebase merge holds
it.

## Risks

A merged `fix` or `feat` gets no tag and no release, and no failed run shows it.

## Recovery

```bash
gh workflow run auto-release.yml --ref master -f sha=<full merge commit SHA>
```

A pull request that already has a release is skipped, so a repeat is harmless.

## Suggested Solutions

1. Add a scheduled run that looks for merged pull requests with no release.
2. Or fail the pull request check when the title holds a CI-skip token, and
   allow only squash merges.
