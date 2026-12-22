# Rules for a build agent

These rules keep a pull request green in CI. The full conventions are in `CLAUDE.md`,
`CONTRIBUTING.md`, `.codespire` and `.codespire.d/`. Read the part of `CLAUDE.md` for the area you
change. You cannot run the build or the Go tests here: CI runs them (`.github/workflows/ci.yml`).

## 1. Changelog fragment

- A change to shipped code (`backend/`, `frontend/`, `deploy/`) adds one NEW file,
  `changelog.d/<type>-<slug>.md`. The CI job `changelog` refuses a pull request without one.
- Types a user sees: `added`, `changed`, `deprecated`, `removed`, `fixed`, `security`. Format: front
  matter, then Markdown bullets with no heading:
  ```
  ---
  headline: What a user gets, in one line of at most 100 bytes
  refs: artyomsv/marauder#123
  ---
  - The details for CHANGELOG.md.
  ```
- `internal-<slug>.md` has only bullets, no front matter. `none-<slug>.md` has one line of any text:
  use it when a user would notice nothing.
- Check: `node tools/changelog/changelog.mjs validate`. All rules: `changelog.d/README.md`.
- Never edit `CHANGELOG.md` or `frontend/src/lib/changelog/releases.json`. The release writes them.

## 2. Tests

- Every change comes with tests; a bug fix with one that fails without the fix. Update the tests whose
  expectation your change alters.
- Backend: CI runs `go vet`, `go test -race` and golangci-lint (`backend/.golangci.yml`). Check every
  error, close every response body and every `rows`. The tests in `backend/internal/db/repo/` pin SQL
  text with pgxmock: a changed query changes them. Real-database tests carry the `integration` tag.
- Frontend: CI runs `npm run typecheck`, `npm run test:coverage` and `npm run build`. A test sits next
  to its component. New UI text goes into both `frontend/src/i18n/en.ts` and `ru.ts`.
- Codecov fails a pull request when total coverage drops by more than 0.1%.
- Change `.github/scripts/*.sh` only together with its `*_test.sh`.

## 3. Pull requests and commits

- The pull request title follows Conventional Commits (`fix(scheduler): …`). It decides the version.
- Write `owner/repo#N` (`artyomsv/marauder#123`), never a bare `#N`. Never put `close`, `fix`,
  `resolve` or a form of them before an issue number.
- Do not name AI, an agent or a model as an author.

## 4. Limits

- Never change a release-stamped version number. `.github/scripts/bump-version-refs.sh` owns them.
- Host-published ports stay in 30000-49999 (this repository uses 34xxx).
- A structural change (package, migration, `MARAUDER_*` variable, endpoint, registry capability, page
  or store) updates `CLAUDE.md` in the same change.
