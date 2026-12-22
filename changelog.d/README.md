# Changelog fragments

Every pull request that changes shipped code adds **one new file in this directory**: what changed,
from a user's point of view. When a release is cut, `auto-release.yml` collects the files into a new
version section of `CHANGELOG.md` and into `frontend/src/lib/changelog/releases.json` (the app's
"What's new" dialog and changelog page), and deletes them.

Do not edit `CHANGELOG.md` or `releases.json` by hand: the release writes them.

One file per change, rather than one shared file, because two pull requests that add two different
files never conflict.

## Naming

```
changelog.d/<type>-<slug>.md
```

| Type | Use it for | Shown in the app |
|---|---|---|
| `added` | a new capability | yes |
| `changed` | different behaviour of something that existed | yes |
| `deprecated` | something that will go away | yes, under Changed |
| `removed` | something that went away | yes, under Changed |
| `fixed` | a defect a user could meet | yes |
| `security` | a security fix or hardening, a dependency update for a CVE | yes |
| `internal` | a change no user sees: refactoring, CI, tests | no, `CHANGELOG.md` only |
| `none` | nothing to say | nowhere |

`<slug>` starts with a letter or digit, then letters, digits, `.`, `_` or `-`. The branch name is the
easy unique choice.

## Format

A user-facing fragment (the first six types) starts with front matter:

```markdown
---
headline: Topics can be sorted by the date of the last update
refs: artyomsv/marauder#1
---
- The topic list has a new sort order. The choice is kept per browser.
```

| Key | Rule |
|---|---|
| `headline` | Required. One line, at most 100 bytes (a Cyrillic letter is 2). The outcome for a user, not the mechanism. The app shows only this line |
| `refs` | Optional. Comma-separated, each `owner/repo#N`. A bare `#N` is refused. Never a closing keyword |

Any other key is refused. The body (optional on these types) is Markdown bullets for `CHANGELOG.md`,
with no heading: the release writes every heading.

An `internal` fragment has no front matter, only a body. A `none` fragment may hold any text, and
produces nothing.

Anything in this directory that is neither this README nor a valid fragment is refused: a symlink, an
empty file, a stray file, a subdirectory.

## Writing one

By hand from the example above, or:

```bash
node tools/changelog/changelog.mjs new fixed 123-my-branch --headline "…" --refs artyomsv/marauder#123
node tools/changelog/changelog.mjs validate
```

## The check

The CI job `changelog` validates every fragment and, on a pull request, refuses a diff that changes
shipped code without ADDING a fragment. A renamed or edited one is not new. Changes that need none: `docs/`, `techdebt/`, `tools/`,
`site/`, `.github/` and other dot-directories, any `*.md`, tests and test helpers. The full list is
`UNCOUNTED` in `tools/changelog/changelog.mjs`.

Dependabot pull requests skip the check: a dependency update is announced only when a person adds a
`security-*` fragment for it.

## At release time

- A `feat`, `fix` or `perf` merge cuts a release, which takes every pending fragment. A fragment from a
  merge that cuts none (`chore`, `refactor`, …) waits for the next release.
- With no pending fragment at all, `CHANGELOG.md` gets the pull request title. The app shows nothing.
