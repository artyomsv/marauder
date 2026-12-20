# Rules for a build agent

These are the rules a change must meet so that its pull request is green in CI. The full
conventions are in `CLAUDE.md`, `CONTRIBUTING.md`, `.codespire` (the reviewer's rules) and the
area rules in `.codespire.d/`. Read the part of `CLAUDE.md` that covers the area you change.

You cannot run the build or the tests here: there is no Go toolchain. CI runs them
(`.github/workflows/ci.yml`). So write the tests with care; nobody will run them before CI does.

## 1. Tests

- Every change comes with tests. A bug fix comes with a test that fails without the fix. Find and
  update the existing tests whose expectation your change alters.
- Backend (`backend/`): CI runs `go vet`, `go test -race`, golangci-lint (`backend/.golangci.yml`:
  errcheck, gosec, bodyclose, rowserrcheck, sqlclosecheck, errorlint and more) and govulncheck.
  Check every error, close every response body and every `rows`.
- The repository tests in `backend/internal/db/repo/` pin the SQL text with pgxmock. A changed
  query changes their expectations. The real-database tests carry the `integration` build tag.
- Frontend (`frontend/`): CI runs `npm run typecheck`, `npm run test:coverage` and `npm run build`.
  Put `*.test.tsx` next to the component (Vitest, Testing Library, jsdom). A new UI text goes into
  both `frontend/src/i18n/en.ts` and `ru.ts`. A component file stays under 250 lines.
- Codecov fails the pull request when total coverage drops by more than 0.1%. Test the new code.
- Release scripts: change `.github/scripts/*.sh` only together with its `*_test.sh`.

## 2. Issues, pull requests, commits

- The pull request title follows Conventional Commits (`fix(scheduler): …`, `feat(ui): …`). The
  release reads it to pick the version.
- Name an issue or pull request as `owner/repo#N` (`artyomsv/marauder#123`), never a bare `#N`.
- Never put `close`, `closes`, `fix`, `fixes`, `resolve` or `resolves` before an issue number.
- Do not mention AI, an agent or a model as an author in commits or pull requests.

## 3. What you must not change

- The release-stamped version literals. Only `.github/scripts/bump-version-refs.sh` writes them:
  image tags in `deploy/docker-compose.yml`, the `${MARAUDER_VERSION:-X.Y.Z}` defaults in
  `deploy/docker-compose.ghcr.yml`, `MARAUDER_VERSION` in `deploy/.env.example`,
  `SITE.software.version` in `site/src/data/seo.ts`, the example output in
  `site/src/pages/install.astro`, and the release badge and latest-release marker in `README.md`.
- Host-published ports stay in 30000-49999 (this repository uses 34xxx).

## 4. Docs travel with the change

A structural change (a new backend package, migration, `MARAUDER_*` variable, REST endpoint,
registry capability, frontend page or store) updates the matching section of `CLAUDE.md` in the
same change.
