# Runbook

Operational guide for running, developing, building, releasing and troubleshooting traggo.

Related docs: [design.md](./design.md) for product scope and domain concepts, [architecture.md](./architecture.md) for the package map, API, persistence and auth internals, [configuration.md](./configuration.md) and [dev-setup.md](./dev-setup.md) for the user-facing configuration and setup pages, [install.md](./install.md) for deployment, [terminology.md](./terminology.md) for domain terms, [process.md](./process.md) for contributor conventions, [decisions/](./decisions/) for retroactive ADRs, and [CLAUDE.md](../CLAUDE.md) for agent-specific rules.

> Verification status (2026-12-24): the clean-clone setup (`make download-tools install generate build-js`), `go build ./...`, `go test ./...`, `make test-js` (Vitest, 23 tests) and `govulncheck ./...` were run on a fresh clone at base `97e1bf5` (Go 1.26.12, Node 20.19.2, Yarn 1.22.22, gcc 14.2 on Linux amd64); `go test -race -v -run TestSmoke ./test/integration/` compiles and skips both database tests without their DSNs (Docker was unavailable, so the Postgres/MariaDB smoke path was not run locally). The remaining runtime checks (lint, sample-data seeder, dev server, production-style binary, healthcheck subcommand and SIGTERM shutdown) were executed at base `9fef41f`, whose code differs only in `go.mod`/`go.sum`, docs, the FOUND-87 UI date fix and the FOUND-124 multi-database changes. Docker builds/compose/release commands are documented from the repository files and GitHub Actions results; local Docker execution is marked unverified.

## Prerequisites

- **Go 1.26+** — `go.mod` declares `go 1.26.0`; CI uses Go `1.27.x` (`.github/workflows/build.yml` and `release.yml`).
- **Node.js 20** — the version CI uses. There is no `.nvmrc` or `engines` pin.
- **Yarn 1** — `ui/yarn.lock` is a Yarn v1 lockfile and the Makefile invokes `yarn` directly. Yarn is not bundled with Node 20; install it with `npm install -g yarn@1.22.22` (or another Yarn 1 install). Do not use npm or Yarn Berry. `ui/.yarnrc` sets `--install.ignore-engines true` because the Apollo CLI's `@apollo/federation` pins an old Node engine range.
- **A C toolchain (`gcc`) with static libc support** — the SQLite driver uses CGO, `make build-bin-local` sets `CGO_ENABLED=1` and links with `-linkmode external -extldflags "-static"`.
- **`make`** and **`git`**.
- **`goimports` on `PATH`** — installed by `make download-tools` into `$(go env GOPATH)/bin`; that directory must be on `PATH` for `make lint-go`.
- **Docker** — optional; only needed for `docker-compose.yml`, `make release` and `make release-snapshot`. Docker daemon access is also required by the goreleaser targets.

## Local Setup

### From a clean clone

A clean clone cannot compile Go until the generated GraphQL code and the embedded UI build exist. Run these steps in order from the repository root:

```sh
git clone https://github.com/philosowaffle/traggo.git
cd traggo

make download-tools
make install
make generate
make build-js
```

What each step does:

1. `make download-tools` installs `goimports@v0.1.10` into `$(go env GOPATH)/bin` and runs `go mod download`. gqlgen is pinned as a Go `tool` in `go.mod` (v0.17.98) and is run via `go tool gqlgen`; it is not installed as a standalone binary.
2. `make install` runs `go mod download` and `(cd ui && yarn)`. Peer-dependency warnings from the old React/Apollo/MUI packages are expected; installation succeeds (about 11 seconds in the verification environment). `ui/.yarnrc` ignores engine mismatches from the Apollo CLI.
3. `make generate` runs `go tool gqlgen --verbose`, creating the gitignored `generated/gqlschema/generated.go` and `generated/gqlmodel/generated.go`, then `(cd ui && yarn generate)` (Apollo CLI codegen), writing 42 files into the gitignored `ui/src/gql/__generated__/`.
4. `make build-js` runs `(cd ui && yarn build)` (Vite 6.4.3, `vite build`) and produces `ui/build` (hashed files under `ui/build/assets/`, `index.html`, `manifest.json`, favicons). `ui/build` is gitignored and is required by `//go:embed build` in `ui/serve.go`. `NODE_OPTIONS=--openssl-legacy-provider` is **not** needed with Vite (the old `release.yml` build step still sets it as a harmless legacy setting).

