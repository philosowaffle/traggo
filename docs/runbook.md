# Runbook

Operational guide for running, developing, building, releasing and troubleshooting traggo.

Related docs: [design.md](./design.md) for product scope and domain concepts, [architecture.md](./architecture.md) for the package map, API, persistence and auth internals, [configuration.md](./configuration.md) and [dev-setup.md](./dev-setup.md) for the user-facing configuration and setup pages, [install.md](./install.md) for deployment, [terminology.md](./terminology.md) for domain terms, [process.md](./process.md) for contributor conventions, [decisions/](./decisions/) for retroactive ADRs, and [CLAUDE.md](../CLAUDE.md) for agent-specific rules.

> Verification status (2026-12-24): re-checked on `master` at `3af0046` (v0.11.1) with Go 1.26.12, Node 20.19.2, Yarn 1.22.22, gcc 14.2 on Linux amd64: `go test -cover ./...` (all packages pass), `govulncheck ./...` (No vulnerabilities found), `(cd ui && yarn install --frozen-lockfile)`, `(cd ui && yarn generate)` (42 files), `(cd ui && yarn build)` (Vite 6.4.3, real UI into `ui/build`), `(cd ui && CI=true yarn test)` (Vitest 3.2.7, 23 tests), and `yarn audit` were run. `make ci` end-to-end, the Postgres/MariaDB smoke path and Docker builds/compose/release were not run in this docs-only verification environment; CI runs `make ci` and `db-smoke`. Docker commands are documented from the repository files and GitHub Actions results; local Docker execution is marked unverified.

## Prerequisites

- **Go 1.26+** — `go.mod` declares `go 1.26.0`; CI uses Go `1.27.x` (`.github/workflows/build.yml` and `release.yml`).
- **Node.js 20** — the version CI uses. There is no `.nvmrc`, `engines` or `packageManager` pin.
- **Yarn 1** — `ui/yarn.lock` is a Yarn v1 lockfile and the Makefile invokes `yarn` directly. Yarn is not bundled with Node 20; install it with `npm install -g yarn@1.22.22` (or another Yarn 1 install). Do not use npm or Yarn Berry. `ui/.yarnrc` sets `--install.ignore-engines true` because the Apollo CLI's `@apollo/federation` pins an old Node engine range.
- **A C toolchain (`gcc`) with static libc support** — the SQLite driver uses CGO, `make build` sets `CGO_ENABLED=1` and links with `-linkmode external -extldflags "-static"`.
- **`make`** and **`git`**.
- **Docker** — optional; only needed for `docker-compose.yml`, `make release` and `make release-snapshot`. Docker daemon access is also required by the goreleaser targets.

`goimports` and gqlgen are pinned Go `tool` dependencies in `go.mod` and run via `go tool`; there is no global `goimports` install or `$(go env GOPATH)/bin` requirement.

## Local Setup

### From a clean clone

A clean clone can compile and test the Go backend directly: `generated/` (gqlgen) is committed, and the default (non-`ui`) build embeds the placeholder UI (`ui/embed_placeholder.go`), so `go build ./...` and `go test ./...` work without code generation or a UI build. For the full setup, lint, tests and a binary with the real UI embedded, run:

```sh
git clone https://github.com/philosowaffle/traggo.git
cd traggo

make ci
```

`make ci` runs, in order: `make setup` (`download-tools`, `install`, `generate-js`), `verify-generated`, `lint`, `test`, `build`. To run the steps by hand:

```sh
make download-tools
make install
make generate
make build-js
make lint
make test
make build
```

What each step does:

1. `make download-tools` runs `go mod download`. gqlgen v0.17.98 and `goimports` are pinned in the `go.mod` `tool` block and are run via `go tool gqlgen` / `go tool goimports`; they are not installed as standalone binaries.
2. `make install` runs `go mod download` and `(cd ui && yarn)`. Peer-dependency warnings from the old React/Apollo/MUI packages are expected; installation succeeds (about 11 seconds in the verification environment). `ui/.yarnrc` ignores engine mismatches from the Apollo CLI.
3. `make generate` runs `go tool gqlgen --verbose` (regenerating the committed `generated/gqlschema/generated.go` and `generated/gqlmodel/generated.go`) then `(cd ui && yarn generate)` (Apollo CLI codegen), writing 42 files into the gitignored `ui/src/gql/__generated__/`. `make generate-js` runs only the UI codegen (requires `make install`); `make verify-generated` reruns gqlgen and fails if `generated/` is dirty (commit regenerated Go code after changing `schema.graphql`).
4. `make build-js` runs `(cd ui && yarn build)` (Vite 6.4.3, `vite build`) and produces `ui/build` (hashed files under `ui/build/assets/`, `index.html`, `manifest.json`, favicons). `ui/build` is gitignored and is required only by the `-tags ui` embed (`ui/embed_ui.go`), which `make build` and release builds use. `NODE_OPTIONS=--openssl-legacy-provider` is **not** needed with Vite (the release workflow still sets it as a harmless legacy setting).

After those commands, `go build ./...` and `go test ./...` compile and pass (they also work without `make generate`/`make build-js` by using the placeholder UI and committed Go generated code). Skipping `ui/src/gql/__generated__/` makes the UI type-check/build fail with missing `../gql/__generated__/*` imports; skipping `ui/build` fails only the `ui`-tag build (`make build`) or `go build -tags ui`.

### Run locally (development mode)

```sh
go run .
```

Open <http://localhost:3030>. In dev mode (the default when built without the Makefile ldflags), config files are read from the current working directory, so the tracked `.env.development` is loaded automatically: it enables debug logging and in-memory SQLite (`file::memory:?mode=memory&cache=shared`). Data is therefore lost when the process exits. On first start with an empty database the server creates `admin` / `admin` (from `TRAGGO_DEFAULT_USER_NAME` / `TRAGGO_DEFAULT_USER_PASS`). `go run .` serves the placeholder page; use the Vite dev server below for UI development, or `make build` for a binary with the real UI embedded.

To keep the dev config but persist to a file, override the connection with an environment variable (process env beats `.env` files):

```sh
TRAGGO_DATABASE_CONNECTION=data/traggo.db go run .
```

### Run a production-style local binary

```sh
make build
TRAGGO_DATABASE_CONNECTION=data/traggo.db ./build/traggo-server
```

`make build` depends on `build-js` and then runs `build-go`: `CGO_ENABLED=1 go build -a -ldflags '${LD_FLAGS}' -tags 'netgo osusergo sqlite_omit_load_extension ui' -o ./build/traggo-server`. `make build-bin-local` is an alias for `make build`; `make build-go` compiles only the Go binary (it still expects `ui/build` because `TAGS` includes `ui`). The static link flags (`-extldflags "-static"`) do not work on macOS (README note).

