# CLAUDE.md

@docs/process.md

## Project Overview

traggo — tag-based time tracking. There are no tasks, only tagged time spans. It is
self-hosted and ships as a single binary or Docker image. This repo is a maintained
fork of the archived upstream `traggo/server` (GPL-3.0).

Stack: Go backend (`go 1.26.0`; module `github.com/philosowaffle/traggo`) serving a
schema-first GraphQL API via gqlgen (`schema.graphql`, `gqlgen.yml`, generated code in
`generated/`); GORM v1 with SQLite as the supported database (`data/traggo.db`);
a React 18 + TypeScript 5 + Material-UI v5 SPA in `ui/` built with Vite 6 and
tested with Vitest 5, embedded into the Go binary when built with the `ui` build tag
(`ui/serve.go`). The task runner is `make`; the UI uses Yarn 1 inside `ui/`.

See `docs/` for full context: `README.md` indexes the docs; `process.md` (imported
above) covers conventions and workflow; `design.md` product scope and domain concepts;
`architecture.md` code structure, the GraphQL/codegen flow and the domain model;
`runbook.md` local setup, configuration, deployment and ops; `dev-setup.md` local
development; `configuration.md` the configuration reference; `install.md` running and
installing; `terminology.md` domain terms; `manual-tests/` the manual user-journey
suite; `specs/` for feature specs; and `decisions/` for ADRs (001–008 are retroactive).

## Project-Specific Notes

- **Clean clone and build.** `generated/` (gqlgen) is committed and the default
  (non-`ui`) build embeds a placeholder page (`ui/embed_placeholder.go`), so
  `go build ./...` and `go test ./...` work in a fresh clone. A real UI build sets the
  `ui` tag (`ui/embed_ui.go`) and needs `ui/build` (`make build-js`); `make build` and
  release builds do that. Useful targets:

  ```sh
  make ci              # setup -> verify-generated -> lint -> test -> build (real UI embedded)
  make download-tools  # go mod download (gqlgen and goimports are pinned `tool`s in go.mod)
  make install         # go mod download + (cd ui && yarn)
  make generate        # go tool gqlgen + Apollo CLI codegen
  make generate-go     # go tool gqlgen --verbose; commit regenerated generated/ files
  make generate-js     # (cd ui && yarn generate) -> gitignored ui/src/gql/__generated__/
  make build-js        # (cd ui && yarn build) -> ui/build (Vite 6)
  make build           # build-js then build-go with the ui tag -> ./build/traggo-server
  make build-bin-local # alias for make build
  make build-go        # Go binary only (needs ui/build because TAGS includes ui)
  make test            # make test-go (go test --race -coverprofile=... ./...) + make test-js (Vitest)
  make lint            # lint-go (go vet + gating go tool goimports -l) + lint-js (prettier + tslint)
  ```

  Requires Go 1.26+ (`go.mod` declares `go 1.26.0`; CI uses Go 1.27.x), Node 20, Yarn
  1, and a C toolchain (CGO for SQLite). `make download-tools` does not install
  `goimports` globally: gqlgen v0.17.98 and `goimports` are Go `tool` dependencies run
  via `go tool`. `make build-bin-local` is no longer a separate recipe and there is no
  `make pre-build` target. `NODE_OPTIONS=--openssl-legacy-provider` is not needed with
  Vite (the release workflow still sets it harmlessly).
- **Generated files — never hand-edit.** `generated/gqlschema/` and
  `generated/gqlmodel/` are committed gqlgen output; regenerate with `make generate-go`
  and commit the result (`make verify-generated`, run by `make ci`, fails if stale).
  `ui/src/gql/__generated__/` is gitignored Apollo CLI output; regenerate with
  `make generate-js` after `make install`. One schema (`schema.graphql`) feeds both
  codegens; the UI cannot compile or type-check without `ui/src/gql/__generated__/`.
- **Adding a GraphQL field end to end:** edit `schema.graphql` → `make generate-go` and
  commit `generated/` → implement the resolver method on the owning domain package's
  resolver struct (`<domain>/*resolver.go`; root-level fields in
  `graphql/resolver.go`) → add/update the operation in `ui/src/gql/*.ts` →
  `make generate-js`.
