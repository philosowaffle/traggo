# Runbook

Operational guide for running, developing, building and releasing traggo.

Related docs: [design.md](./design.md) for product scope and domain concepts, [architecture.md](./architecture.md) for the package map, API, persistence and auth internals, [process.md](./process.md) for contributor conventions, [decisions/](./decisions/) for retroactive ADRs, and [CLAUDE.md](../CLAUDE.md) for agent-specific rules.

> Verification status (2026-12-24): the local setup, codegen, UI build, Go tests, sample-data seeder and binary/dev-server run below were executed on `master` (`aa94054`) with Go 1.26.12, Node 20.19.2, Yarn 1.22.22 and gcc 14.2 on Linux amd64. Docker was not available in the verification environment, so Docker and release commands are documented from the repository files and are marked unverified.

## Prerequisites

- **Go 1.26+** — `go.mod` declares `go 1.26.0`; CI uses Go `1.27.x` (`.github/workflows/build.yml`).
- **Node.js 20** — the version CI uses. There is no `.nvmrc` or `engines` pin.
- **Yarn 1** — `ui/yarn.lock` is a Yarn v1 lockfile and the Makefile invokes `yarn` directly. Yarn is not bundled with Node 20; install it with `npm install -g yarn@1.22.22` (or another Yarn 1 install). Do not use npm or Yarn Berry.
- **A C toolchain (`gcc`) with static libc support** — the SQLite driver uses CGO, `make build-bin-local` sets `CGO_ENABLED=1` and links with `-linkmode external -extldflags "-static"`.
- **`make`** — task runner.
- **`goimports`** — installed by `make download-tools` into `$(go env GOPATH)/bin`; that directory must be on `PATH` for `make lint-go`.
- **Docker** — optional; only needed for `docker-compose.yml`, `make release` and `make release-snapshot`.

## Local Setup

### From a clean clone

A clean clone cannot compile Go until the generated GraphQL code and the embedded UI build exist. Run these steps in order from the repository root:

```sh
git clone https://github.com/philosowaffle/traggo.git
cd traggo

make download-tools
make install
make generate
NODE_OPTIONS=--openssl-legacy-provider make build-js
```

What each step does:

1. `make download-tools` installs `goimports@v0.1.10` into `$(go env GOPATH)/bin` and runs `go mod download`. gqlgen is pinned as a Go `tool` in `go.mod` and is run later via `go tool gqlgen`; it is not installed as a standalone binary.
2. `make install` runs `go mod download` and `(cd ui && yarn)`. Peer-dependency warnings from the old UI packages are expected; installation succeeds. This is the slowest install step.
3. `make generate` runs `go tool gqlgen --verbose`, creating the gitignored `generated/gqlschema/generated.go` and `generated/gqlmodel/generated.go`, then `(cd ui && yarn generate)` (Apollo CLI codegen), writing 42 files into the gitignored `ui/src/gql/__generated__/`.
4. `NODE_OPTIONS=--openssl-legacy-provider make build-js` runs `(cd ui && yarn build)` (Create React App 3 / webpack 4) and produces `ui/build`. The legacy OpenSSL provider flag is required on Node 17+ for this old toolchain; CI sets it only for this step. `ui/build` is gitignored and is required by `//go:embed build` in `ui/serve.go`.

