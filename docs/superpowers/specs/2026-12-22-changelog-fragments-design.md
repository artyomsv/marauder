# Changelog fragments, a "What's new" dialog and a changelog page: design

Date: 2026-12-22. Issue: artyomsv/marauder#300. Status: approved in conversation, built.

## Intent

Parallel pull requests conflict on `## [Unreleased]`, and nothing checks that an entry exists. A user
who upgrades learns what changed only on GitHub. The sibling repositories solved both; Marauder should
work the same way.

## Goals

- One new file per pull request; CI refuses shipped code without one.
- A release turns the pending files into a `CHANGELOG.md` section and into data the app reads.
- After an upgrade each user sees once what changed since the version they last saw.
- `AGENTS.md` gives a build agent the rules that keep a pull request green.

## Non-goals and anti-goals

- No backfill: the page starts with the first release cut with this and links to GitHub for the rest.
- No translation of headlines. The frame around them is translated.
- A new user must never get the history in a dialog.
- The gate and the release must never disagree on what a valid fragment is: one file owns the format.

## Approaches

| | Trade-off |
|---|---|
| **Node tool from artyomsv/code-spire (chosen)** | Already writes the JSON the app needs, already tested, and stukans/monorepo uses Node too. Departs from the issue text, which asked for `release-helpers.sh` |
| Shell script from artyomsv/quil | Follows the issue text, but writes a line file for a Go binary; the JSON output would be new shell code |

Dropped from the code-spire tool: `check-release` and `section`. Here one job writes the changelog,
commits and tags in one atomic push, so there is no hand-pushed tag to check.

## Decisions

| Question | Decision |
|---|---|
| A version-bumping merge with no fragment | The pull request title goes into `CHANGELOG.md`, not into the app. Refusing would strand a merged fix |
| An invalid fragment on master | The release stops before it pushes anything. Fix it, then run `auto-release.yml` by hand |
| `site/` | Does not count: it deploys on its own |
| `deploy/` | Counts: users run those files |
| Dependabot | Skips the gate, not the validation |
| `[Unreleased]` | Gone. New sections go below the `<!-- changelog:releases -->` line |

## The app

- Data: `releases.json`, bundled and loaded as its own chunk. The newest release in it is "the running
  version": it changes exactly when a new release is deployed, and it cannot be a dev build string.
- Marker: `users.changelog_seen_version` (migration `0028`). NULL = never recorded. It only moves
  forward, compared as numbers in SQL. `GET`/`PUT /auth/me/changelog-seen`. Its own endpoint rather than
  a field of `/auth/me`, because the app keeps that answer in localStorage and does not read it again.
- Dialog: decided once per page load. No marker: record the newest, show nothing. Newer releases with
  entries: show them. Got it, Esc, the close icon and "All changes" record the newest; a click outside
  does nothing, so a stray click cannot spend the one showing. A failed read shows nothing and writes
  nothing. A failed write is silent; the dialog comes back on the next load.
- Page `/changelog`: opening it records the newest release as seen.