After those four commands, `go build ./...` and `go test ./...` compile and pass. Skipping `make generate` or `make build-js` is the most common clean-clone failure (see [Troubleshooting](#troubleshooting)).

> `docs/dev-setup.md` and `docs/architecture.md` still carry some pre-Vite text (`NODE_OPTIONS`, `react-scripts`, port 3000, Go version notes). That drift is outside this runbook's PR scope; the local commands in this runbook were verified against current `master`.

### Run locally (development mode)

```sh
go run .
```

Open <http://localhost:3030>. In dev mode (the default when built without the Makefile ldflags), config files are read from the current working directory, so the tracked `.env.development` is loaded automatically: it enables debug logging and in-memory SQLite (`file::memory:?mode=memory&cache=shared`). Data is therefore lost when the process exits. On first start with an empty database the server creates `admin` / `admin` (from `TRAGGO_DEFAULT_USER_NAME` / `TRAGGO_DEFAULT_USER_PASS`).

To keep the dev config but persist to a file, override the connection with an environment variable (process env beats `.env` files):

```sh
TRAGGO_DATABASE_CONNECTION=data/traggo.db go run .
```

### Run a production-style local binary

```sh
make build-bin-local
TRAGGO_DATABASE_CONNECTION=data/traggo.db ./build/traggo-server
```

`make build-bin-local` depends on `pre-build` → `build-js`, so it rebuilds the UI before compiling `./build/traggo-server` with the Makefile's tags, `CGO_ENABLED=1`, static link flags and `BuildMode=prod` metadata.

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

`yarn start` runs `vite`; it serves the UI on the Vite default port **5173** and proxies only `/graphql` to `http://localhost:3030` (`ui/vite.config.ts`). Open <http://localhost:5173>.

### Database options

- **SQLite (supported default):** `TRAGGO_DATABASE_DIALECT=sqlite3`, default `TRAGGO_DATABASE_CONNECTION=data/traggo.db`. The connection value can be a file path or a SQLite DSN (`.env.development` uses `file::memory:?mode=memory&cache=shared`). The parent directory is created automatically for SQLite. SQLite is forced to one connection with `PRAGMA foreign_keys = ON`.
- **PostgreSQL / MySQL / MariaDB:** `postgres` and `mysql` are accepted dialect values with DSN connection strings (examples are in `.env.sample`: Postgres `host=127.0.0.1 port=5432 user=traggo password=traggo dbname=traggo sslmode=disable`; MySQL `traggo:traggo@tcp(127.0.0.1:3306)/traggo?charset=utf8mb4&parseTime=true&loc=UTC`). Fresh-database startup, admin login, and tag/timespan CRUD are covered by the env-gated smoke test (`test/integration/smoke_test.go`) and the CI `db-smoke` job (`postgres:16` and `mariadb:11.4`). Limitations: statistics queries remain SQLite-only (`julianday`/CTEs in `statistics/summary.go`, ADR 002), the regular unit tests run on SQLite, the MySQL driver requires MySQL ≥ 8.0 or MariaDB ≥ 10.11, and Oracle MySQL 8 may still hit error 1093 in `replaceTimeSpanTags` (CI targets MariaDB 11.4). Use SQLite for the full feature set; Postgres/MySQL are supported for startup and core tag/timespan CRUD.
- **In-memory (development):** the tracked `.env.development` sets `file::memory:?mode=memory&cache=shared`.

### Sample data

```sh
go run ./hack/datagen -from now/d -to now
```

`hack/datagen` is a standalone seeder (not wired into the Makefile). It creates a SQLite file named `data.db` in the current directory with an `admin` / `admin` user, tag definitions and random time spans between `-from` and `-to` (defaults `now/y` and `now`). Run the app against it with `TRAGGO_DATABASE_CONNECTION=data.db go run .`. Delete `data.db` to reset; rerunning against an existing `data.db` fails on the unique admin username (the create panics). Note that `data.db` is not in `.gitignore`.

### What is currently broken or unverified

- `make build` prints `Nothing to be done for 'build'` — it is a declared `.PHONY` target with no recipe. Use `make build-js` and `make build-bin-local`. There is also no `make ci` target.
- Docker daemon was unavailable in the verification environment: `docker/Dockerfile.dev`, `docker compose up --build` and local `make release-snapshot` were not run here. The dev image was updated to Go 1.27 + Node 20, so it should build, but treat local Docker builds as unverified until run on a Docker host.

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

Additional GraphQL limit: the gqlgen parser token limit is fixed at `10000` in `graphql/handler.go` and is not configurable.

`.env.sample` documents all 17 variables with the same defaults and the `sqlite3`, `postgres` and `mysql` dialect values with DSN examples. Validation: parse errors (including invalid log level or duration syntax) and `TRAGGO_GRAPHQL_MAX_BODY_BYTES <= 0`, `TRAGGO_GRAPHQL_COMPLEXITY_LIMIT < 0`, `TRAGGO_LOGIN_MAX_ATTEMPTS < 0`, `TRAGGO_LOGIN_ATTEMPT_WINDOW <= 0`, or any of the five server/shutdown timeouts `<= 0` produce fatal config errors and the process exits with code 1. Durations use Go duration syntax (`5s`, `15m`, `1m30s`).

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

The task runner is `make`; inside `ui/`, scripts run through Yarn 1. There is no `make ci` target — CI runs the individual targets.

| Command | What it does |
| --- | --- |
| `make download-tools` | `go install golang.org/x/tools/cmd/goimports@v0.1.10` and `go mod download`. gqlgen v0.17.98 comes from the `tool` directive in `go.mod`. |
| `make install` | `make install-go` (`go mod download`) + `make install-js` (`cd ui && yarn`). |
| `make generate-go` | `go tool gqlgen --verbose` — regenerates `generated/gqlschema/generated.go` and `generated/gqlmodel/generated.go` from `schema.graphql`. |
| `make generate-js` | `(cd ui && yarn generate)` — runs Apollo CLI codegen from `schema.graphql` into `ui/src/gql/__generated__/`. |
| `make generate` | Runs `generate-go` then `generate-js`. Requires `make install` first for the Apollo CLI. |
| `make build-js` | `(cd ui && yarn build)` — runs Vite and builds the SPA into `ui/build`. No `NODE_OPTIONS` needed. |
| `make pre-build` | Depends on `build-js`. |
| `make build-bin-local` | Depends on `pre-build`; runs `CGO_ENABLED=1 go build -a -ldflags '${LD_FLAGS}' -tags '${TAGS}' -o ./build/traggo-server`. |
| `make test` | `make test-go` + `make test-js`. |
| `make test-go` | `go test --race -coverprofile=coverage.txt -covermode=atomic ./...` (writes gitignored `coverage.txt`). |
| `make test-js` | `(cd ui && CI=true yarn test)` → `vitest run`. |
| `make lint` | `make lint-go` + `make lint-js`. |
| `make lint-go` | `go vet ./...` and `goimports -l` over all Go files except `vendor/`. |
| `make lint-js` | `(cd ui && yarn format:check)` then `(cd ui && yarn lint:check)`. |
| `make format` | `make format-go` (`goimports -w`) + `make format-js` (`cd ui && yarn format`). |
| `make license-dir` | Creates `build/license/`. |
| `make release` | Builds `docker/Dockerfile.build` (goreleaser-cross) and runs goreleaser in Docker; mounts `RELEASE_NOTES` and passes `--release-notes=/release-notes.md` when `RELEASE_NOTES=<path>` is set. See [Releases](#releases). |
| `make release-snapshot` | Same Docker goreleaser toolchain with `--clean --snapshot` for a local dry run. Unverified locally (needs Docker). |
| `make build` | **No-op:** declared `.PHONY` at the end of `Makefile` with no recipe. Do not use. |

### Build details

- **Tags:** `netgo osusergo sqlite_omit_load_extension` (`Makefile` `TAGS`).
- **Link flags:** `-s -w -linkmode external -extldflags "-static"` plus `-X main.BuildDate=... -X main.BuildMode=prod -X main.BuildCommit=... -X main.BuildVersion=...`.
- **CGO:** `CGO_ENABLED=1` is required for `mattn/go-sqlite3`.
- **Version:** `VERSION=$(shell git describe --tags --abbrev=0 | cut -c 2-)`. Fork tags `v0.9.0`, `v0.10.0` and `v0.11.0` exist (a fresh clone has all three), so a build from current `master` reports the latest reachable tag (`0.11.0` at the time of writing) even when `master` is ahead of that tag; it does not include commit distance. Build metadata is exposed by the GraphQL `version { name commit buildDate }` query.
- **Generated files:** `generated/` and `ui/src/gql/__generated__/` are gitignored build artifacts. Never edit them by hand; rerun `make generate` after changing `schema.graphql` or `ui/src/gql/*.ts`. See [architecture.md](./architecture.md#adding-a-field-end-to-end) for the schema → resolver → UI workflow.
- **UI build and embedding:** `ui/build` must exist before any Go compile because `ui/serve.go` embeds it. Vite writes hashed assets under `ui/build/assets/`; `ui/serve.go` serves a fixed route list: `/`, `/index.html`, `/manifest.json`, `/assets/{resource}` (one-year immutable cache), `/favicon.ico`, and the four favicon PNGs. There is no `/static/...`, service-worker, `asset-manifest.json`, or SPA history fallback route anymore. `make build-bin-local` rebuilds the UI every time via `pre-build` (`build-js`); to compile Go repeatedly without rebuilding the UI, run the `go build` command directly after `ui/build` exists.

## Tests

- **Go:** `make test-go` runs `go test --race -coverprofile=coverage.txt -covermode=atomic ./...`; plain `go test ./...` also works once generated code and `ui/build` exist. Unit tests sit beside the code (`*_test.go` in each package) and use `testify`. Shared helpers live under `test/`: `test.InMemoryDB(t)` opens an in-memory SQLite DB and runs migrations, `test.Database` / `test.UserWithDatabase` build fixtures, `test/fake` supplies auth contexts, and `test.NewLogger` captures zerolog output.
- **UI:** `make test-js` runs `(cd ui && CI=true yarn test)` → `vitest run` (Vitest 3 with `jsdom` environment, globals enabled, `src/**/*.test.{ts,tsx}`). Only `ui/src/utils/time.test.ts` exists today (23 tests). `CI=true` is harmless; `vitest run` is non-watch by default.
- **Postgres/MySQL smoke test:** an env-gated integration smoke test covers fresh-database startup, admin login, and tag/timespan CRUD against Postgres and MySQL/MariaDB. It is skipped unless the DSN variables are set:

  ```sh
  TRAGGO_TEST_POSTGRES_DSN='host=127.0.0.1 port=5432 user=traggo password=traggo dbname=traggo sslmode=disable' \
  TRAGGO_TEST_MYSQL_DSN='traggo:traggo@tcp(127.0.0.1:3306)/traggo?charset=utf8mb4&parseTime=true&loc=UTC' \
  go test -race -v -run TestSmoke ./test/integration/
  ```

  Each test resets its target database before running. See [dev-setup.md](./dev-setup.md) for the matching local Docker containers; CI runs this via the `db-smoke` job.
- Go tests for packages depend on `generated/` existing; the root/`ui` package compile also needs `ui/build`. On a clean clone run the [Local Setup](#from-a-clean-clone) steps first.

## Lint and format

- **Go:** `make lint-go` runs `go vet ./...` and `goimports -l`. `goimports -l` is non-gating: it prints unformatted files but exits 0 even when files are listed, and with the pinned old `goimports@v0.1.10` it can print many files (including `generated/`) under newer Go versions. `make format-go` rewrites formatting with `goimports -w`.
- **UI:** Prettier 1.19.1 (`ui/.prettierrc`: 4-space indent, width 130, single quotes, no bracket spacing) and TSLint 5.20.1 + `tslint-sonarts`. `make lint-js` runs `yarn format:check` and `yarn lint:check`; `make format-js` runs `yarn format` (writes files). `cd ui && yarn lint` also auto-fixes (`tslint --fix --project .`), while `yarn lint:check` is read-only.
- **Known gaps:** there is no `.golangci.yml`/golangci-lint and no `.eslintrc`; TSLint is deprecated. Adoption of golangci-lint is a **(target)** convention (see [process.md](./process.md)).

## Docker

### Release image

The published image namespace is the fork's GitHub Container Registry:

```sh
docker run -p 3030:3030 -v ./traggodata:/opt/traggo/data ghcr.io/philosowaffle/traggo:latest
```

Image tags produced by `.goreleaser.yml`: `ghcr.io/philosowaffle/traggo:latest`, `ghcr.io/philosowaffle/traggo:<version>`, and per-arch tags `amd64-latest` / `amd64-<version>`, `arm64-latest` / `arm64-<version>`, `armv7-latest` / `armv7-<version>` (multi-arch manifests for `latest` and `<version>`). Releases `v0.9.0`, `v0.10.0` and `v0.11.0` have been published through the release workflow.

Runtime image (`docker/Dockerfile`, used by goreleaser after building the binary in `.goreleaser.yml`):

- `FROM scratch`, `LABEL org.opencontainers.image.source=...`, `WORKDIR /opt/traggo`, `COPY traggo /opt/traggo`, `EXPOSE 3030`, `ENTRYPOINT ["./traggo"]`.
- `HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 CMD ["/opt/traggo/traggo", "healthcheck"]` — uses the binary's own `healthcheck` subcommand, so no shell or curl is needed.
- The UI is already embedded in the `traggo` binary. There is no shell, no package manager, no curl/wget, no CA certificates, no `USER` (runs as root) and no `VOLUME`.

### Dev image / Docker Compose

`docker-compose.yml` builds `docker/Dockerfile.dev` and runs it with `TRAGGO_DEFAULT_USER_NAME=admin`, `TRAGGO_DEFAULT_USER_PASS=admin`, `TRAGGO_LOG_LEVEL=debug`, port `3030:3030`, and volume `.traggodata:/opt/traggo/data`.

`docker/Dockerfile.dev` is a multi-stage build: `FROM golang:1.27-bookworm` with NodeSource Node 20 and global Yarn, running `make download-tools install generate build-bin-local`, then copying the binary into a `scratch` runtime with the same `HEALTHCHECK` as the release image. It matches the current Go/Node majors, but Docker was unavailable in the verification environment so this path was not executed. The compose file still contains the obsolete top-level `version: "3.9"` key, and `.traggodata/` is not in `.gitignore`.

## Deployment and data

### Run options

- **Docker:** run the GHCR image with a persistent volume mounted at `/opt/traggo/data`; pass `TRAGGO_*` environment variables. Because the image is `scratch`, startup/stop behavior and health checks depend on the binary itself (`healthcheck` subcommand and SIGINT/SIGTERM shutdown). Tagged releases `v0.9.0`, `v0.10.0` and `v0.11.0` exist; see [install.md](./install.md) for the current install guide and first-login steps.
- **Binary:** release archives are named `traggo_<version>_<os>_<arch>` (`.tar.gz`, `.zip` on Windows) and contain the statically linked `traggo` binary plus `LICENSE`, `README.md` and `.env.sample`; Windows uses `traggo.exe`. Targets are linux amd64, linux armv7 (`armhf`), linux arm64 and windows amd64. There is no install script, systemd unit or distro package in the repository. Run `./traggo` with `TRAGGO_*` env vars or config files next to the executable (prod mode).
- **Local binary:** `make build-bin-local` outputs `./build/traggo-server` (see [Local Setup](#local-setup)).

### Data, volumes and backup

- The default SQLite file is `data/traggo.db` relative to the process working directory; missing parent directories are created automatically with mode `0777`.
- In the scratch image `WORKDIR` is `/opt/traggo`, so the effective default database path is `/opt/traggo/data/traggo.db`. Mount a host directory or named volume at `/opt/traggo/data`; the README example uses `-v ./traggodata:/opt/traggo/data` and compose mounts `.traggodata:/opt/traggo/data`.
- **Backup:** there is no built-in backup tooling. For SQLite, back up the database file together with the volume:
  - Stop the process first (send SIGINT/SIGTERM; see shutdown notes) and copy `traggo.db`, or
  - Use SQLite's online backup: `sqlite3 /opt/traggo/data/traggo.db ".backup '/backup/traggo-$(date +%F).db'"` (a `sqlite3` CLI is not included in the scratch image; run it from the host against the mounted file).
  - With Docker, copy the file out of the mounted volume or container (`docker cp`), and back up the whole data volume directory.
- **Upgrades:** back up the SQLite database before upgrading. There are no versioned migrations; every startup runs GORM `AutoMigrate(model.All()...)`, which only adds missing tables/columns/indexes and provides no rollback, version tracking or downgrade path. Test upgrades against a copy of the data first. **Device-token migration:** versions before the SHA-256 token change stored raw tokens; on startup `migrateDeviceTokens` deletes any device row whose token length is not 64 and logs a warning, so after upgrading from such a version all users must log in again.

### Health checks, shutdown and logs

- **Health endpoint:** `GET` or `HEAD /healthz` returns `200` with `Content-Type: text/plain; charset=utf-8` and body `ok\n` (`HEAD` has no body); other methods return `405` with `Allow: GET, HEAD`. It is wrapped in front of the authenticated router (`health.Wrap(router)`) and does not touch config, DB or auth. `/readyz`, `/metrics` and other dedicated endpoints do not exist (`/readyz` returns 404). The check is static — it does not verify the database connection.
- **Version check (no auth required):** `curl -fsS -X POST -H 'Content-Type: application/json' -d '{"query":"{ version { name commit buildDate } }"}' http://localhost:3030/graphql`.
- **Docker healthcheck:** both Dockerfiles run `/opt/traggo/traggo healthcheck`; the subcommand reads the same config, GETs `http://127.0.0.1:<TRAGGO_PORT>/healthz` with a 3-second timeout, prints nothing on success, and exits 1 with a stderr message on failure. It works on `scratch` because it runs the binary itself.
- **Playground:** a `GET /graphql` request with `Accept: text/html` and without `application/json` serves the gqlgen Playground; otherwise `/graphql` handles GraphQL GET/POST.
- **Graceful shutdown:** the server traps both `SIGINT` and `SIGTERM`, waits for in-flight requests up to `TRAGGO_SHUTDOWN_TIMEOUT` (default `5s`), and logs `Shutting down signal=... timeout=...`. If the drain times out it logs a warning, force-closes remaining connections and exits 0. Keep `TRAGGO_SHUTDOWN_TIMEOUT` below the container stop grace period (`docker stop` defaults to 10s). HTTP server timeouts are configurable via `TRAGGO_READ_HEADER_TIMEOUT` (5s), `TRAGGO_READ_TIMEOUT` (30s), `TRAGGO_WRITE_TIMEOUT` (60s) and `TRAGGO_IDLE_TIMEOUT` (120s).
- **Logging:** zerolog console output to stdout at `TRAGGO_LOG_LEVEL`. Startup logs version, commit, build date and build mode. At `debug`, SQL statements are logged (with `[]byte` values redacted as `<binary>`) and GraphQL queries are logged with `pass` values redacted and long queries truncated. There is no log rotation in the binary; use the container runtime or a service manager.
- **Auth/session notes:** device tokens are stored as SHA-256 hashes (`auth/token`, `devices.token` holds the 64-char hex digest); the raw token is only returned at login or device creation. Tokens are accepted via `Authorization: traggo <token>`, the `traggo` cookie, or a `token` query/form value. The cookie sets `Path=/`, `HttpOnly`, `SameSite=Lax`, and `Secure` when `TRAGGO_COOKIE_FORCE_SECURE=true`, the request is TLS, or `X-Forwarded-Proto: https`. Device types (`model/device.go`): `ShortExpiry` 1h, `LongExpiry` 30d, `NoExpiry` 1y. Expiry is enforced per request (an expired device is deleted and its matching cookie cleared) and a background cleanup sweep also deletes expired non-`NoExpiry` devices every 10 minutes. Failed logins are throttled per username by an in-memory fixed-window limiter (`TRAGGO_LOGIN_MAX_ATTEMPTS` default 10 per `TRAGGO_LOGIN_ATTEMPT_WINDOW` default 15m; `0` attempts disables throttling; a successful login resets that username's counter). There is a `logout` GraphQL mutation (`logout: Boolean!`) that deletes the current device and clears the cookie; the UI's Logout calls it. Admin devices may send `X-Traggo-Impersonate: <userID>`. Default admin credentials are only applied when the users table is empty; changing the env vars later does not change an existing user.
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
- **Release job:** checks out the tag, runs `make download-tools`, `make install`, `make generate`, `make build-js` (still passing `NODE_OPTIONS=--openssl-legacy-provider`, harmless with Vite), logs in to `ghcr.io` via `docker/login-action@v4` with `GITHUB_TOKEN`, generates release notes with `git-cliff` using `cliff.toml`, and runs `make release RELEASE_NOTES=<file>`. The workflow job has `contents: write` (GitHub Release) and `packages: write` (GHCR).
- **Changelog job:** a separate job checks out `master`, regenerates `CHANGELOG.md` with `git-cliff` over the range from the baseline to `HEAD`, and commits/pushes `chore: update CHANGELOG.md for <version>` as `github-actions[bot]`.
- **Goreleaser:** `make release` builds `docker/Dockerfile.build` (`ghcr.io/goreleaser/goreleaser-cross:v1.27.0`) and runs `goreleaser release --skip=validate --clean` in Docker with the repo mounted, host Docker socket access, and optionally a read-only `RELEASE_NOTES` mount. `.goreleaser.yml` (config `version: 2`) builds linux amd64/armv7/arm64 and windows amd64 binaries, archives (`traggo_<version>_<os>_<arch>`, zip for Windows), and buildx Docker images/manifests pushed to `ghcr.io/philosowaffle/traggo:*`. The GitHub release is created under `philosowaffle/traggo`. Checksums are disabled (`checksum.disable: true`); release notes are generated by git-cliff (`cliff.toml`) and passed to goreleaser via `RELEASE_NOTES`.
- **`make release-snapshot`** runs the same Docker goreleaser toolchain with `--clean --snapshot` for a local dry run (requires Docker daemon, Docker socket and `GITHUB_TOKEN`; not run in this verification environment).
- **Current state:** tags `v0.9.0`, `v0.10.0` and `v0.11.0` exist and GitHub releases for all three are published; Release workflow runs completed successfully through the Actions API. `make VERSION` derives from the latest reachable tag (`0.11.0` on current `master`), not commit distance.
- **Adopted vs target conventions:** release-on-merge, Conventional Commits PR title enforcement (`pr-title.yml`), and git-cliff changelog generation are now implemented. Squash-only merges with type labels and golangci-lint remain **(target)** conventions; see [process.md](./process.md).

## CI

Three repository workflows exist in `.github/workflows/` plus GitHub's dynamic CodeQL and Dependabot workflows:

- **`build.yml` (`build`)** — triggers on every `push` and `pull_request`; `permissions: contents: read`. It has two jobs:
  - `build` on `ubuntu-latest`: `actions/checkout@v5` (`fetch-depth: 0`) → `actions/setup-go@v6` (`go-version: 1.27.x`) → `actions/setup-node@v6` (`node-version: '20'`) → `make download-tools` → `make install` → `make generate` → `make build-js` → `make lint` → `make test`. It is build/lint/test only; it sets no `NODE_OPTIONS` and has no release steps.
  - `db-smoke` on `ubuntu-latest` with a `fail-fast: false` matrix of `postgres:16` and `mariadb:11.4` services (health-checked); steps are `actions/checkout@v5`, `actions/setup-go@v6` (1.27.x), `go mod download`, `make generate-go`, and `go test -race -v -run TestSmoke ./test/integration/` with `TRAGGO_TEST_POSTGRES_DSN` / `TRAGGO_TEST_MYSQL_DSN` selected per matrix entry.
  Recent push and pull-request runs completed successfully (observed 2026-12-24 via the GitHub Actions API).
- **`pr-title.yml` (`pr-title`)** — triggers on `pull_request` `opened`, `edited`, `synchronize`, `reopened`; runs `amannn/action-semantic-pull-request` (v6.1.4). Allowed types: `feat`, `fix`, `perf`, `docs`, `chore`, `ci`, `test`, `refactor`, `build`, `style`; scopes are optional. PR titles must be Conventional Commits (e.g. `docs: add operational runbook`).
- **`release.yml` (`Release`)** — see [Releases](#releases); triggered by a successful `build` run on `master`, `v*.*.*` tag push, or manual dispatch. `prepare` has `contents: write`, `release` has `contents: write` + `packages: write`, `changelog` has `contents: write`.
- **Known limitations:** `make lint` is weakly gating (`goimports -l` exits 0 even when it reports files), and CI Go is `1.27.x` while `go.mod` declares `1.26.0`. The repository has no PR template, CODEOWNERS or Dependabot config file; there are three issue templates (`bug_report.md`, `feature_request.md`, `questions.md`) and `FUNDING.yml`. `CONTRIBUTING.md` and `CHANGELOG.md` exist at the repo root.

## Troubleshooting

| Symptom | Cause / fix |
| --- | --- |
| `ui/serve.go:14:12: pattern build: no matching files found` when running `go build` or `go test` | `ui/build` is missing (gitignored). Run `make build-js` first. A placeholder `ui/build` lets the backend compile but the server panics at startup in `ui.Register` because `index.html`/assets are missing, so build the real UI. |
| `cannot find package ".../generated/gqlschema"` or missing `generated/` directory | Run `make download-tools` then `make generate` (or `make generate-go`). `generated/` is gitignored. |
| `yarn: command not found` | Yarn 1 is not bundled with Node 20. Install it (`npm install -g yarn@1.22.22`) or provide a Yarn 1 binary on `PATH`. |
| `yarn install` fails on package `engines` checks | `ui/.yarnrc` sets `--install.ignore-engines true` for the Apollo CLI's old Node engine range; ensure Yarn 1 is reading it (use Yarn, not npm). |
| `error:0308010C:digital envelope routines::unsupported` / `ERR_OSSL_EVP_UNSUPPORTED` | Legacy CRA/webpack issue; the current Vite build does not need `NODE_OPTIONS`. If you copied an older instruction, drop `NODE_OPTIONS=--openssl-legacy-provider`. (`release.yml` still sets it for `make build-js`; harmless.) |
| `go: go.mod requires go >= 1.26.0` or `unknown command: go tool gqlgen` | Use Go 1.26+ (CI uses 1.27.x). |
| `gqlgen: command not found` | gqlgen is no longer installed globally; run `make generate-go` (`go tool gqlgen`) after `go mod download`/`make download-tools`. |
| `goimports: command not found` during lint | Run `make download-tools` and add `$(go env GOPATH)/bin` to `PATH`. |
| `make build` prints `Nothing to be done for 'build'` | There is no `build` recipe. Use `make build-js` and `make build-bin-local`. |
| Local data disappears after restart | Dev mode loads `.env.development`, which selects in-memory SQLite. Set `TRAGGO_DATABASE_CONNECTION=data/traggo.db` (env overrides files). |
| Changing `TRAGGO_DEFAULT_USER_NAME`/`PASS` has no effect | The default admin is only seeded when the users table is empty. Manage users in the UI/admin API, or reset the database during local development. |
| `make lint-go` prints many files but exits 0 | `goimports -l` is non-gating and `goimports@v0.1.10` is old. Run `make format-go` to fix; `go vet` is the actual failure gate. |
| `make install` prints peer-dependency warnings | Expected with the old React/Apollo/MUI packages; installation still succeeds. |
| `make generate-js` / `yarn build` fails with missing modules | Run `make install` (or `make install-js`) first; `ui/node_modules` must exist and codegen output must be generated. |
| `yarn start` opens port 3000 / proxy error | Current Vite dev server defaults to port **5173** and proxies only `/graphql` to `http://localhost:3030`; start the Go backend on 3030 first. |
| `docker compose up --build` fails in the Go build stage | `docker/Dockerfile.dev` now uses Go 1.27 + Node 20, but Docker builds were unverified in the verification environment. Build locally instead if Docker fails. |
| `docker stop` hangs until kill / exit 137 | The server now traps SIGTERM, so `docker stop` should exit cleanly after in-flight requests drain. Keep `TRAGGO_SHUTDOWN_TIMEOUT` (default 5s) below Docker's 10s stop grace period; on timeout the process force-closes connections and logs a warning. |
| A `/healthz` probe gets 404 or 405 | `/healthz` is `GET`/`HEAD` only; use `GET /healthz` (expect `200` and `ok`). `/readyz` does not exist (404). For Docker-style checks use `./traggo healthcheck`. |
| `/healthz` returns 200 but requests fail | `/healthz` is static and does not check the database or auth; use the `version` GraphQL query or the UI for a deeper check. |
| Local build reports the previous version | `VERSION` comes from `git describe --tags --abbrev=0`; builds ahead of a tag report the latest reachable tag (`0.11.0` today), not commit distance. Cut a new tag/release or pass ldflags explicitly. |
| Login returns `too many failed login attempts, try again later` | Failed logins are throttled per username (`TRAGGO_LOGIN_MAX_ATTEMPTS` 10 per `TRAGGO_LOGIN_ATTEMPT_WINDOW` 15m). Wait for the window, or set `TRAGGO_LOGIN_MAX_ATTEMPTS=0` in local development. |
| Session cookie is not sent over HTTPS / behind a proxy | The cookie is `Secure` when TLS or `X-Forwarded-Proto: https` is detected, or always when `TRAGGO_COOKIE_FORCE_SECURE=true`. Set that when TLS terminates upstream without the header. |
| Everyone was logged out after an upgrade | Token hashing migration deletes legacy non-64-character device tokens at startup and logs a warning; users must log in again. |
| `make release` / `make release-snapshot` fails | Requires a working Docker daemon, host Docker socket access and `GITHUB_TOKEN`; `make release` can also take `RELEASE_NOTES=<path>`. Local Docker release execution was not verified in the verification environment, though the GitHub release workflow published `v0.9.0`, `v0.10.0` and `v0.11.0`. |
| Postgres/MySQL: statistics or dashboards return errors | Statistics SQL is SQLite-only (`statistics/summary.go`); Postgres/MySQL smoke tests cover startup, login, tags and time spans only. Use SQLite for statistics/dashboards. |
| MySQL startup or tag replacement fails | The MySQL driver requires MySQL ≥ 8.0 or MariaDB ≥ 10.11; Oracle MySQL 8 may still hit error 1093 in `replaceTimeSpanTags` (CI tests against MariaDB 11.4). Check the DSN format in `.env.sample`. |
| `go test ./test/integration/` runs no tests / skips | `TestSmoke` is env-gated; set `TRAGGO_TEST_POSTGRES_DSN` and/or `TRAGGO_TEST_MYSQL_DSN` (see [Tests](#tests) and [dev-setup.md](./dev-setup.md)). |

## Known gaps

- **Local build:** a clean clone needs `make download-tools install generate build-js` before `go build`/`go test` compile; `make build` is a no-op; there is no `make ci`; Node/Yarn are unpinned (no `.nvmrc`/`engines`/`packageManager`); `.gitignore` omits `.env.local`, `.traggodata/`, `data/` and `*.db`. `make VERSION` reports the latest reachable tag, not commit distance. `docs/dev-setup.md` and `docs/architecture.md` still describe the pre-Vite toolchain (`react-scripts`, `NODE_OPTIONS`, port 3000) and are outside this PR's scope.
- **CI/process:** release-on-merge, Conventional Commits PR title checks and git-cliff changelog generation are adopted. Squash-only merges with type labels and golangci-lint remain **(target)** conventions; there is no PR template, CODEOWNERS or Dependabot config file; TSLint is deprecated; `make lint` is weakly gating (`goimports -l` exits 0 even when it reports files).
- **Docker/release path:** `docker/Dockerfile.dev` now uses Go 1.27 + Node 20 and both Dockerfiles have a binary-based `HEALTHCHECK`, but local Docker builds/compose and `make release-snapshot` were not executed here because no Docker daemon was available. `docker-compose.yml` still has the obsolete `version: "3.9"` key, and `.traggodata/` is not gitignored. `.goreleaser.yml` disables checksums; release notes come from git-cliff (`cliff.toml`) and `CHANGELOG.md` is maintained by the release workflow.
- **Fork identity / docs:** the Go module path (`github.com/philosowaffle/traggo`), UI links, README badges/images, GHCR namespace and release owner all point at the fork, and README/user docs now live in the repo (`docs/`). Remaining upstream references are the README logo URL (`raw.githubusercontent.com/traggo/logo`), README fork attribution/credits links to `traggo/server`, and the `traggo/server` origin credit in docs page footers.
- **Operations:** `/healthz` is a static 200 (no DB check; no `/readyz`), the scratch image has no shell/CA certificates and no `VOLUME` or non-root `USER`. There are no versioned migrations (startup AutoMigrate only; back up before upgrading; no rollback/downgrade; legacy plaintext tokens are deleted on upgrade). SQLite is the supported default and the only backend for statistics; Postgres and MySQL/MariaDB fresh-database startup, admin login and tag/timespan CRUD are smoke-tested in CI (Postgres 16 + MariaDB 11.4; MySQL ≥ 8.0 / MariaDB ≥ 10.11 required; Oracle MySQL 8 may hit error 1093 in `replaceTimeSpanTags`), while the regular unit tests run on SQLite. There are no backup scripts or log rotation in the binary.
- **Security/dependencies (summary; details in [architecture.md](./architecture.md#known-gaps)):** auth tokens are now stored as SHA-256 hashes, device expiry is enforced at auth time with a background cleanup sweep, failed logins are throttled per username in memory, logout revokes the device and clears the cookie, and cookies support `TRAGGO_COOKIE_FORCE_SECURE`. Remaining limitations: the login throttle is per-process in-memory (not shared across replicas and resets on restart), and token/cookie security still relies on TLS termination and a sane password. Go dependencies: `jinzhu/gorm v1.9.2` is held back on purpose (legacy GORM v1; v1.9.16 is the latest v1 patch and V2 is `gorm.io/gorm`); `kelseyhightower/envconfig v1.4.0` is an old release (2019). The 2026-12-24 dependency sweep brought the rest of the direct stack current (`lib/pq v1.12.3`, `go-sql-driver/mysql v1.11.0`, `mattn/go-sqlite3 v1.14.55` with bundled SQLite 3.55.0, `golang.org/x/crypto v0.62.0`, `golang.org/x/sys v0.51.0`, `golang.org/x/text v0.45.0`, `golang.org/x/tools v0.54.0`, `golang.org/x/mod v0.44.0`, `vektah/gqlparser/v2 v2.5.67`, `zerolog v1.35.1`, `magiconair/properties v1.19.0`), removed deprecated `google.golang.org/appengine` and `cloud.google.com/go`, and refreshed `jinzhu/inflection v1.0.0` / `jinzhu/now v1.0.1`; `govulncheck ./...` reports **No vulnerabilities found** (0 reachable, 0 module-level). The UI still runs React 16.12, TypeScript 3.7.2, MUI v4 and legacy Apollo/Tooling (now Vite 6.4.3 + Vitest 3; `moment` bumped to 2.31.0, `downshift` removed, `react-scripts` removed); `yarn audit` reports 163 vulnerability instances (105 unique advisories: 7 low, 44 moderate, 48 high, 6 critical) across 950 packages, concentrated in the dev toolchain (brace-expansion, undici, vite/tinypool, postcss/js-yaml/fast-uri/cross-spawn and similar; Vite has dev-server RCE advisories fixed in 6.4.6), with production-facing exposure still via `recharts`/`react-color` (lodash, d3-color), `moment` and `react-router` (path-to-regexp).
- **Upstream:** `traggo/server` was archived on 2026-11-29 (last release `v0.8.3`); some of its open modernization PRs (#254–#267) have been ported into the fork (Vite migration, auth hardening, health/timeouts, dependency bumps) while older UI core majors remain (React 16, MUI v4, TypeScript 3.7, legacy Apollo, TSLint). User-facing docs are now maintained in `docs/` instead of `traggo.net`.
