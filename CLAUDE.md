# CLAUDE.md

@docs/process.md

## Project Overview

traggo — tag-based time tracking. There are no tasks, only tagged time spans. It is
self-hosted and ships as a single binary or Docker image. This repo is a maintained
fork of the archived upstream `traggo/server` (GPL-3.0).

Stack: Go backend (`go 1.26.0`; module `github.com/philosowaffle/traggo`) serving a
schema-first GraphQL API via gqlgen (`schema.graphql`, `gqlgen.yml`, generated code in
`generated/`); GORM v1 with SQLite as the supported database (`data/traggo.db`); a
React 16 + TypeScript 3.7 + Material-UI v4 SPA in `ui/` built with Vite 6 and embedded
into the Go binary (`ui/serve.go`). The task runner is `make`; the UI uses Yarn 1 inside
`ui/`.

See `docs/` for full context: `README.md` indexes the docs; `process.md` (imported
above) covers conventions and workflow; `design.md` product scope and domain concepts;
`architecture.md` code structure, the GraphQL/codegen flow and the domain model;
`runbook.md` local setup, configuration, deployment and ops; `dev-setup.md` local
development; `configuration.md` the configuration reference; `install.md` running and
installing; `terminology.md` domain terms; `specs/` for feature specs; and `decisions/`
for ADRs (001–008 are retroactive).

## Project-Specific Notes

- **Clean clone needs prerequisites before Go compiles.** `generated/` (gqlgen) and
  `ui/build` (`//go:embed build` in `ui/serve.go:14`) are gitignored and absent in a
  fresh clone, so `go build ./...` and `go test ./...` fail until they exist. Run:

  ```sh
  make download-tools   # installs goimports into $(go env GOPATH)/bin (keep it on PATH) + go mod download
  make install          # go mod download + (cd ui && yarn)
  make generate         # go tool gqlgen + Apollo codegen (or make generate-go / make generate-js for one side)
  make build-js         # vite build -> ui/build
  make build-bin-local  # CGO_ENABLED=1 build -> build/traggo-server (runs build-js first)
  make test             # make test-go (go test --race -coverprofile=coverage.txt -covermode=atomic ./...) + make test-js
  ```

  Requires Go 1.26+ (`go.mod` declares `go 1.26.0`; CI uses Go 1.27.x), Node 20, Yarn
  1, and a C toolchain (CGO for SQLite). gqlgen is pinned as a Go tool in `go.mod` and
  run via `go tool gqlgen --verbose` (`make generate-go`), so it always matches the
  library version. There is **no working `make build`**: `Makefile` declares
  `.PHONY: build` with no recipe, so it is a silent no-op — use `make build-bin-local`.
  `make test-go` also fails until `ui/build` exists.
- **Generated files — never hand-edit.** `generated/gqlschema/` and
  `generated/gqlmodel/` come from gqlgen; `ui/src/gql/__generated__/` comes from the
  Apollo CLI. Both directories are gitignored. One schema (`schema.graphql`) feeds
  both codegens (`make generate-go` and `make generate-js`).
- **Adding a GraphQL field end to end:** edit `schema.graphql` → `make generate-go` →
  implement the resolver method on the owning domain package's resolver struct
  (`<domain>/*resolver.go`; root-level fields in `graphql/resolver.go`) → add/update
  the operation in `ui/src/gql/*.ts` → `make generate-js`. The UI cannot compile or
  type-check without `ui/src/gql/__generated__/`.
- **UI embedding and routing.** `ui/serve.go` embeds `ui/build` and registers a fixed
  asset list (`/`, `/index.html`, `/manifest.json`, `/assets/{resource}` with immutable
  caching, `/favicon.ico` and the four `favicon-*.png`); `serveFile` opens and reads
  each fixed file at startup and panics if one is missing (`index.html` is the Vite
  entry at `ui/index.html`; `manifest.json` and the favicons come from `ui/public/`).
  The SPA uses `HashRouter`, so there is no
  server-side history fallback; adding one is required if routing ever moves to
  `BrowserRouter`. UI dev mode: run Go on port 3030 (default) and `cd ui && yarn start`;
  the Vite dev server serves on port 5173 and proxies `/graphql` to
  `http://localhost:3030` (`ui/vite.config.ts`).
