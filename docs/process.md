# Development process

How we work on traggo. Repo-specific rules live in `CLAUDE.md` under
Project-Specific Notes and win where they differ. Conventions Bailey's other repos
follow but traggo has not adopted yet are marked **(target)**.

## Conventions

- **Languages:** Go (backend) and TypeScript (React SPA in `ui/`, built with Vite 6
  and tested with Vitest). **Task runner:** `make` at the repo root, with `yarn` inside
  `ui/`. `make ci` runs `setup` (`download-tools`, `install`, `generate-js`),
  `verify-generated`, `lint`, `test`, `build`; CI (`.github/workflows/build.yml`) runs
  `make ci` plus a separate `db-smoke` job for Postgres and MariaDB.
- **Branch:** `master` is the default branch. Work on a feature branch and open a PR.
- **Commits and PR titles:** Conventional Commits (`feat`, `fix`, `perf`, `docs`,
  `chore`, `ci`, `test`, `refactor`, `build`, `style`; `!` for breaking). The PR title
  is checked by `.github/workflows/pr-title.yml` (`action-semantic-pull-request`).
- **Merging:** squash only, with a type label and `Closes #N` when there is an issue —
  **(target)**. There is no PR template or label check yet; only
  `.github/ISSUE_TEMPLATE/*` exists.
- **Versioning and releases:** SemVer tags (`vMAJOR.MINOR.PATCH`) are the source of
  truth. Merging to `master` releases on its own once `build` passes on the merged
  commit, when the Conventional Commits since the last tag call for a release: a
  breaking change bumps minor while on 0.x, `feat` bumps minor, `fix` or `perf` bumps
  patch, and other types cut no release. `.github/workflows/release.yml` also runs on
  `v*.*.*` tag pushes and manual `workflow_dispatch` with a version, publishes the
  GitHub Release and images under `ghcr.io/philosowaffle/traggo` (goreleaser in
  `docker/Dockerfile.build`), and commits a git-cliff `CHANGELOG.md` (`cliff.toml`).
  Checksums are disabled in `.goreleaser.yml`. Tags `v0.9.0` through `v0.11.1` exist.
- **Linting:** Go uses `make lint-go` = `go vet ./...` plus a gating
  `go tool goimports -l` check (non-zero on unformatted files), and the UI uses
  Prettier + TSLint (`make lint-js`). `golangci-lint` is **(target)**; replacing
  deprecated TSLint/tslint-sonarts with ESLint is also **(target)**.

## Workflow

1. Work from an issue. For a non-trivial feature, write `docs/specs/NNN-short-title.md`
   first (NNN is the issue number; copy `docs/specs/000-template.md`). For Multica
   issues like `FOUND-98`, use `98`.
2. A significant technical choice gets an ADR: `docs/decisions/NNN-short-title.md`,
   numbered in sequence (copy `docs/decisions/000-template.md`). Amend or supersede an
   ADR rather than contradicting it silently. Significant choices traggo already made
   are recorded as retroactive ADRs (`docs/decisions/001-*.md` through `008-*.md`).
3. Before opening the PR, update the spec's status and notes to match what was built,
   and update `docs/architecture.md` and `docs/runbook.md` if they changed.
4. A PR is ready only when every check is green. CI (`build`, `pr-title`, CodeQL) runs
   and passes on the fork.

## Code layout

- Go packages live at the repo root: `auth` (+ `auth/rand`, `auth/token`), `config` (+
  `config/mode`), `dashboard` (+ `dashboard/convert`, `dashboard/entry`,
  `dashboard/dbrange`, `dashboard/util`), `database`, `device`, `graphql`, `health`,
  `logger`, `model`, `oidc`, `quickadd`, `server`, `setting`, `statistics`, `tag`, `time`, `timespan`,
  `user` (+ `user/password`), `test` (+ `test/fake`, `test/integration`) and
  `hack/datagen`; `main.go` wires them together. `health/` serves `/healthz` and backs
  the `healthcheck` subcommand; `server/` handles HTTP timeouts and SIGINT/SIGTERM
  graceful shutdown. See `docs/architecture.md` for the full package map.
