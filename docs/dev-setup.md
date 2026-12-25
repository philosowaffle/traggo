# Dev setup

## Prerequisites

- Go 1.26 or newer (`go.mod` declares `go 1.26.0`; CI uses 1.27.x)
- Node 20 and Yarn 1 (classic)
- gcc and CGO enabled (needed for SQLite)
- GNU make and git
- Optional: Docker, only for `make release-snapshot`

## First-time setup

The fastest path is one command:

```bash
git clone https://github.com/philosowaffle/traggo.git && cd traggo
make ci
```

`make ci` runs `make setup` (`download-tools`, `install`, `generate-js`), then
`verify-generated`, `lint`, `test`, `build`, and leaves the real UI embedded in
`./build/traggo-server`. To run the steps by hand:

```bash
make download-tools
make install
make generate
make build-js
make lint
make test
make build
```

- `make download-tools` runs `go mod download`. gqlgen v0.17.98 and `goimports` are
  pinned as Go `tool` dependencies in `go.mod`; nothing is installed into
  `$(go env GOPATH)/bin`.
- `make install` downloads Go modules and installs UI dependencies with Yarn.
- `make generate` runs Go codegen (`go tool gqlgen`) and UI codegen (Apollo CLI,
  writing 42 files into gitignored `ui/src/gql/__generated__/`). `generated/` is
  committed; run `make generate-go` after changing `schema.graphql` and commit the
  result (`make verify-generated` checks it).
- `make build-js` builds the Vite SPA into `ui/build`, which the `-tags ui` embed
  (`ui/embed_ui.go`) requires. Plain `go build ./...` and `go test ./...` use
  `ui/placeholder` and need no `ui/build`.
- `make lint` runs `go vet` plus the `go tool goimports` check, plus UI format and lint
  checks.
- `make test` runs the Go tests with the race detector and the UI Vitest suite.
- `make build` builds the UI and then `./build/traggo-server` with the real UI
  embedded. `make build-bin-local` is an alias for it.

## Running locally

Start the backend:

```bash
go run .
```

It loads `.env.development`, which enables debug logging and an **in-memory** SQLite
database whose data is lost on exit. To keep data, override the database connection:

```bash
TRAGGO_DATABASE_CONNECTION=data/traggo.db go run .
```

`go run .` uses the placeholder UI page unless built with `-tags ui`. For UI
development, run the Vite dev server alongside the backend. The default admin login is
`admin` / `admin`.

Start the UI development server in another terminal:

```bash
cd ui && yarn start
```

It serves on port **5173** and proxies `/graphql` and `/auth` to `http://localhost:3030`
(`ui/vite.config.ts`). `NODE_OPTIONS=--openssl-legacy-provider` is not needed with
Vite. Generated GraphQL types must exist before `yarn start`, `yarn build`, or
type-checking: run `make generate-js` (after `make install`).

To build a production-style binary locally:

```bash
make build
```

This writes `./build/traggo-server` with the real UI embedded.

## Running the Postgres/MySQL smoke test locally

The SQLite test suite is the default. The startup and tag/timespan CRUD smoke test for
Postgres and MariaDB is gated by environment variables and skipped when they are unset.

Start the databases with the same images and credentials as CI:

```bash
docker run -d --name traggo-postgres -e POSTGRES_USER=traggo -e POSTGRES_PASSWORD=traggo -e POSTGRES_DB=traggo -p 127.0.0.1:5432:5432 postgres:16
docker run -d --name traggo-mysql -e MARIADB_USER=traggo -e MARIADB_PASSWORD=traggo -e MARIADB_DATABASE=traggo -e MARIADB_ROOT_PASSWORD=root -p 127.0.0.1:3306:3306 mariadb:11.4
```

Wait for both containers to be healthy (`pg_isready -U traggo`, `healthcheck.sh --connect --innodb_initialized`), then run:

```bash
export TRAGGO_TEST_POSTGRES_DSN='host=127.0.0.1 port=5432 user=traggo password=traggo dbname=traggo sslmode=disable'
export TRAGGO_TEST_MYSQL_DSN='traggo:traggo@tcp(127.0.0.1:3306)/traggo?charset=utf8mb4&parseTime=true&loc=UTC'
go test -race -v -run TestSmoke ./test/integration/
```

The containers are bound to `127.0.0.1` so they are not exposed beyond the local machine. Each test resets its target database before running. Remove the containers when done with `docker rm -f traggo-postgres traggo-mysql`.

## Common tasks

| Command | Purpose |
| --- | --- |
| `make ci` | Run setup, verify generated Go code, lint, test, and build `./build/traggo-server` with the real UI |
| `make generate` | Regenerate GraphQL code after any `schema.graphql` or `ui/src/gql` change |
| `make verify-generated` | Fail if `generated/` is out of date with `schema.graphql` |
| `make format` | Format Go and UI files |
| `make lint` | Run Go vet/`goimports` checks and UI format/lint checks |
| `make test` | Run Go tests with `-race` plus UI Vitest tests |
| `make build-js` | Build the UI into `ui/build` |
| `make build` | Build the UI, then a local binary at `./build/traggo-server` with the UI embedded |
| `make release-snapshot` | Build snapshot release artifacts with goreleaser in Docker |

See [Architecture](./architecture.md) for the codegen workflow and [runbook](./runbook.md) for operations.

## Troubleshooting

- `pattern build: no matching files found`: you are building with `-tags ui` (or `make build`) without `ui/build`; run `make build-js`.
- `Cannot find module '../gql/__generated__/...'` or missing generated TypeScript types: run `make generate-js` (after `make install`).
- `go: go.mod requires go >= 1.26.0` or `unknown command: go tool gqlgen`: use Go 1.26+ (CI uses 1.27.x).
- CGO or `gcc` missing: install a C toolchain and make sure `CGO_ENABLED=1`.
- `ERR_OSSL_EVP_UNSUPPORTED`: legacy CRA instruction; the current Vite build does not need `NODE_OPTIONS=--openssl-legacy-provider`.

---
_Traggo was created by [Jannis Mattheis](https://github.com/jmattheis) as [traggo/server](https://github.com/traggo/server). This page was written for the fork from the current code and is licensed under the [GPL-3.0](../LICENSE)._