- **Yarn 1 only.** Use `yarn` (not npm) inside `ui/`; `ui/yarn.lock` is v1 format and
  `ui/.yarnrc` sets `--install.ignore-engines true`. The UI builds with Vite 6 (`vite
  build` → `ui/build`) and tests with Vitest (`vitest run`); TypeScript is strict.
- **Database.** SQLite (`TRAGGO_DATABASE_DIALECT=sqlite3`, default
  `data/traggo.db`) is the supported path. MySQL and Postgres dialects are imported in
  `database/database.go` but unverified: the statistics SQL is SQLite-specific
  (`julianday`) and every test runs on SQLite (`test.InMemoryDB`). Startup runs GORM
  `AutoMigrate(model.All()...)`; there are no versioned migrations — back up the DB
  before upgrading.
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
  (`auth/token`) and expired devices are rejected and deleted at auth time. Failed
  logins are throttled per username (`TRAGGO_LOGIN_MAX_ATTEMPTS`, default 10, within
  `TRAGGO_LOGIN_ATTEMPT_WINDOW`, default `15m`; `0` disables throttling). Tokens are
  accepted from the cookie, `Authorization: traggo <token>` header, or the `token`
  query/form value. The `logout` mutation revokes the current device and clears the
  cookie; admins can send `X-Traggo-Impersonate: <userID>`. New resolvers must scope
  queries by `auth.GetUser(ctx).ID`; `@hasRole` guards fields, and
  `currentUser`/`currentDevice` return null when anonymous.
- **Health and shutdown.** `GET`/`HEAD /healthz` returns `200` `ok` (other methods
  `405`); `health.Wrap` serves it ahead of the router and auth, outside `/graphql`.
  `./traggo healthcheck` checks `/healthz` on `TRAGGO_PORT` and exits 0 only on 200
  (used by the Docker `HEALTHCHECK`). The server shuts down gracefully on SIGINT or
  SIGTERM within `TRAGGO_SHUTDOWN_TIMEOUT` and applies the read/write/idle timeouts
  from config (`server/server.go`).
- **Lint and format.** Go: `make lint-go` (`go vet ./...` + `goimports -l`); UI:
  `make lint-js` (`yarn format:check` then `yarn lint:check`) and `make lint` runs
  both. `yarn lint` auto-fixes, so prefer `yarn lint:check` for checks. Prettier config
  is in `ui/.prettierrc` (4 spaces, 130 cols, single quotes). There is no
  golangci-lint config and `tslint` is deprecated.
- **Tests.** Go tests live beside the code (`*_test.go`), table-driven with testify;
  helpers and fakes live in `test/` and `test/fake/` (`test.InMemoryDB(t)`, builders on
  `test.Database` / `test.UserWithDatabase`). UI tests run on Vitest (`vitest run`
  with jsdom; `ui/vite.config.ts` includes `src/**/*.test.{ts,tsx}`); `make test-js`
  runs `CI=true yarn test`, and only `ui/src/utils/time.test.ts` exists today.
  `yarn test` runs once, not in watch mode.
- **Apollo cache is maintained manually.** Mutations patch the cache via
  `cache.readQuery`/`cache.writeQuery` (`ui/src/gql/utils.ts`,
  `ui/src/timespan/TimeSpan.tsx`), and `TimeSpans` is pinned with
  `@connection(key: "AllTimeSpans")` (`ui/src/gql/timeSpan.ts`). Keep these updates in
  sync when you change queries or shapes.
- **Release and CI.** Branch is `master`. `.github/workflows/build.yml` runs
  `make download-tools`, `make install`, `make generate`, `make build-js`, `make lint`,
  `make test` on every push and PR; `.github/workflows/pr-title.yml` enforces
  Conventional Commits PR titles. `.github/workflows/release.yml` releases on merge to
  `master` once `build` succeeds on the merged commit, when the Conventional Commits
  since the last tag call for one (breaking → minor on 0.x, `feat` → minor, `fix`/`perf`
  → patch); it also runs on `v*.*.*` tag pushes and manual `workflow_dispatch` with a
  version. It runs `make release` (goreleaser in `docker/Dockerfile.build`,
  goreleaser-cross), publishing the GitHub Release and images under
  `ghcr.io/philosowaffle/traggo`, and commits a git-cliff `CHANGELOG.md` (`cliff.toml`).
  Build, PR-title, CodeQL and Release have run successfully on the fork. Checksums
  remain disabled in `.goreleaser.yml`. `docker/Dockerfile.dev` uses Go 1.27 + Node 20.