- `ui/` holds the React SPA: `ui/src/{common,dashboard,devices,gql,login,provider,quickadd,setting,tag,timespan,user,utils}`; `ui/index.html` is the Vite entry, `ui/vite.config.ts` configures the Vite build (output `ui/build`), the dev-server proxy for `/graphql` and `/auth` and Vitest; `ui/serve.go` serves the embedded SPA (`ui/embed_ui.go` with `-tags ui`, `ui/embed_placeholder.go` otherwise).
- `generated/` (gqlgen) is committed and checked by `make verify-generated`; never
  hand-edit it (regenerate with `make generate-go` and commit). `ui/src/gql/__generated__/`
  (Apollo CLI) is gitignored; never hand-edit it (regenerate with `make generate-js`).
  `schema.graphql` is the single source for both.
- **Adding a GraphQL field:** update `schema.graphql`, run `make generate-go` and
  commit `generated/`, implement the resolver method on the owning domain package's
  resolver struct (`<domain>/*resolver.go`; root-level fields in
  `graphql/resolver.go`), add or update the operation in `ui/src/gql/*.ts`, then run
  `make generate-js`.
- **Adding a UI query/mutation:** put the `gql` operation in `ui/src/gql/`, regenerate,
  and keep manual Apollo cache updates (`cache.readQuery`/`cache.writeQuery`) in sync.

## Testing

- Unit tests live beside the code (`_test.go`); prefer table-driven tests, using
  testify. Helpers and fakes live in `test/` and `test/fake/`: `test.InMemoryDB(t)`
  opens in-memory SQLite and runs AutoMigrate; `test.Database` and
  `test.UserWithDatabase` provide builders.
- Each spec acceptance criterion has a test that checks it, named so the link is
  obvious (e.g. `TestParse...`).
- Go: `make test-go` runs `go test --race -coverprofile=coverage.txt -covermode=atomic ./...`.
  Plain `go test ./...` works on a clean clone because `generated/` is committed and
  the default build uses the placeholder UI; only a `-tags ui` build needs `ui/build`.
- UI: `make test-js` runs `CI=true yarn test`, which is `vitest run`; `ui/vite.config.ts`
  configures jsdom and `src/**/*.test.{ts,tsx}`. Only `ui/src/utils/time.test.ts`
  exists today (23 tests). `yarn test` runs once, not in watch mode; `make test-js`
  needs `ui/node_modules` and the gitignored `ui/src/gql/__generated__/`.
- Postgres/MySQL: `test/integration/smoke_test.go` is env-gated
  (`TRAGGO_TEST_POSTGRES_DSN` / `TRAGGO_TEST_MYSQL_DSN`) and runs fresh-database
  startup, admin login, and tag/timespan CRUD in CI's `db-smoke` job (Postgres 16 and
  MariaDB 11.4), but regular unit tests run on SQLite. There is no E2E browser suite;
  user journeys are covered manually by `docs/manual-tests/`. There is no
  migration-upgrade test.

## Manual test suite

- `docs/manual-tests/` holds the happy-path user-journey suite; the `/manual-testing`
  skill (`.claude/skills/manual-testing/SKILL.md`) runs cases and records results.
- **Developers:** when a change adds, alters, or removes a user journey or UI surface,
  update the suite in the same PR. A new journey gets a new case (next free ID) plus an
  index row and coverage-map entry with `never` / `not_run`. A changed journey gets its
  steps or expected outcome edited and its status reset to `not_run`. A removed journey
  gets its file and index row deleted, and its ID added to Retired IDs. Never reuse an ID.
- **Verification:** run the affected cases with the skill, commit the recorded results
  to the PR branch, and list the results in the verification comment. A `fail` blocks
  sign-off unless it is a known pre-existing failure noted in the PR.

## Known gaps

- Squash-only merges, type labels and `Closes #N` are not enforced (no PR template or
  label check).
- No `golangci-lint` config; `tslint` and `tslint-sonarts` are npm-deprecated; ESLint
  replacement is a target.
- `.goreleaser.yml` disables checksums; `docker-compose.yml` still has an obsolete
  top-level `version: "3.9"` key; Node/Yarn versions are unpinned.
- `.env.local` is not in `.gitignore` (do not put secrets there).
- `ui/serve.go` does not register `/apple-touch-icon.png` even though `ui/index.html`
  links it.