In prod mode (`BuildMode=prod`), `.env*` files are searched next to the **executable** (here `./build/`), not the repository root, so repository `.env.development` is not loaded; pass `TRAGGO_*` environment variables or put a config file next to the binary. The default SQLite path `data/traggo.db` is relative to the working directory where you start the process.

The binary also provides the Docker-style health probe:

```sh
TRAGGO_PORT=3030 ./build/traggo-server healthcheck
```

It exits `0` when `GET http://127.0.0.1:<TRAGGO_PORT>/healthz` returns `200`, and exits `1` with a message on stderr otherwise.

### Frontend dev server

Run the Go backend on port 3030 in one terminal and the Vite dev server in another:

```sh
go run .
cd ui && yarn start
```

`yarn start` runs `vite`; it serves the UI on the Vite default port **5173** and proxies `/graphql` and `/auth` to `http://localhost:3030` (`ui/vite.config.ts`). Open <http://localhost:5173>. The HTML entry is `ui/index.html`; run `make generate-js` first so `ui/src/gql/__generated__/` exists.

### Database options

- **SQLite (supported default):** `TRAGGO_DATABASE_DIALECT=sqlite3`, default `TRAGGO_DATABASE_CONNECTION=data/traggo.db`. The connection value can be a file path or a SQLite DSN (`.env.development` uses `file::memory:?mode=memory&cache=shared`). The parent directory is created automatically for SQLite. SQLite is forced to one connection with `PRAGMA foreign_keys = ON`.
- **Profiles on upgrade:** no manual step is needed. Existing rows are attached to a `Default` profile; the first startup after upgrading may take longer on large databases while the backfill runs. Back up the database as usual before upgrading.
- **PostgreSQL / MySQL / MariaDB:** `postgres` and `mysql` are accepted dialect values with DSN connection strings (examples are in `.env.sample`: Postgres `host=127.0.0.1 port=5432 user=traggo password=traggo dbname=traggo sslmode=disable`; MySQL `traggo:traggo@tcp(127.0.0.1:3306)/traggo?charset=utf8mb4&parseTime=true&loc=UTC`). Fresh-database startup, admin login, and tag/timespan CRUD are covered by the env-gated smoke test (`test/integration/smoke_test.go`) and the CI `db-smoke` job (`postgres:16` and `mariadb:11.4`). Limitations: statistics queries remain SQLite-only (`julianday`/CTEs in `statistics/summary.go`, ADR 002), the regular unit tests run on SQLite, the MySQL driver requires MySQL ≥ 8.0 or MariaDB ≥ 10.11, and Oracle MySQL 8 may still hit error 1093 in `replaceTimeSpanTags` (CI targets MariaDB 11.4). Use SQLite for the full feature set; Postgres/MySQL are smoke-tested for startup and core tag/timespan CRUD.
- **In-memory (development):** the tracked `.env.development` sets `file::memory:?mode=memory&cache=shared`.

### Sample data

```sh
go run ./hack/datagen -from now/d -to now
```

`hack/datagen` is a standalone seeder (not wired into the Makefile). It creates a SQLite file named `data.db` in the current directory with an `admin` / `admin` user, its `Default` profile, tag definitions and random time spans between `-from` and `-to` (defaults `now/y` and `now`). Run the app against it with `TRAGGO_DATABASE_CONNECTION=data.db go run .`. Delete `data.db` to reset; rerunning against an existing `data.db` fails on the unique admin username (the create panics). `*.db` and `data/` are now in `.gitignore`.

### What is currently broken or unverified

- Docker daemon was unavailable in the verification environment: `docker/Dockerfile.dev`, `docker compose up --build` and local `make release-snapshot` were not run here. The dev image uses `golang:1.26-bookworm` with Node 20 and runs `make setup build`; treat local Docker builds as unverified until run on a Docker host.
- `docker-compose.yml` still has the obsolete top-level `version: "3.9"` key.

## Configuration

Configuration is loaded by `config.Get` (`config/config.go`) via `envconfig` with prefix `TRAGGO_` and struct-tag defaults, layered over dotenv files loaded by `godotenv`. The user-facing duplicate of this reference is [configuration.md](./configuration.md); keep both in sync and update `.env.sample`.

### Environment variables

| Variable | Default | Description |
| --- | --- | --- |
| `TRAGGO_PORT` | `3030` | HTTP listen port. |
| `TRAGGO_LOG_LEVEL` | `info` | Log verbosity parsed by `zerolog.ParseLevel`: `trace`, `debug`, `info`, `warn`, `error`, `fatal`, `panic`, `disabled` or `nolevel` (numeric levels are also accepted). `.env.sample` documents the common `debug`–`panic` set. Invalid values fail startup. |
| `TRAGGO_DEFAULT_USER_NAME` | `admin` | Admin username created only when the users table is empty. |
| `TRAGGO_DEFAULT_USER_PASS` | `admin` | Password for that seeded admin (bcrypt-hashed on creation). Change it before the first start in production. |
| `TRAGGO_PASS_STRENGTH` | `10` | bcrypt cost used when hashing new passwords. |
| `TRAGGO_DATABASE_DIALECT` | `sqlite3` | Database dialect: `sqlite3` (supported default), `postgres`, or `mysql`. Postgres and MySQL/MariaDB startup plus tag/timespan CRUD are smoke-tested in CI; statistics remain SQLite-only; MySQL requires MySQL ≥ 8.0 or MariaDB ≥ 10.11. |
| `TRAGGO_DATABASE_CONNECTION` | `data/traggo.db` | SQLite file path or SQLite/Postgres/MySQL DSN. Parent directory is created automatically for SQLite. |
| `TRAGGO_GRAPHQL_MAX_BODY_BYTES` | `262144` | Maximum GraphQL request body size in bytes (256 KiB). Larger requests get HTTP 413 with error code `REQUEST_BODY_TOO_LARGE`. Must be greater than `0`; invalid values exit at startup. |
| `TRAGGO_GRAPHQL_COMPLEXITY_LIMIT` | `500` | Fixed GraphQL query complexity limit; each requested field (including aliases) adds to it. `0` disables the limit. Must be `0` or greater. |
| `TRAGGO_COOKIE_FORCE_SECURE` | `false` | Force the `Secure` flag on the session cookie even when the request is not HTTPS (e.g. TLS terminates at a proxy that does not set `X-Forwarded-Proto`). |
| `TRAGGO_LOGIN_MAX_ATTEMPTS` | `10` | Maximum failed login attempts per username within `TRAGGO_LOGIN_ATTEMPT_WINDOW`. `0` disables throttling. Must be `0` or greater. |
| `TRAGGO_LOGIN_ATTEMPT_WINDOW` | `15m` | Fixed window for failed-login throttling (Go duration string). Must be greater than `0`. |
| `TRAGGO_READ_HEADER_TIMEOUT` | `5s` | HTTP server header read timeout (Go duration string). Must be greater than `0`. |
| `TRAGGO_READ_TIMEOUT` | `30s` | HTTP server full-request read timeout. Must be greater than `0`. |
| `TRAGGO_WRITE_TIMEOUT` | `60s` | HTTP server response write timeout. Must be greater than `0`. |
| `TRAGGO_IDLE_TIMEOUT` | `120s` | HTTP keep-alive idle timeout. Must be greater than `0`. |
| `TRAGGO_SHUTDOWN_TIMEOUT` | `5s` | Graceful-shutdown drain timeout on SIGINT/SIGTERM. Must be greater than `0`; keep it below the container stop grace period (`docker stop` defaults to 10s). |
| `TRAGGO_OIDC_ISSUER` | _(empty, disabled)_ | Optional OIDC issuer URL; enables OIDC single sign-on when set. Discovery is lazy, so Traggo starts even if the provider is down. See [oidc.md](./oidc.md). |
| `TRAGGO_OIDC_CLIENT_ID` | _(empty)_ | OIDC client id. Required when `TRAGGO_OIDC_ISSUER` is set. |
| `TRAGGO_OIDC_CLIENT_SECRET` | _(empty)_ | OIDC client secret (confidential client). Masked as `***` in debug config logs. |
| `TRAGGO_OIDC_REDIRECT_URL` | _(empty)_ | Absolute http(s) callback URL, e.g. `https://traggo.example.com/auth/oidc/callback`. Required with issuer; its path is registered as the callback route. |
| `TRAGGO_OIDC_SCOPES` | `openid,profile,email` | Comma separated scopes; must contain `openid`. |
| `TRAGGO_OIDC_USERNAME_CLAIM` | `preferred_username` | ID token claim matched against the Traggo user name. |
| `TRAGGO_OIDC_ADMIN_CLAIM` | _(empty)_ | Optional admin claim; set together with `TRAGGO_OIDC_ADMIN_VALUE` or leave both empty. |
| `TRAGGO_OIDC_ADMIN_VALUE` | _(empty)_ | Admin claim value; the admin flag is synced on every OIDC login when configured. |
| `TRAGGO_OIDC_AUTO_REGISTER` | `false` | Create missing users on first OIDC login. |
| `TRAGGO_OIDC_DISABLE_PASSWORD_LOGIN` | `false` | Reject password login and hide the form; requires `TRAGGO_OIDC_ISSUER`. |