- **UI embedding and routing.** `ui/embed_ui.go` (`//go:build ui`) embeds `ui/build`;
  `ui/embed_placeholder.go` (default) embeds `ui/placeholder/index.html`. `ui.Register`
  serves a fixed asset list: `/`, `/index.html`, `/assets/{resource}` (one-year immutable
  caching), and the `staticFiles` slice in `ui/serve.go` (`/manifest.json`,
  `/favicon.ico`, the `favicon-*.png` icons, `/maskable-icon-512x512.png`, and
  `/apple-touch-icon.png`). `serveFile` opens and reads fixed files at startup; it panics
  if a file is missing when the real UI is embedded, and returns 404 for missing files
  in the placeholder build. The SPA uses `HashRouter`, so there is no server-side history
  fallback; adding one is required if routing ever moves to `BrowserRouter`. UI dev
  mode: run Go on port 3030 (default) and `cd ui && yarn start`; the Vite dev server
  serves on port 5173 and proxies `/graphql` to `http://localhost:3030`
  (`ui/vite.config.ts`). `ui/index.html` is the entry point; `manifest.json` and the
  icons come from `ui/public/`.
- **Yarn 1 only.** Use `yarn` (not npm) inside `ui/`; `ui/yarn.lock` is v1 format and
  `ui/.yarnrc` sets `--install.ignore-engines true`. The UI builds with Vite 6 (`vite
  build` -> `ui/build`) and tests with Vitest 5 (`vitest run`); TypeScript 5 is strict.
- **Dialog actions and theme tokens.** Dialog actions use `DialogCancelButton` (outlined)
  and `DialogConfirmButton` (contained; pass `destructive` for deletes) from
  `ui/src/common/DialogButtons.tsx`. Theme tokens and component defaults live in
  `ui/src/provider/ThemeProvider.tsx`; put contrast and affordance fixes there rather
  than in per-component overrides.
- **Database.** SQLite (`TRAGGO_DATABASE_DIALECT=sqlite3`, default
  `data/traggo.db`) is the supported path and the only backend for statistics. MySQL
  and Postgres dialects are imported in `database/database.go`; fresh-database startup,
  admin login, and tag/timespan CRUD are smoke-tested in CI (`db-smoke` job, Postgres 16
  and MariaDB 11.4, `test/integration/smoke_test.go`), but statistics SQL is still
  SQLite-specific (`julianday`) and regular unit tests run on SQLite
  (`test.InMemoryDB`). MySQL requires MySQL ≥ 8.0 or MariaDB ≥ 10.11 (Oracle MySQL 8
  may hit error 1093 in `replaceTimeSpanTags`). Startup runs GORM `AutoMigrate(model.All()...)`
  and deletes legacy plaintext device tokens (length != 64); there are no versioned
  migrations — back up the DB before upgrading.
- **Configuration.** All settings are `TRAGGO_*` env vars loaded with `envconfig`;
  defaults are in `config/config.go` and documented in `.env.sample` (17 vars,
  including `TRAGGO_GRAPHQL_MAX_BODY_BYTES`, `TRAGGO_GRAPHQL_COMPLEXITY_LIMIT`,
  `TRAGGO_COOKIE_FORCE_SECURE`, `TRAGGO_LOGIN_MAX_ATTEMPTS`,
  `TRAGGO_LOGIN_ATTEMPT_WINDOW` and the HTTP server timeouts
  `TRAGGO_READ_HEADER_TIMEOUT`, `TRAGGO_READ_TIMEOUT`, `TRAGGO_WRITE_TIMEOUT`,
  `TRAGGO_IDLE_TIMEOUT`, `TRAGGO_SHUTDOWN_TIMEOUT`). Config files load in order
  `.env.development.local`, `.env.development`, `.env.local`, `.env`, then
  `~/.config/traggo/server.ini` and `/etc/traggo/server.ini`; existing process env wins
  over file values. `.env.development` is tracked and active in dev mode (debug logging
  + in-memory SQLite). `.env` and `.env.development.local` are gitignored, while
  `.env.local` is not in `.gitignore` today — never commit secrets. Agents must not read
  or write `.env`, `.env.local` or `.env.*.local`.