After those four commands, `go build ./...` and `go test ./...` compile and pass. Skipping `make generate` or `make build-js` is the most common clean-clone failure (see [Troubleshooting](#troubleshooting)).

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

In prod mode (`BuildMode=prod`), `.env*` files are searched next to the **executable** (here `./build/`), not the repository root, so `./build/.env*` files are not found unless placed there; pass `TRAGGO_*` environment variables or put a config file next to the binary. The default SQLite path `data/traggo.db` is relative to the working directory where you start the process.

### Frontend dev server

Run the Go backend on port 3030 in one terminal and the CRA dev server in another:

```sh
go run .
cd ui && NODE_OPTIONS=--openssl-legacy-provider yarn start
```

`yarn start` serves the UI on port 3000 and proxies non-HTML requests (including `/graphql`) to `http://localhost:3030` (`ui/package.json` `proxy`). Open <http://localhost:3000>.

### Database options

- **SQLite (supported):** `TRAGGO_DATABASE_DIALECT=sqlite3`, default `TRAGGO_DATABASE_CONNECTION=data/traggo.db`. The parent directory is created automatically. SQLite is forced to one connection with `PRAGMA foreign_keys = ON`.
- **MySQL / PostgreSQL (dialects imported but unverified):** `database/database.go` blank-imports both drivers, but the statistics SQL is SQLite-specific (`julianday`, CTEs), every test runs on SQLite, and `.env.sample` documents only `sqlite3`. Do not rely on MySQL/PostgreSQL in production without verifying and fixing those paths first.
- **In-memory (development):** the tracked `.env.development` sets `file::memory:?mode=memory&cache=shared`.

### Sample data

```sh
go run ./hack/datagen -from now/d -to now
```

`hack/datagen` is a standalone seeder (not wired into the Makefile). It creates a SQLite file named `data.db` in the current directory with an `admin` / `admin` user, tag definitions and random time spans between `-from` and `-to` (defaults `now/y` and `now`). Run the app against it with `TRAGGO_DATABASE_CONNECTION=data.db go run .`. Delete `data.db` to reset; rerunning against an existing `data.db` fails on the unique admin username (the create panics). Note that `data.db` is not in `.gitignore`.

### What is currently broken or unverified

- `make build` prints `Nothing to be done for 'build'` — it is a declared `.PHONY` target with no recipe. Use `make build-js` and `make build-bin-local`.
- `docker/Dockerfile.dev` (used by `docker-compose.yml`) still uses `golang:1.18.1` and unpinned distro Node/npm; it is incompatible with the current `go.mod` and is unverified/likely broken.
- `make release` / `make release-snapshot` and the Docker tag-release path were not verified; see [Known gaps](#known-gaps).

## Configuration

Configuration is loaded by `config.Get` (`config/config.go`) via `envconfig` with prefix `TRAGGO_` and struct-tag defaults, layered over dotenv files loaded by `godotenv`.

### Environment variables

| Variable | Default | Description |
| --- | --- | --- |
| `TRAGGO_PORT` | `3030` | HTTP listen port. |
| `TRAGGO_LOG_LEVEL` | `info` | Log verbosity parsed by `zerolog.ParseLevel`: `trace`, `debug`, `info`, `warn`, `error`, `fatal`, `panic`, `disabled` or `nolevel` (numeric levels are also accepted). `.env.sample` documents the common `debug`–`panic` set. Invalid values fail startup. |
| `TRAGGO_DEFAULT_USER_NAME` | `admin` | Admin username created only when the users table is empty. |
| `TRAGGO_DEFAULT_USER_PASS` | `admin` | Password for that seeded admin (bcrypt-hashed on creation). Change it before the first start in production. |
| `TRAGGO_PASS_STRENGTH` | `10` | bcrypt cost used when hashing new passwords. |
| `TRAGGO_DATABASE_DIALECT` | `sqlite3` | GORM dialect. Only `sqlite3` is supported; `mysql`/`postgres` drivers are imported but unverified. |
| `TRAGGO_DATABASE_CONNECTION` | `data/traggo.db` | SQLite file path or DSN. Parent directory is created automatically. |
| `TRAGGO_GRAPHQL_MAX_BODY_BYTES` | `262144` | Maximum GraphQL request body size in bytes (256 KiB). Larger requests get HTTP 413 with error code `REQUEST_BODY_TOO_LARGE`. Must be greater than `0`; invalid values exit at startup. |
| `TRAGGO_GRAPHQL_COMPLEXITY_LIMIT` | `500` | Fixed GraphQL query complexity limit; each requested field (including aliases) adds to it. `0` disables the limit. Must be `0` or greater. |

Additional GraphQL limit: the gqlgen parser token limit is fixed at `10000` in `graphql/handler.go` and is not configurable.

`.env.sample` documents all nine variables with the same defaults. Validation: `TRAGGO_GRAPHQL_MAX_BODY_BYTES <= 0` or `TRAGGO_GRAPHQL_COMPLEXITY_LIMIT < 0` (and unparseable values) produce fatal config errors and the process exits with code 1.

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
| `make build-js` | `(cd ui && yarn build)` — builds the SPA into `ui/build`; set `NODE_OPTIONS=--openssl-legacy-provider` on Node 17+. |
| `make pre-build` | Depends on `build-js`. |
| `make build-bin-local` | Depends on `pre-build`; runs `CGO_ENABLED=1 go build -a -ldflags '${LD_FLAGS}' -tags '${TAGS}' -o ./build/traggo-server`. |
| `make test` | `make test-go` + `make test-js`. |
| `make test-go` | `go test --race -coverprofile=coverage.txt -covermode=atomic ./...` (writes gitignored `coverage.txt`). |
| `make test-js` | `(cd ui && CI=true yarn test)`. |
| `make lint` | `make lint-go` + `make lint-js`. |
| `make lint-go` | `go vet ./...` and `goimports -l` over all Go files except `vendor/`. |
| `make lint-js` | `(cd ui && yarn format:check)` then `(cd ui && yarn lint:check)`. |
| `make format` | `make format-go` (`goimports -w`) + `make format-js` (`cd ui && yarn format`). |
| `make license-dir` | Creates `build/license/`. |
| `make release` / `make release-snapshot` | Builds `docker/Dockerfile.build` (goreleaser-cross) and runs goreleaser in Docker; see [Releases](#releases). Unverified. |
| `make build` | **No-op:** declared `.PHONY` at the end of `Makefile` with no recipe. Do not use. |

### Build details

- **Tags:** `netgo osusergo sqlite_omit_load_extension` (`Makefile` `TAGS`).
- **Link flags:** `-s -w -linkmode external -extldflags "-static"` plus `-X main.BuildDate=... -X main.BuildMode=prod -X main.BuildCommit=... -X main.BuildVersion=...`.
- **CGO:** `CGO_ENABLED=1` is required for `mattn/go-sqlite3`.
- **Version:** `VERSION=$(shell git describe --tags --abbrev=0 | cut -c 2-)`. The fork currently has no tags on GitHub (tags/releases were not created after forking; a fresh clone has none), so on a fresh clone `git describe` prints `fatal: No names found, cannot describe anything.` and the version is empty. Local checkouts that still carry inherited upstream tags report `v0.8.3` → `0.8.3`. Build metadata is exposed by the GraphQL `version { name commit buildDate }` query.
- **Generated files:** `generated/` and `ui/src/gql/__generated__/` are gitignored build artifacts. Never edit them by hand; rerun `make generate` after changing `schema.graphql` or `ui/src/gql/*.ts`. See [architecture.md](./architecture.md#adding-a-field-end-to-end) for the schema → resolver → UI workflow.
- **UI build requirements:** `ui/build` must exist before any Go compile because `ui/serve.go` embeds it. `make build-bin-local` rebuilds the UI every time via `pre-build` (`build-js`); to compile Go repeatedly without rebuilding the UI, run the `go build` command directly after `ui/build` exists.

## Tests

- **Go:** `make test-go` runs `go test --race -coverprofile=coverage.txt -covermode=atomic ./...`; plain `go test ./...` also works once generated code and `ui/build` exist. Unit tests sit beside the code (`*_test.go` in each package) and use `testify`. Shared helpers live under `test/`: `test.InMemoryDB(t)` opens an in-memory SQLite DB and runs migrations, `test.Database` / `test.UserWithDatabase` build fixtures, `test/fake` supplies auth contexts, and `test.NewLogger` captures zerolog output.
- **UI:** `make test-js` runs `(cd ui && CI=true yarn test)` (Jest via react-scripts; `CI=true` avoids watch mode). Only `ui/src/utils/time.test.ts` exists today.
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

Image tags produced by `.goreleaser.yml`: `ghcr.io/philosowaffle/traggo:latest`, `ghcr.io/philosowaffle/traggo:<version>`, and per-arch tags `amd64-latest` / `amd64-<version>`, `arm64-latest` / `arm64-<version>`, `armv7-latest` / `armv7-<version>` (multi-arch manifests for `latest` and `<version>`).

Runtime image (`docker/Dockerfile`, used by goreleaser after building the binary in `.goreleaser.yml`):

- `FROM scratch`, `WORKDIR /opt/traggo`, `COPY traggo /opt/traggo`, `EXPOSE 3030`, `ENTRYPOINT ["./traggo"]`.
- The UI is already embedded in the `traggo` binary. There is no shell, no package manager, no curl/wget, no CA certificates, no `USER` (runs as root), no `VOLUME` and no `HEALTHCHECK`. This matters for health checks and debugging (see [Deployment and data](#deployment-and-data)).

### Dev image / Docker Compose

`docker-compose.yml` builds `docker/Dockerfile.dev` and runs it with `TRAGGO_DEFAULT_USER_NAME=admin`, `TRAGGO_DEFAULT_USER_PASS=admin`, `TRAGGO_LOG_LEVEL=debug`, port `3030:3030`, and volume `.traggodata:/opt/traggo/data`.

`docker/Dockerfile.dev` is **stale and unverified**: it uses `FROM golang:1.18.1`, apt-installs unpinned `nodejs`/`npm` plus global `yarn`, and runs `make download-tools install generate build-bin-local` without `NODE_OPTIONS=--openssl-legacy-provider`. With `go.mod` requiring Go 1.26 it is expected to fail; Docker was unavailable in the verification environment, so this path was not run. The compose file also contains the obsolete top-level `version: "3.9"` key, and `.traggodata/` is not in `.gitignore`.

## Deployment and data

### Run options

- **Docker (recommended when a release exists):** run the GHCR image with a persistent volume mounted at `/opt/traggo/data`; pass `TRAGGO_*` environment variables. Because the image is `scratch`, all startup/stop behavior depends on the binary itself (see health and shutdown notes below). No fork release or image has been published yet as of 2026-12-24.
- **Binary:** release archives are named `traggo_<version>_<os>_<arch>` and contain the statically linked `traggo` binary plus `LICENSE`, `README.md` and `.env.sample`; Windows uses `.zip`. Targets are linux amd64, linux armv7 (`armhf`), linux arm64 and windows amd64. There is no install script, systemd unit or distro package in the repository. Run `./traggo` with `TRAGGO_*` env vars or config files next to the executable (prod mode).
- **Local binary:** `make build-bin-local` outputs `./build/traggo-server` (see [Local Setup](#local-setup)).

### Data, volumes and backup

- The default SQLite file is `data/traggo.db` relative to the process working directory; missing parent directories are created automatically with mode `0777`.
- In the scratch image `WORKDIR` is `/opt/traggo`, so the effective default database path is `/opt/traggo/data/traggo.db`. Mount a host directory or named volume at `/opt/traggo/data`; the README example uses `-v ./traggodata:/opt/traggo/data` and compose mounts `.traggodata:/opt/traggo/data`.
- **Backup:** there is no built-in backup tooling. For SQLite, back up the database file together with the volume:
  - Stop the process first (send SIGINT; see shutdown notes) and copy `traggo.db`, or
  - Use SQLite's online backup: `sqlite3 /opt/traggo/data/traggo.db ".backup '/backup/traggo-$(date +%F).db'"` (a `sqlite3` CLI is not included in the scratch image; run it from the host against the mounted file).
  - With Docker, copy the file out of the mounted volume or container (`docker cp`), and back up the whole data volume directory.
- **Upgrades:** back up the SQLite database before upgrading. There are no versioned migrations; every startup runs GORM `AutoMigrate(model.All()...)`, which only adds missing tables/columns/indexes and provides no rollback, version tracking or downgrade path. Test upgrades against a copy of the data first.

### Health checks, shutdown and logs

- **No health endpoint:** `/healthz` and `/readyz` do not exist (`GET /healthz` returns 404). There is no `/metrics` endpoint or Docker `HEALTHCHECK`.
  - Liveness/readiness check: `GET /` returns `200` with the embedded `index.html`.
  - Version check (no auth required): `curl -fsS -X POST -H 'Content-Type: application/json' -d '{"query":"{ version { name commit buildDate } }"}' http://localhost:3030/graphql`.
- **Playground:** a `GET /graphql` request with `Accept: text/html` and without `application/json` serves the gqlgen Playground; otherwise `/graphql` handles GraphQL GET/POST.
- **Graceful shutdown:** the server traps `SIGINT` (`os.Interrupt`) only, with a 2-second shutdown timeout (`server/server.go`). `SIGTERM` is not trapped. In Docker, `docker stop` sends `SIGTERM`, so the process is not shut down gracefully and may be killed after the container grace period; use `docker kill -s INT <container>` when a graceful stop matters. The HTTP server sets no read/write/idle timeouts.
- **Logging:** zerolog console output to stdout at `TRAGGO_LOG_LEVEL`. Startup logs version, commit, build date and build mode. At `debug`, SQL statements are logged (with `[]byte` values redacted as `<binary>`) and GraphQL queries are logged with `pass` values redacted and long queries truncated. There is no log rotation in the binary; use the container runtime or a service manager.
- **Auth/session notes:** device tokens are accepted via `Authorization: traggo <token>`, the `traggo` cookie, or a `token` query/form value. The cookie now sets `Path=/`, `HttpOnly`, `SameSite=Lax`, and `Secure` when the request is TLS or carries `X-Forwarded-Proto: https`. Devices expire by type (`ShortExpiry` 1h, `LongExpiry` 30d, `NoExpiry` 1y) and a 10-minute cleanup goroutine deletes expired non-`NoExpiry` devices, so expiry is sweep-based rather than checked per request. Admin devices may send `X-Traggo-Impersonate: <userID>`. There is no login rate limiting, tokens are stored plaintext in the database, and there is no logout mutation (the UI calls `removeCurrentDevice`). Default admin credentials are only applied when the users table is empty; changing the env vars later does not change an existing user.
- **GraphQL limits:** requests over `TRAGGO_GRAPHQL_MAX_BODY_BYTES` get HTTP 413 (`REQUEST_BODY_TOO_LARGE`); queries over `TRAGGO_GRAPHQL_COMPLEXITY_LIMIT` are rejected; the parser token limit is fixed at 10000.

## Releases

### How releases work today

- Versioning is manual SemVer tags (`vX.Y.Z`); the Makefile strips the leading `v` for `BuildVersion`.
- Pushing a tag matching `refs/tags/v*` triggers `.github/workflows/build.yml`: it runs the normal download/install/generate/build-js/lint/test steps, logs in to `ghcr.io` via `docker/login-action@v4` using `GITHUB_TOKEN`, then runs `make release`. The workflow job has `contents: write` (GitHub Release) and `packages: write` (GHCR).
- `make release` builds `docker/Dockerfile.build` (`ghcr.io/goreleaser/goreleaser-cross:v1.27.0`) and runs `goreleaser release --skip=validate --clean` inside Docker with the repo mounted and the host Docker socket available.
- `.goreleaser.yml` (config `version: 2`) builds linux amd64/armv7/arm64 and windows amd64 binaries, archives (`traggo_<version>_<os>_<arch>`, zip for Windows), and buildx Docker images/manifests pushed to `ghcr.io/philosowaffle/traggo:*`. The GitHub release is created under `philosowaffle/traggo`. Checksums and changelog generation are disabled (`checksum.disable: true`, `changelog.disable: true`); release notes are written by hand.
- `make release-snapshot` runs the same Docker toolchain with `--clean --snapshot` for a local dry run (requires Docker daemon, Docker socket and `GITHUB_TOKEN`).
- Current state: the fork has no tags and no releases, and the tag-release path has not been exercised. A fresh clone also has no tags, so `make VERSION` yields an empty version until a `v*` tag exists. Local checkouts that still carry inherited upstream tags report `v0.8.3`.
- Release automation conventions from the team standard — release-on-merge from `master`, a Conventional Commits PR check, squash-only merges plus type labels, changelog generation and golangci-lint — are **(target)** conventions, not current behavior. See [process.md](./process.md).

## CI

- The only repo-authored workflow is `.github/workflows/build.yml`; it triggers on every `push` and `pull_request`.
- Job `build` runs on `ubuntu-latest` with `contents: write` and `packages: write`:
  1. `actions/checkout@v5` with `fetch-depth: 0`
  2. `actions/setup-go@v6` (`go-version: 1.27.x`)
  3. `actions/setup-node@v6` (`node-version: '20'`)
  4. `make download-tools`
  5. `make install`
  6. `make generate`
  7. `make build-js` with `NODE_OPTIONS: --openssl-legacy-provider`
  8. `make lint`
  9. `make test`
  10. If `github.ref` starts with `refs/tags/v`: `docker/login-action@v4` to `ghcr.io` (`github.actor` / `GITHUB_TOKEN`)
  11. If `github.ref` starts with `refs/tags/v`: `make release` with `GITHUB_TOKEN`
- The workflow is active on the fork and recent push and pull-request runs completed successfully (observed 2026-12-24 via the GitHub Actions API). The tag-release branch has not run yet.
- Known limitations: `make lint` is weakly gating (`goimports -l` exits 0 even when it reports files), and CI Go is `1.27.x` while `go.mod` declares `1.26.0`.
- The repository has no PR template, CODEOWNERS, Dependabot config, PR-title/Conventional Commits check, label check or separate release workflow. `.github/` contains three issue templates (`bug_report.md`, `feature_request.md`, `questions.md`), `FUNDING.yml` and screenshots. GitHub's dynamic CodeQL and Dependabot workflows are also enabled on the fork.

## Troubleshooting

| Symptom | Cause / fix |
| --- | --- |
| `ui/serve.go:14:12: pattern build: no matching files found` when running `go build` or `go test` | `ui/build` is missing (gitignored). Run `NODE_OPTIONS=--openssl-legacy-provider make build-js` first. A placeholder `ui/build` lets the backend compile but the server panics at startup in `ui.Register` because `index.html`/assets are missing, so build the real UI. |
| `cannot find package ".../generated/gqlschema"` or missing `generated/` directory | Run `make download-tools` then `make generate` (or `make generate-go`). `generated/` is gitignored. |
| `yarn: command not found` | Yarn 1 is not bundled with Node 20. Install it (`npm install -g yarn@1.22.22`) or provide a Yarn 1 binary on `PATH`. |
| `error:0308010C:digital envelope routines::unsupported` / `ERR_OSSL_EVP_UNSUPPORTED` during UI build or `yarn start` | Old CRA/webpack on Node 17+. Prefix with `NODE_OPTIONS=--openssl-legacy-provider`. |
| `go: go.mod requires go >= 1.26.0` or `unknown command: go tool gqlgen` | Use Go 1.26+ (CI uses 1.27.x). |
| `gqlgen: command not found` | gqlgen is no longer installed globally; run `make generate-go` (`go tool gqlgen`) after `go mod download`/`make download-tools`. |
| `goimports: command not found` during lint | Run `make download-tools` and add `$(go env GOPATH)/bin` to `PATH`. |
| `make build` prints `Nothing to be done for 'build'` | There is no `build` recipe. Use `make build-js` and `make build-bin-local`. |
| Local data disappears after restart | Dev mode loads `.env.development`, which selects in-memory SQLite. Set `TRAGGO_DATABASE_CONNECTION=data/traggo.db` (env overrides files). |
| Changing `TRAGGO_DEFAULT_USER_NAME`/`PASS` has no effect | The default admin is only seeded when the users table is empty. Manage users in the UI/admin API, or reset the database during local development. |
| `make lint-go` prints many files but exits 0 | `goimports -l` is non-gating and `goimports@v0.1.10` is old. Run `make format-go` to fix; `go vet` is the actual failure gate. |
| `make install` prints peer-dependency warnings | Expected with the old React/Apollo/MUI packages; installation still succeeds. |
| `make generate-js` / `yarn build` fails with missing modules | Run `make install` (or `make install-js`) first; `ui/node_modules` must exist and codegen output must be generated. |
| `docker compose up --build` fails in the Go build stage | `docker/Dockerfile.dev` is stale (Go 1.18.1, old Node, no `NODE_OPTIONS`) and was unverified. Build locally instead, or use a release image once one exists. |
| `docker stop` takes the full grace period / exit 137 | Only SIGINT is trapped. Use `docker kill -s INT <container>` for graceful shutdown. |
| A `/healthz` probe gets 404 | There is no health endpoint. Probe `GET /` or run the anonymous `version` GraphQL query. |
| Local build reports version `""` or no `BuildVersion` | A fresh fork clone has no tags, so `git describe --tags --abbrev=0` fails and `VERSION` is empty. Tag a release or pass ldflags explicitly. |
| `make release` / `make release-snapshot` fails | Requires a working Docker daemon, host Docker socket access and `GITHUB_TOKEN`; the goreleaser-cross path has not been verified on the fork. |

## Known gaps

- **Local build:** a clean clone needs `make download-tools install generate build-js` before `go build`/`go test` compile; `make build` is a no-op; there is no `make ci`; Node/Yarn are unpinned (no `.nvmrc`/`engines`/`packageManager`); `.gitignore` omits `.env.local`, `.traggodata/`, `data/` and `*.db`. The fork has no tags, so `make VERSION` is empty on a fresh clone (local checkouts carrying upstream tags show the inherited `v0.8.3`).
- **Docker and release path:** `docker/Dockerfile.dev` is stale (Go 1.18.1 vs `go.mod` 1.26.0, unpinned distro Node/npm, missing `NODE_OPTIONS`) and unverified; `docker-compose.yml` has the obsolete `version` key. `make release` / `make release-snapshot` (goreleaser-cross v1.27.0 in Docker) have not been exercised on the fork, no fork release or tag exists yet, and checksums/changelog are disabled. CI's tag-release branch has not run. `.goreleaser.yml` and the GHCR namespace point at `ghcr.io/philosowaffle/traggo`, and the Go module path is `github.com/philosowaffle/traggo`.
- **Fork identity / docs:** UI links (Source Code, Bug Tracker, header version/release link), README badges/images and Docker/GHCR naming now point at the fork. The remaining upstream-facing surface is user documentation: README terminology, install, configuration and dev-setup links still point to `traggo.net`, the archived upstream user guide; README also links the upstream logo and credits/references `traggo/server` for attribution.
- **Process conventions (all target):** release-on-merge from `master`, Conventional Commits PR check, squash-only merges with type labels, changelog generation and golangci-lint are not adopted yet. There is no PR template, CODEOWNERS or Dependabot config; TSLint is deprecated.
- **Operations:** no health endpoint (`/healthz` returns 404), no Docker `HEALTHCHECK`/`VOLUME`/`USER`, scratch image has no shell or CA certificates, SIGINT-only shutdown with a 2-second timeout, SIGTERM is not trapped, and the HTTP server sets no timeouts. There are no versioned migrations (startup AutoMigrate only; back up before upgrading and no rollback/downgrade), MySQL/Postgres dialects are imported but unverified (statistics SQL is SQLite-specific and tests run only on SQLite), and there are no backup scripts or log rotation in the binary.
- **Security/dependencies (summary; details in [architecture.md](./architecture.md#known-gaps)):** auth tokens are stored plaintext, there is no login rate limiting, device expiry relies on the 10-minute cleanup sweep, and there is no logout mutation. Go dependencies include legacy `jinzhu/gorm v1.9.2`, old `go-sqlite3 v1.10.0` bundling SQLite 3.25.2, and 17 module-level `govulncheck` advisories in `golang.org/x/crypto` (0 reachable from called code). The UI is far behind current majors (React 16, CRA 3, TypeScript 3.7, MUI v4, legacy Apollo) with 315 unique `yarn audit` advisories (301 dev-only, 7 prod-only, 7 both; e.g. `moment`, `lodash` via `recharts`/`react-color`, `d3-color`, `path-to-regexp`).
- **Upstream:** `traggo/server` was archived on 2026-11-29 (last release `v0.8.3`); its open modernization PR series #254–#267 is available as reference but not adopted, and the upstream user docs at `traggo.net` remain the linked user documentation.