Additional GraphQL limit: the gqlgen parser token limit is fixed at `10000` in `graphql/handler.go` and is not configurable.

`.env.sample` documents all 27 variables with the same defaults and the `sqlite3`, `postgres` and `mysql` dialect values with DSN examples. Validation: parse errors (including invalid log level or duration syntax), `TRAGGO_GRAPHQL_MAX_BODY_BYTES <= 0`, `TRAGGO_GRAPHQL_COMPLEXITY_LIMIT < 0`, `TRAGGO_LOGIN_MAX_ATTEMPTS < 0`, `TRAGGO_LOGIN_ATTEMPT_WINDOW <= 0`, any of the five server/shutdown timeouts `<= 0`, or an invalid OIDC configuration (`invalid oidc config: ...`) produce fatal config errors and the process exits with code 1. Durations use Go duration syntax (`5s`, `15m`, `1m30s`).

### Configuration files and precedence

`godotenv` loads files in this order:

1. `.env.development.local`
2. `.env.development`
3. `.env.local`
4. `.env`
5. `~/.config/traggo/server.ini`
6. `/etc/traggo/server.ini`

Files 1–4 are resolved relative to the current working directory in dev mode, or relative to the executable's directory in prod mode (`BuildMode=prod`; the Makefile ldflags set this). The two `.ini` paths contain dotenv-style `KEY=VALUE` lines despite the `.ini` name.

Existing process environment variables win over file values. Because `godotenv.Load` does not overwrite existing variables, earlier files in the list also take precedence over later files. `.env.development` and `.env.sample` are tracked and non-secret; `.env` and `.env.development.local` are gitignored. `.env.local` is **not** currently gitignored — do not put secrets in a file you might commit.

## Build, codegen and common tasks

The task runner is `make`; inside `ui/`, scripts run through Yarn 1.