- **Auth and sessions.** Session cookie `traggo` (`Path=/`, `HttpOnly`,
  `SameSite=Lax`, `Secure` when the request is TLS, behind `X-Forwarded-Proto: https`,
  or `TRAGGO_COOKIE_FORCE_SECURE=true`). Device tokens are stored as SHA-256 hashes
  (`auth/token`) and expired devices are rejected and deleted at auth time (legacy
  non-64-character tokens are deleted at startup). Failed logins are throttled per
  username in memory (`TRAGGO_LOGIN_MAX_ATTEMPTS`, default 10, within
  `TRAGGO_LOGIN_ATTEMPT_WINDOW`, default `15m`; `0` disables throttling; per-process,
  resets on restart). Tokens are accepted from the `Authorization: traggo <token>`
  header, the `traggo` cookie, or the `token` query/form value. The `logout` mutation
  revokes the current device and clears the cookie; the older `removeCurrentDevice`
  mutation still exists. Admins can send `X-Traggo-Impersonate: <userID>`. New resolvers
  must scope queries by `auth.GetUser(ctx).ID` and, for profile-owned data
  (time spans, tag definitions, dashboards, quick-add sets), resolve
  `profile.Resolve(ctx, db)` from `X-Traggo-Profile` and filter by
  `profile_id IN (scope.IDs)` (missing header = oldest profile, `all` = every
  profile); writes that need one profile call `scope.RequireSingle()`. `@hasRole`
  guards fields, and `currentUser`/`currentDevice` return null when anonymous.
- **Health and shutdown.** `GET`/`HEAD /healthz` returns `200` `ok` (other methods
  `405`); `health.Wrap` serves it ahead of the router and auth, outside `/graphql`.
  `./traggo healthcheck` checks `/healthz` on `TRAGGO_PORT` and exits 0 only on 200
  (used by the Docker `HEALTHCHECK`). The server shuts down gracefully on SIGINT or
  SIGTERM within `TRAGGO_SHUTDOWN_TIMEOUT` and applies the read/write/idle timeouts
  from config (`server/server.go`).
- **Lint and format.** Go: `make lint-go` runs `go vet ./...` and fails if
  `go tool goimports -l` (over non-generated Go files) prints any file; UI:
  `make lint-js` (`yarn format:check` then `yarn lint:check`) and `make lint` runs
  both. `yarn lint` auto-fixes, so prefer `yarn lint:check` for checks. Prettier config
  is in `ui/.prettierrc` (4 spaces, 130 cols, single quotes). There is no
  golangci-lint config and `tslint` is deprecated.
- **Tests.** Go tests live beside the code (`*_test.go`), table-driven with testify;
  helpers and fakes live in `test/` and `test/fake/` (`test.InMemoryDB(t)`, builders on
  `test.Database` / `test.UserWithDatabase`). UI tests run on Vitest (`vitest run`
  with jsdom; `ui/vite.config.ts` includes `src/**/*.test.{ts,tsx}`); `make test-js`
  runs `CI=true yarn test`, and only `ui/src/utils/time.test.ts` exists today (23
  tests). `yarn test` runs once, not in watch mode. `make test-go` works without
  `ui/build` (placeholder build); `make test-js` needs `ui/node_modules` and
  `ui/src/gql/__generated__/`. Postgres/MySQL smoke tests are env-gated
  (`TRAGGO_TEST_POSTGRES_DSN` / `TRAGGO_TEST_MYSQL_DSN`, `go test -race -v -run TestSmoke ./test/integration/`)
  and run in CI's `db-smoke` job; no tests cover migration upgrades.
- **Apollo cache is maintained manually.** Mutations patch the cache via
  `cache.readQuery`/`cache.writeQuery` (`ui/src/gql/utils.ts`,
  `ui/src/timespan/TimeSpan.tsx`), and `TimeSpans` is pinned with
  `@connection(key: "AllTimeSpans")` (`ui/src/gql/timeSpan.ts`). Keep these updates in
  sync when you change queries or shapes.
- **Release and CI.** Branch is `master`. `.github/workflows/build.yml` runs `make ci`
  on every push and PR plus a `db-smoke` job (Postgres 16 and MariaDB 11.4);
  `.github/workflows/pr-title.yml` enforces Conventional Commits PR titles.
  `.github/workflows/release.yml` releases on merge to `master` once `build` succeeds
  on the merged commit, when the Conventional Commits since the last tag call for one
  (breaking → minor on 0.x, `feat` → minor, `fix`/`perf` → patch); it also runs on
  `v*.*.*` tag pushes and manual `workflow_dispatch` with a version. It runs
  `make release` (goreleaser in `docker/Dockerfile.build`, goreleaser-cross),
  publishing the GitHub Release and images under `ghcr.io/philosowaffle/traggo`, and
  commits a git-cliff `CHANGELOG.md` (`cliff.toml`). Tags `v0.9.0` through `v0.11.1`
  exist. Build, PR-title, CodeQL and Release have run successfully on the fork.
  Checksums remain disabled in `.goreleaser.yml`. `docker/Dockerfile.dev` uses
  `golang:1.26-bookworm` + Node 20 and runs `make setup build`; local Docker builds
  are unverified in this environment.
