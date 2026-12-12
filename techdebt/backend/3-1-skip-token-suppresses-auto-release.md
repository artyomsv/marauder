# A CI-skip token in a squash message silently skips the release

| Field | Value |
|-------|-------|
| Criticality | Medium |
| Complexity | Trivial |
| Location | `.github/workflows/auto-release.yml` (`on: push`) |
| Found during | Review of artyomsv/marauder#274 |
| Date | 2026-12-12 |

## Issue

`auto-release.yml` runs on push to master. GitHub starts no push workflow when
the pushed commit's message holds a CI-skip token such as `[skip ci]`. The
repository's squash message setting is `COMMIT_MESSAGES`, so a token in any
commit of the branch, even inside prose, reaches the squash commit.

## Risks

A merged `fix` or `feat` gets no tag and no release, and no failed run shows it.

## Recovery

```bash
gh workflow run auto-release.yml --ref master -f sha=<full merge commit SHA>
```

A pull request that already has a release is skipped, so a repeat is harmless.

## Suggested Solutions

1. Set the repository's squash message to the pull request title with a blank
   body (`squash_merge_commit_title=PR_TITLE`,
   `squash_merge_commit_message=BLANK`). Only a token in the title could then
   skip the run. This is a repository setting, not code.
2. Or add a scheduled run that looks for merged pull requests with no release.