| Command | What it does |
| --- | --- |
| `make setup` | `download-tools` + `install` + `generate-js`. |
| `make ci` | `setup` → `verify-generated` → `lint` → `test` → `build`. |
| `make download-tools` | `go mod download`. gqlgen v0.17.98 and `goimports` come from the `tool` directive in `go.mod`. |
| `make install` | `make install-go` (`go mod download`) + `make install-js` (`cd ui && yarn`). |
| `make generate-go` | `go tool gqlgen --verbose` — regenerates the committed `generated/gqlschema/generated.go` and `generated/gqlmodel/generated.go` from `schema.graphql`. |
| `make verify-generated` | Runs `generate-go` and fails if `generated/` is dirty; commit regenerated files after schema changes. |
| `make generate-js` | `(cd ui && yarn generate)` — runs Apollo CLI codegen from `schema.graphql` into gitignored `ui/src/gql/__generated__/` (42 files). |
| `make generate` | Runs `generate-go` then `generate-js`. |
| `make build-js` | `(cd ui && yarn build)` — runs Vite and builds the SPA into `ui/build`. No `NODE_OPTIONS` needed. |
| `make build-go` | `CGO_ENABLED=1 go build -a -ldflags '${LD_FLAGS}' -tags '${TAGS}' -o ./build/traggo-server`; requires `ui/build` because `TAGS` includes `ui`. |
| `make build` | `build-js` then `build-go`; produces the local binary with the real UI embedded. |
| `make build-bin-local` | Alias for `make build`. |
| `make test` | `make test-go` + `make test-js`. |
| `make test-go` | `go test --race -coverprofile=coverage.txt -covermode=atomic ./...` (writes gitignored `coverage.txt`). |
| `make test-js` | `(cd ui && CI=true yarn test)` → `vitest run`. |
| `make lint` | `make lint-go` + `make lint-js`. |
| `make lint-go` | `go vet ./...` and a gating `go tool goimports -l` check over non-generated Go files. |
| `make lint-js` | `(cd ui && yarn format:check)` then `(cd ui && yarn lint:check)`. |
| `make format` | `make format-go` (`go tool goimports -w`) + `make format-js` (`cd ui && yarn format`). |
| `make license-dir` | Creates `build/license/`. |
| `make release` | Builds `docker/Dockerfile.build` (goreleaser-cross) and runs goreleaser in Docker; mounts `RELEASE_NOTES` and passes `--release-notes=/release-notes.md` when `RELEASE_NOTES=<path>` is set. See [Releases](#releases). |
| `make release-snapshot` | Same Docker goreleaser toolchain with `--clean --snapshot` for a local dry run. Unverified locally (needs Docker). |
| `make release-preflight` | Builds `docker/Dockerfile.build` (goreleaser-cross), runs `goreleaser build --snapshot --clean`, asserts with `go version -m` that all four binaries carry the `ui` tag, and runs `.github/scripts/ui-smoke.sh` on the linux-amd64 binary to check the served page content. Needs Docker, no registry login or publish side effects. See [Releases](#releases). |

### Build details

- **Tags:** `netgo osusergo sqlite_omit_load_extension ui` (`Makefile` `TAGS`, space-separated because the Makefile passes it through a shell). `.goreleaser.yml` uses comma-separated `flags: ['-tags=netgo,osusergo,sqlite_omit_load_extension,ui']` on all four builds: GoReleaser invokes `go build` directly without a shell, so the earlier quoted string `-tags="netgo osusergo sqlite_omit_load_extension ui"` reached Go as one unknown tag, `ui` (and the other tags) were never set, and published images served the "Traggo UI is not embedded" placeholder (GH #59).
- **Link flags:** `-s -w -linkmode external -extldflags "-static"` plus `-X main.BuildDate=... -X main.BuildMode=prod -X main.BuildCommit=... -X main.BuildVersion=...`.
- **CGO:** `CGO_ENABLED=1` is required for `mattn/go-sqlite3`.
- **Version:** `VERSION=$(shell git describe --tags --abbrev=0 | cut -c 2-)`. Tags `v0.9.0`, `v0.10.0`, `v0.11.0` and `v0.11.1` exist, so a build from current `master` reports the latest reachable tag (`0.11.1`) even when `master` is ahead of that tag; it does not include commit distance. Build metadata is exposed by the GraphQL `version { name commit buildDate }` query.
- **Generated files:** `generated/gqlschema/` and `generated/gqlmodel/` are committed; `ui/src/gql/__generated__/` is gitignored. Never edit either by hand; rerun `make generate-go` (and commit `generated/`) or `make generate-js` after changing `schema.graphql` or `ui/src/gql/*.ts`. See [architecture.md](./architecture.md#adding-a-field-end-to-end) for the schema → resolver → UI workflow.
- **UI build and embedding:** the default (non-`ui`) Go build embeds `ui/placeholder/index.html`, so `go build ./...` and `go test ./...` work without `ui/build`. `make build` and release builds use `-tags ui`, which embeds `ui/build` (`ui/embed_ui.go`) and fails with `pattern build: no matching files found` if `ui/build` is absent. Vite writes hashed assets under `ui/build/assets/`; `ui/serve.go` serves `/`, `/index.html`, `/assets/{resource}` (one-year immutable cache), and the fixed files listed in its `staticFiles` slice (`/manifest.json`, `/favicon.ico`, the favicon PNGs, `/maskable-icon-512x512.png`, and `/apple-touch-icon.png`). There is no `/static/...`, `/service-worker.js`, `/asset-manifest.json`, or SPA history fallback route. `make build` rebuilds the UI every time via `build-js`; to compile Go repeatedly with the real UI without rebuilding, run the `go build` command directly with `-tags ui` after `ui/build` exists.

## Tests

- **Go:** `make test-go` runs `go test --race -coverprofile=coverage.txt -covermode=atomic ./...`; plain `go test ./...` also works on a clean clone once `go mod download` has run, because `generated/` is committed and the default build uses the placeholder UI. Unit tests sit beside the code (`*_test.go` in each package) and use `testify`. Shared helpers live under `test/`: `test.InMemoryDB(t)` opens an in-memory SQLite DB and runs migrations, `test.Database` / `test.UserWithDatabase` build fixtures, `test/fake` supplies auth contexts, and `test.NewLogger` captures zerolog output.
- **UI:** `make test-js` runs `(cd ui && CI=true yarn test)` → `vitest run` (Vitest 3 with `jsdom` environment, globals enabled, `src/**/*.test.{ts,tsx}`). Needs `make install` and generated `ui/src/gql/__generated__/` (`make generate-js`). Only `ui/src/utils/time.test.ts` exists today (23 tests). `CI=true` is harmless; `vitest run` is non-watch by default.
- **Postgres/MySQL smoke test:** an env-gated integration smoke test covers fresh-database startup, admin login, and tag/timespan CRUD against Postgres and MySQL/MariaDB. It is skipped unless the DSN variables are set:

  ```sh
  TRAGGO_TEST_POSTGRES_DSN='host=127.0.0.1 port=5432 user=traggo password=traggo dbname=traggo sslmode=disable' \
  TRAGGO_TEST_MYSQL_DSN='traggo:traggo@tcp(127.0.0.1:3306)/traggo?charset=utf8mb4&parseTime=true&loc=UTC' \
  go test -race -v -run TestSmoke ./test/integration/
  ```

  Each test resets its target database before running. See [dev-setup.md](./dev-setup.md) for the matching local Docker containers; CI runs this via the `db-smoke` job.
- No test covers migration upgrades or embedded-UI serving; regular unit tests run on SQLite only.

## Lint and format

- **Go:** `make lint-go` runs `go vet ./...` and fails if `go tool goimports -l` reports any file outside `generated/` and `ui/node_modules/`. `make format-go` rewrites formatting with `go tool goimports -w`.
- **UI:** Prettier 1.19.1 (`ui/.prettierrc`: 4-space indent, width 130, single quotes, no bracket spacing) and TSLint 5.20.1 + `tslint-sonarts`. `make lint-js` runs `yarn format:check` and `yarn lint:check`; `make format-js` runs `yarn format` (writes files). `cd ui && yarn lint` also auto-fixes (`tslint --fix --project .`), while `yarn lint:check` is read-only.
- **Known gaps:** there is no `.golangci.yml`/golangci-lint and no `.eslintrc`; TSLint is deprecated. Adoption of golangci-lint is a **(target)** convention (see [process.md](./process.md)).

## Docker

### Release image

The published image namespace is the fork's GitHub Container Registry:

```sh
docker run -p 3030:3030 -v ./traggodata:/opt/traggo/data ghcr.io/philosowaffle/traggo:latest
```

Image tags produced by `.goreleaser.yml`: `ghcr.io/philosowaffle/traggo:latest`, `ghcr.io/philosowaffle/traggo:<version>`, and per-arch tags `amd64-latest` / `amd64-<version>`, `arm64-latest` / `arm64-<version>`, `armv7-latest` / `armv7-<version>` (multi-arch manifests for `latest` and `<version>`). Tags `v0.9.0` through `v0.11.1` exist on the fork.

Runtime image (`docker/Dockerfile`, used by goreleaser after building the binary in `.goreleaser.yml`):

- `FROM alpine:3.22 AS certs` installs `ca-certificates`, then the runtime stage is `FROM scratch`, with `LABEL org.opencontainers.image.source=https://github.com/philosowaffle/traggo`, `WORKDIR /opt/traggo`, `COPY --from=certs /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/`, `COPY traggo /opt/traggo`, `EXPOSE 3030`, `ENTRYPOINT ["./traggo"]`.
- `HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 CMD ["/opt/traggo/traggo", "healthcheck"]` — uses the binary's own `healthcheck` subcommand, so no shell or curl is needed.
- The UI is already embedded in the `traggo` binary (built with the `ui` tag). There is no shell, no package manager, no curl/wget and no `USER` (runs as root); a CA certificate bundle for outgoing TLS (OIDC) is present at `/etc/ssl/certs/ca-certificates.crt`, and there is no `VOLUME`.

### Dev image / Docker Compose

`docker-compose.yml` builds `docker/Dockerfile.dev` and runs it with `TRAGGO_DEFAULT_USER_NAME=admin`, `TRAGGO_DEFAULT_USER_PASS=admin`, `TRAGGO_LOG_LEVEL=debug`, port `3030:3030`, and volume `.traggodata:/opt/traggo/data`.

`docker/Dockerfile.dev` is a multi-stage build: `FROM golang:1.26-bookworm` with NodeSource Node 20 and global Yarn, running `make setup build`, then copying the binary into a `scratch` runtime with the same `HEALTHCHECK` as the release image. It matches the `go.mod` Go version and CI Node major, but Docker was unavailable in the verification environment so this path was not executed. The compose file still contains the obsolete top-level `version: "3.9"` key; `.traggodata/` is now in `.gitignore`.

## Deployment and data

### Run options

- **Docker:** run the GHCR image with a persistent volume mounted at `/opt/traggo/data`; pass `TRAGGO_*` environment variables. Because the image is `scratch`, startup/stop behavior and health checks depend on the binary itself (`healthcheck` subcommand and SIGINT/SIGTERM shutdown). Tags `v0.9.0` through `v0.11.1` exist; see [install.md](./install.md) for the current install guide and first-login steps.
- **Binary:** release archives are named `traggo_<version>_<os>_<arch>` (`.tar.gz`, `.zip` on Windows) and contain the statically linked `traggo` binary plus `LICENSE`, `README.md` and `.env.sample`; Windows uses `traggo.exe`. Targets are linux amd64, linux armv7 (`armhf`), linux arm64 and windows amd64. There is no install script, systemd unit or distro package in the repository. Run `./traggo` with `TRAGGO_*` env vars or config files next to the executable (prod mode).
- **Local binary:** `make build` outputs `./build/traggo-server` (see [Local Setup](#local-setup)).

### Data, volumes and backup

- The default SQLite file is `data/traggo.db` relative to the process working directory; missing parent directories are created automatically with mode `0777`.
- In the scratch image `WORKDIR` is `/opt/traggo`, so the effective default database path is `/opt/traggo/data/traggo.db`. Mount a host directory or named volume at `/opt/traggo/data`; the README example uses `-v ./traggodata:/opt/traggo/data` and compose mounts `.traggodata:/opt/traggo/data`.
- **Backup:** there is no built-in backup tooling. For SQLite, back up the database file together with the volume:
  - Stop the process first (send SIGINT/SIGTERM; see shutdown notes) and copy `traggo.db`, or
  - Use SQLite's online backup: `sqlite3 /opt/traggo/data/traggo.db ".backup '/backup/traggo-$(date +%F).db'"` (a `sqlite3` CLI is not included in the scratch image; run it from the host against the mounted file).
  - With Docker, copy the file out of the mounted volume or container (`docker cp`), and back up the whole data volume directory.
- **Upgrades:** back up the SQLite database before upgrading. There are no versioned migrations; every startup runs GORM `AutoMigrate(model.All()...)`, which only adds missing tables/columns/indexes and provides no rollback, version tracking or downgrade path. Test upgrades against a copy of the data first. **Device-token migration:** versions before the SHA-256 token change stored raw tokens; on startup `migrateDeviceTokens` deletes any device row whose token length is not 64 and logs a warning, so after upgrading from such a version all users must log in again. **Custom quick-add (FOUND-189):** adds the `quick_add_tag_sets` and `quick_add_tag_set_tags` tables via `AutoMigrate`; no existing data is modified.

### Health checks, shutdown and logs

- **Health endpoint:** `GET` or `HEAD /healthz` returns `200` with `Content-Type: text/plain; charset=utf-8` and body `ok\n` (`HEAD` has no body); other methods return `405` with `Allow: GET, HEAD`. It is wrapped in front of the authenticated router (`health.Wrap(router)`) and does not touch config, DB or auth. `/readyz`, `/metrics` and other dedicated endpoints do not exist (`/readyz` returns 404). The check is static — it does not verify the database connection.
- **Version check (no auth required):** `curl -fsS -X POST -H 'Content-Type: application/json' -d '{"query":"{ version { name commit buildDate } }"}' http://localhost:3030/graphql`.
- **Docker healthcheck:** both Dockerfiles run `/opt/traggo/traggo healthcheck`; the subcommand reads the same config, GETs `http://127.0.0.1:<TRAGGO_PORT>/healthz` with a 3-second timeout, prints nothing on success, and exits 1 with a stderr message on failure. It works on `scratch` because it runs the binary itself.
- **Playground:** a `GET /graphql` request with `Accept: text/html` and without `application/json` serves the gqlgen Playground; otherwise `/graphql` handles GraphQL GET/POST.
- **Graceful shutdown:** the server traps both `SIGINT` and `SIGTERM`, waits for in-flight requests up to `TRAGGO_SHUTDOWN_TIMEOUT` (default `5s`), and logs `Shutting down signal=... timeout=...`. If the drain times out it logs a warning, force-closes remaining connections and exits 0. Keep `TRAGGO_SHUTDOWN_TIMEOUT` below the container stop grace period (`docker stop` defaults to 10s). HTTP server timeouts are configurable via `TRAGGO_READ_HEADER_TIMEOUT` (5s), `TRAGGO_READ_TIMEOUT` (30s), `TRAGGO_WRITE_TIMEOUT` (60s) and `TRAGGO_IDLE_TIMEOUT` (120s).
- **Logging:** zerolog console output to stdout at `TRAGGO_LOG_LEVEL`. Startup logs version, commit, build date and build mode. At `debug`, SQL statements are logged (with `[]byte` values redacted as `<binary>`) and GraphQL queries are logged with `pass` values redacted and long queries truncated. There is no log rotation in the binary; use the container runtime or a service manager.
- **Auth/session notes:** device tokens are stored as SHA-256 hashes (`auth/token`, `devices.token` holds the 64-char hex digest); the raw token is only returned at login or device creation. Tokens are accepted via `Authorization: Bearer <token>` (recommended), legacy `Authorization: traggo <token>`, the `traggo` cookie, or a `token` query/form value. The cookie sets `Path=/`, `HttpOnly`, `SameSite=Lax`, and `Secure` when `TRAGGO_COOKIE_FORCE_SECURE=true`, the request is TLS, or `X-Forwarded-Proto: https`. Device types (`model/device.go`): `ShortExpiry` 1h, `LongExpiry` 30d, `NoExpiry` 1y cookie (never expires by inactivity). Devices used as API tokens may also set an absolute `ExpiresAt` (`createDevice(..., expiresInDays)`); a device is expired when its absolute expiry has passed or its inactivity expiry has elapsed. Expiry is enforced per request (an expired device is deleted and its matching cookie cleared) and a background cleanup sweep deletes expired devices every 10 minutes. Users can revoke their own sessions on the Devices page; the UI sends an expired session back to login with a notice and refetches settings after re-login. Failed logins are throttled per username by an in-memory fixed-window limiter (`TRAGGO_LOGIN_MAX_ATTEMPTS` default 10 per `TRAGGO_LOGIN_ATTEMPT_WINDOW` default 15m; `0` attempts disables throttling; a successful login resets that username's counter; the limiter is per-process and resets on restart). There is a `logout` GraphQL mutation (`logout: Boolean!`) that deletes the current device and clears the cookie; the UI's Logout calls it. The older `removeCurrentDevice` mutation still exists. Admin devices may send `X-Traggo-Impersonate: <userID>`. Default admin credentials are only applied when the users table is empty; changing the env vars later does not change an existing user.
- **GraphQL limits:** requests over `TRAGGO_GRAPHQL_MAX_BODY_BYTES` get HTTP 413 (`REQUEST_BODY_TOO_LARGE`); queries over `TRAGGO_GRAPHQL_COMPLEXITY_LIMIT` are rejected; the parser token limit is fixed at 10000.

## Releases

### How releases work today

Release automation is implemented in `.github/workflows/release.yml` (workflow name `Release`):

- **Release on merge:** when `build` completes successfully for a push to `master` (same-repo head), Release runs. `.github/scripts/release-baseline.sh` finds the baseline commit that added `release.yml`; `.github/scripts/next-version.sh` scans Conventional Commits since the last SemVer tag:
  - breaking change (`type!:` or `BREAKING CHANGE:` footer) → minor while on `0.x` (major once `>=1.0`),
  - `feat` → minor,
  - `fix` / `perf` → patch,
  - no qualifying commits → no release. The first release is `v0.9.0`.
- **Tag push / manual:** pushing a `v*.*.*` tag releases that tag; Actions → Release → Run workflow with a version tags `master` and releases it. A concurrency group serializes release runs, and tags pushed with `GITHUB_TOKEN` do not start a second workflow run.
- **Release job:** checks out the tag, runs `make download-tools`, `make install`, `make generate`, `make build-js` (still passing `NODE_OPTIONS=--openssl-legacy-provider`, harmless with Vite), then runs `make release-preflight` before any registry login or publish. The preflight builds a GoReleaser snapshot, asserts via `go version -m` that all four binaries carry the `ui` tag, then runs the linux-amd64 binary and checks `/` plus its referenced `assets/index-*.js` bundle for the real page (`id="root"`, `<title>Traggo</title>`), failing on the `Traggo UI is not embedded` placeholder (`/healthz` and a `200` on `/` pass with the placeholder too). Only then does it log in to `ghcr.io` via `docker/login-action@v4` with `GITHUB_TOKEN`, generate release notes with `git-cliff` using `cliff.toml`, and run `make release RELEASE_NOTES=<file>`. The workflow job has `contents: write` (GitHub Release) and `packages: write` (GHCR).
- **Changelog job:** a separate job checks out `master`, regenerates `CHANGELOG.md` with `git-cliff` over the range from the baseline to `HEAD`, and commits/pushes `chore: update CHANGELOG.md for <version>` as `github-actions[bot]`.
- **Goreleaser:** `make release` builds `docker/Dockerfile.build` (`ghcr.io/goreleaser/goreleaser-cross:v1.27.0`) and runs `goreleaser release --skip=validate --clean` in Docker with the repo mounted, host Docker socket access, and optionally a read-only `RELEASE_NOTES` mount. `.goreleaser.yml` (config `version: 2`) builds linux amd64/armv7/arm64 and windows amd64 binaries with the `ui` tag, archives (`traggo_<version>_<os>_<arch>`, zip for Windows), and buildx Docker images/manifests pushed to `ghcr.io/philosowaffle/traggo:*`. The GitHub release is created under `philosowaffle/traggo`. Checksums are disabled (`checksum.disable: true`); release notes are generated by git-cliff (`cliff.toml`) and passed to goreleaser via `RELEASE_NOTES`.
- **`make release-snapshot`** runs the same Docker goreleaser toolchain with `--clean --snapshot` for a local dry run (requires Docker daemon, Docker socket and `GITHUB_TOKEN`; not run in this verification environment).
- **Verifying the GoReleaser UI locally (GH #59):** run `make install && make generate-js && make build-js` so `ui/build` exists, then `make release-preflight` (needs Docker). With a host GoReleaser and no Docker, run `goreleaser build --snapshot --clean --id linux-amd64` (only linux-amd64 is runnable on the host without cross toolchains) followed by `bash .github/scripts/ui-smoke.sh dist/linux-amd64_linux_amd64_v1/traggo`; `go version -m` on the binary should show `build -tags=netgo,osusergo,sqlite_omit_load_extension,ui`. The same smoke script runs in `build.yml` against the Makefile-built `build/traggo-server`.
- **Current state:** tags `v0.9.0`, `v0.10.0`, `v0.11.0` and `v0.11.1` exist on the fork; Release workflow runs have completed successfully. `make VERSION` derives from the latest reachable tag (`0.11.1` on current `master`), not commit distance.
- **Adopted vs target conventions:** release-on-merge, Conventional Commits PR title enforcement (`pr-title.yml`), and git-cliff changelog generation are implemented. Squash-only merges with type labels and golangci-lint remain **(target)** conventions; see [process.md](./process.md).

## CI

Three repository workflows exist in `.github/workflows/` plus GitHub's dynamic CodeQL and Dependabot workflows:

- **`build.yml` (`build`)** — triggers on every `push` and `pull_request`; `permissions: contents: read`. It has two jobs:
  - `build` on `ubuntu-latest`: `actions/checkout@v5` (`fetch-depth: 0`) → `actions/setup-go@v6` (`go-version: 1.27.x`) → `actions/setup-node@v6` (`node-version: '20'`) → `make ci` (which runs `setup`, `verify-generated`, `lint`, `test`, `build`), then a `UI smoke (Makefile build)` step runs `bash .github/scripts/ui-smoke.sh build/traggo-server` to catch embedded-UI regressions in the Makefile path. It sets no `NODE_OPTIONS` and has no release steps; CI does not run GoReleaser (that gate is `make release-preflight` in `release.yml`).
  - `db-smoke` on `ubuntu-latest` with a `fail-fast: false` matrix of `postgres:16` and `mariadb:11.4` services (health-checked); steps are `actions/checkout@v5`, `actions/setup-go@v6` (1.27.x), `go mod download`, `make generate-go`, and `go test -race -v -run TestSmoke ./test/integration/` with `TRAGGO_TEST_POSTGRES_DSN` / `TRAGGO_TEST_MYSQL_DSN` selected per matrix entry.
  Recent push and pull-request runs completed successfully (observed 2026-12-24 via the GitHub Actions API).
- **`pr-title.yml` (`pr-title`)** — triggers on `pull_request` `opened`, `edited`, `synchronize`, `reopened`; runs `amannn/action-semantic-pull-request` (v6.1.4). Allowed types: `feat`, `fix`, `perf`, `docs`, `chore`, `ci`, `test`, `refactor`, `build`, `style`; scopes are optional. PR titles must be Conventional Commits (e.g. `docs: add operational runbook`).
- **`release.yml` (`Release`)** — see [Releases](#releases); triggered by a successful `build` run on `master`, `v*.*.*` tag push, or manual dispatch. `prepare` has `contents: write`, `release` has `contents: write` + `packages: write`, `changelog` has `contents: write`.
- **Known limitations:** `make lint-go`'s `go tool goimports -l` check is gating, and CI Go is `1.27.x` while `go.mod` declares `1.26.0` and `docker/Dockerfile.dev` uses `golang:1.26-bookworm`. The repository has no PR template, CODEOWNERS or Dependabot config file; there are three issue templates (`bug_report.md`, `feature_request.md`, `questions.md`) and `FUNDING.yml`. `CONTRIBUTING.md` and `CHANGELOG.md` exist at the repo root.

## Troubleshooting

| Symptom | Cause / fix |
| --- | --- |
| `ui/serve.go:...: pattern build: no matching files found` when running `go build -tags ui` or `make build` | `ui/build` is missing (gitignored). Run `make build-js` first. Plain `go build ./...` and `go test ./...` use the placeholder UI and do not need `ui/build`. |
| `cannot find package ".../generated/..."` or missing `generated/` | `generated/` is committed; restore it with `git checkout -- generated/` or regenerate with `make generate-go` (and commit the result). `make verify-generated` checks freshness. |
| UI build/type-check fails with `Could not resolve "../gql/__generated__/..."` | Run `make generate-js` (after `make install`) to generate `ui/src/gql/__generated__/` from `schema.graphql`. |
| `yarn: command not found` | Yarn 1 is not bundled with Node 20. Install it (`npm install -g yarn@1.22.22`) or provide a Yarn 1 binary on `PATH`. |
| `yarn install` fails on package `engines` checks | `ui/.yarnrc` sets `--install.ignore-engines true` for the Apollo CLI's old Node engine range; ensure Yarn 1 is reading it (use Yarn, not npm). |
| `error:0308010C:digital envelope routines::unsupported` / `ERR_OSSL_EVP_UNSUPPORTED` | Legacy CRA/webpack issue; the current Vite build does not need `NODE_OPTIONS`. If you copied an older instruction, drop `NODE_OPTIONS=--openssl-legacy-provider`. (`release.yml` still sets it for `make build-js`; harmless.) |
| `go: go.mod requires go >= 1.26.0` or `unknown command: go tool gqlgen` | Use Go 1.26+ (CI uses 1.27.x). |
| `gqlgen: command not found` | gqlgen is not installed globally; run `make generate-go` (`go tool gqlgen`) after `go mod download`/`make download-tools`. |
| `goimports: command not found` during lint | `goimports` is a pinned Go tool in `go.mod`; run `make lint-go` with Go 1.26+ after `go mod download` (no global install is needed). |
| Local data disappears after restart | Dev mode loads `.env.development`, which selects in-memory SQLite. Set `TRAGGO_DATABASE_CONNECTION=data/traggo.db` (env overrides files). |
| Changing `TRAGGO_DEFAULT_USER_NAME`/`PASS` has no effect | The default admin is only seeded when the users table is empty. Manage users in the UI/admin API, or reset the database during local development. |
| `make lint-go` reports files that need formatting | `go tool goimports -l` is gating; run `make format-go` and re-run lint. |
| `make install` prints peer-dependency warnings | Expected with the old React/Apollo/MUI packages; installation still succeeds. |
| `make generate-js` / `yarn build` fails with missing modules | Run `make install` (or `make install-js`) first; `ui/node_modules` must exist and codegen output must be generated. |
| `yarn start` opens the wrong port / proxy error | Current Vite dev server defaults to port **5173** and proxies `/graphql` and `/auth` to `http://localhost:3030`; start the Go backend on 3030 first. |
| `docker compose up --build` fails in the Go build stage | `docker/Dockerfile.dev` uses `golang:1.26-bookworm` + Node 20 and runs `make setup build`, but Docker builds were unverified in the verification environment. Build locally with `make build` instead if Docker fails. |
| `docker stop` hangs until kill / exit 137 | The server traps SIGTERM, so `docker stop` should exit cleanly after in-flight requests drain. Keep `TRAGGO_SHUTDOWN_TIMEOUT` (default 5s) below Docker's 10s stop grace period; on timeout the process force-closes connections and logs a warning. |
| A `/healthz` probe gets 404 or 405 | `/healthz` is `GET`/`HEAD` only; use `GET /healthz` (expect `200` and `ok`). `/readyz` does not exist (404). For Docker-style checks use `./traggo healthcheck`. |
| `/healthz` returns 200 but requests fail | `/healthz` is static and does not check the database or auth; use the `version` GraphQL query or the UI for a deeper check. |
| Local build reports the previous version | `VERSION` comes from `git describe --tags --abbrev=0`; builds ahead of a tag report the latest reachable tag (`0.11.1` today), not commit distance. Cut a new tag/release or pass ldflags explicitly. |
| Login returns `too many failed login attempts, try again later` | Failed logins are throttled per username (`TRAGGO_LOGIN_MAX_ATTEMPTS` 10 per `TRAGGO_LOGIN_ATTEMPT_WINDOW` 15m). Wait for the window, or set `TRAGGO_LOGIN_MAX_ATTEMPTS=0` in local development. |
| Session cookie is not sent over HTTPS / behind a proxy | The cookie is `Secure` when TLS or `X-Forwarded-Proto: https` is detected, or always when `TRAGGO_COOKIE_FORCE_SECURE=true`. Set that when TLS terminates upstream without the header. |
| Locked out with password login disabled | An OIDC misconfiguration or provider outage blocks password login when `TRAGGO_OIDC_DISABLE_PASSWORD_LOGIN=true`. Unset `TRAGGO_OIDC_DISABLE_PASSWORD_LOGIN` (or set it to `false`) and restart; keep a recovery path before enabling it. |
| Everyone was logged out after an upgrade | Token hashing migration deletes legacy non-64-character device tokens at startup and logs a warning; users must log in again. |
| `make release` / `make release-snapshot` fails | Requires a working Docker daemon, host Docker socket access and `GITHUB_TOKEN`; `make release` can also take `RELEASE_NOTES=<path>`. Local Docker release execution was not verified in the verification environment; the GitHub release workflow has run on the fork. |
| Images or GoReleaser binaries serve `Traggo UI is not embedded` | The binary was built without the `ui` tag. Check the `-tags` entries in `.goreleaser.yml` (must be comma-separated `-tags=netgo,osusergo,sqlite_omit_load_extension,ui`; see GH #59) and run `go version -m <binary>` to confirm the recorded `build -tags=...` line includes `ui`. `make release-preflight` fails before publishing when this happens. |
| Postgres/MySQL: statistics or dashboards return errors | Statistics SQL is SQLite-only (`statistics/summary.go`); Postgres/MySQL smoke tests cover startup, login, tags and time spans only. Use SQLite for statistics/dashboards. |
| MySQL startup or tag replacement fails | The MySQL driver requires MySQL ≥ 8.0 or MariaDB ≥ 10.11; Oracle MySQL 8 may still hit error 1093 in `replaceTimeSpanTags` (CI tests against MariaDB 11.4). Check the DSN format in `.env.sample`. |
| `go test ./test/integration/` runs no tests / skips | `TestSmoke` is env-gated; set `TRAGGO_TEST_POSTGRES_DSN` and/or `TRAGGO_TEST_MYSQL_DSN` (see [Tests](#tests) and [dev-setup.md](./dev-setup.md)). |

## Known gaps

- **Local build:** the clean-clone build is fixed (`generated/` is committed; plain `go build ./...`/`go test ./...` use the placeholder UI; `make ci` runs setup/verify/lint/test/build; `make build` builds the real UI embedded). Remaining gaps: Node/Yarn versions are unpinned (no `.nvmrc`/`engines`/`packageManager`); `.gitignore` omits `.env.local`; `make VERSION` reports the latest reachable tag, not commit distance; static link flags (`-extldflags "-static"`) do not work on macOS (README note); `make build` rebuilds UI every time.
- **CI/process:** release-on-merge, Conventional Commits PR title checks and git-cliff changelog generation are adopted; `make ci` runs in CI and `make lint-go` is gating. Squash-only merges with type labels and golangci-lint remain **(target)** conventions; there is no PR template, CODEOWNERS or Dependabot config file; TSLint is deprecated and no `.eslintrc` replacement exists yet.
- **Docker/release path:** `docker/Dockerfile.dev` uses `golang:1.26-bookworm` + Node 20 and both Dockerfiles have a binary-based `HEALTHCHECK`; local Docker builds/compose and `make release-snapshot` were not executed here because no Docker daemon was available. `docker-compose.yml` still has the obsolete `version: "3.9"` key. `.goreleaser.yml` disables checksums; release notes come from git-cliff (`cliff.toml`) and `CHANGELOG.md` is maintained by the release workflow.
- **Fork identity / docs:** the Go module path (`github.com/philosowaffle/traggo`), UI links, README badges/images, GHCR namespace and release owner all point at the fork, and README/user docs now live in the repo (`docs/`). Remaining upstream references are the README logo URL (`raw.githubusercontent.com/traggo/logo`), README fork attribution/credits links to `traggo/server`, and the `traggo/server` origin credit in docs page footers.
- **Operations:** `/healthz` is a static 200 (no DB check; no `/readyz`), the scratch image has no shell but includes a CA certificate bundle for outgoing TLS (OIDC) and has no `VOLUME` or non-root `USER`. There are no versioned migrations (startup AutoMigrate only; back up before upgrading; no rollback/downgrade; legacy plaintext tokens are deleted on upgrade). SQLite is the supported default and the only backend for statistics; Postgres and MySQL/MariaDB fresh-database startup, admin login and tag/timespan CRUD are smoke-tested in CI (Postgres 16 + MariaDB 11.4; MySQL ≥ 8.0 / MariaDB ≥ 10.11 required; Oracle MySQL 8 may hit error 1093 in `replaceTimeSpanTags`), while the regular unit tests run on SQLite. There are no backup scripts or log rotation in the binary.
- **Security/dependencies (summary; details in [architecture.md](./architecture.md#known-gaps)):** auth tokens are stored as SHA-256 hashes, device expiry is enforced at auth time with a background cleanup sweep, failed logins are throttled per username in memory, logout revokes the device and clears the cookie, and cookies support `TRAGGO_COOKIE_FORCE_SECURE`. Remaining limitations: the login throttle is per-process in-memory (not shared across replicas and resets on restart), and token/cookie security still relies on TLS termination and a sane password. Go dependencies: `jinzhu/gorm v1.9.2` is held back on purpose (legacy GORM v1; v1.9.16 is the latest v1 patch and V2 is `gorm.io/gorm`); `kelseyhightower/envconfig v1.4.0` is an old release (2019). The 2026-12-24 dependency sweep brought the rest of the direct stack current (`lib/pq v1.12.3`, `go-sql-driver/mysql v1.11.0`, `mattn/go-sqlite3 v1.14.55` with bundled SQLite 3.55.0, `golang.org/x/crypto v0.62.0`, `golang.org/x/sys v0.51.0`, `golang.org/x/text v0.45.0`, `golang.org/x/tools v0.54.0`, `golang.org/x/mod v0.44.0`, `vektah/gqlparser/v2 v2.5.67`, `zerolog v1.35.1`, `magiconair/properties v1.19.0`), removed deprecated `google.golang.org/appengine` and `cloud.google.com/go`, and refreshed `jinzhu/inflection v1.0.0` / `jinzhu/now v1.0.1`; `govulncheck ./...` reports **No vulnerabilities found** (0 reachable, 0 module-level). The UI still runs React 16.14, TypeScript 3.7.2, MUI v4 and legacy Apollo/Tooling (now Vite 6.4.3 + Vitest 3.2.7; `moment` bumped to 2.31.0, `downshift` removed, `react-scripts` removed); `yarn audit` reports 163 vulnerability instances (8 low, 59 moderate, 88 high, 8 critical) / 105 unique advisories (7 low, 44 moderate, 48 high, 6 critical) across 950 packages, concentrated in the dev toolchain (apollo, jsdom, vitest, rimraf, vite, tslint and similar; Vite 6.4.3 has advisories fixed in 6.4.6), with production-only exposure via `recharts` > `react-smooth` (lodash, d3-color) and `react-infinite` > `enzyme-adapter-react-16` (semver, node-fetch).
- **Upstream:** `traggo/server` was archived on 2026-11-29 (last release `v0.8.3`); some of its open modernization PRs (#254–#267) have been ported into the fork (Vite migration, auth hardening, health/timeouts, dependency bumps) while older UI core majors remain (React 16, MUI v4, TypeScript 3.7, legacy Apollo, TSLint). User-facing docs are now maintained in `docs/` instead of `traggo.net`.
