# Development process

How we work on traggo. Repo-specific rules live in `CLAUDE.md` under
Project-Specific Notes and win where they differ. Conventions Bailey's other repos
follow but traggo has not adopted yet are marked **(target)**.

## Conventions

- **Languages:** Go (backend) and TypeScript (React SPA in `ui/`, built with Vite 6
  and tested with Vitest). **Task runner:** `make` at the repo root, with `yarn` inside
  `ui/`. There is no `make ci` today; CI runs `make download-tools`, `make install`,
  `make generate`, `make build-js`, `make lint`, `make test`
  (`.github/workflows/build.yml`).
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
  Checksums are disabled in `.goreleaser.yml`.
- **Linting:** today Go uses `go vet ./...` + `goimports -l`, and the UI uses Prettier
  + TSLint. `golangci-lint` is **(target)**; replacing deprecated TSLint/tslint-sonarts
  with ESLint is also **(target)**.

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
  `logger`, `model`, `server`, `setting`, `statistics`, `tag`, `time`, `timespan`,
  `user` (+ `user/password`), `test` (+ `test/fake`) and `hack/datagen`; `main.go`
  wires them together. `health/` serves `/healthz` and backs the `healthcheck`
  subcommand; `server/` handles HTTP timeouts and SIGINT/SIGTERM graceful shutdown.
  See `docs/architecture.md` for the full package map.
- `ui/` holds the React SPA: `ui/src/{common,dashboard,devices,gql,login,provider,setting,tag,timespan,user,utils}`; `ui/vite.config.ts` configures the Vite build (output `ui/build`), the dev-server proxy for `/graphql` and Vitest; `ui/serve.go` embeds the built SPA.
- Generated code is gitignored and must not be hand-edited: `generated/` (gqlgen,
  `make generate-go`) and `ui/src/gql/__generated__/` (Apollo codegen,
  `make generate-js`). `schema.graphql` is the single source for both.
- **Adding a GraphQL field:** update `schema.graphql`, run `make generate-go`,
  implement the resolver method on the owning domain package's resolver struct
  (`<domain>/*resolver.go`; root-level fields in `graphql/resolver.go`), add or update
  the operation in `ui/src/gql/*.ts`, then run `make generate-js`.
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
  `generated/` and `ui/build` must exist first (see `CLAUDE.md`).
- UI: `make test-js` runs `CI=true yarn test`, which is `vitest run`; `ui/vite.config.ts`
  configures jsdom and `src/**/*.test.{ts,tsx}`. Only `ui/src/utils/time.test.ts`
  exists today. `yarn test` runs once, not in watch mode.
- There is no integration/E2E suite. No test covers MySQL/Postgres or migration
  upgrades; every test runs on SQLite.

## Known gaps

- Squash-only merges, type labels and `Closes #N` are not enforced (no PR template or
  label check).
- No `golangci-lint` config; `tslint` and `tslint-sonarts` are npm-deprecated.
- No `make ci` target and no working `make build` target (`Makefile` declares
  `.PHONY: build` with no recipe, so it is a silent no-op); see `docs/runbook.md` for
  the real targets.
- `.goreleaser.yml` disables checksums.
- `.env.sample` documents only `sqlite3`; MySQL/Postgres dialects are imported but
  unverified (see `docs/configuration.md`).
