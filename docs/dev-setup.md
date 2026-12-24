# Dev setup

## Prerequisites

- Go 1.26 or newer (`go.mod` declares `go 1.26.0`; CI uses 1.27.x)
- Node 20 and Yarn 1 (classic)
- gcc and CGO enabled (needed for SQLite)
- GNU make and git
- Optional: Docker, only for `make release-snapshot`
- `$(go env GOPATH)/bin` on your `PATH` (for `goimports`)

## First-time setup

```bash
git clone https://github.com/philosowaffle/traggo.git && cd traggo
make download-tools
make install
make generate
NODE_OPTIONS=--openssl-legacy-provider make build-js
make lint
make test
```

- `make download-tools` installs `goimports` and downloads Go modules.
- `make install` downloads Go modules and installs UI dependencies with Yarn.
- `make generate` runs Go and UI GraphQL code generation and creates the gitignored `generated/` and `ui/src/gql/__generated__/` directories.
- `make build-js` creates `ui/build`, which `//go:embed` requires before any Go build or test.
- `NODE_OPTIONS=--openssl-legacy-provider` is needed on Node 17+ for the current `react-scripts`.
- `make lint` runs Go vet and the `goimports` check, plus UI format and lint checks.
- `make test` runs the Go tests with the race detector and the UI tests.

## Running locally

Start the backend:

```bash
go run .
```

It loads `.env.development`, which enables debug logging and an **in-memory** SQLite database whose data is lost on exit. To keep data, override the database connection:

```bash
TRAGGO_DATABASE_CONNECTION=data/traggo.db go run .
```

The default admin login is `admin` / `admin`.

Start the UI development server in another terminal:

```bash
cd ui && NODE_OPTIONS=--openssl-legacy-provider yarn start
```

It serves on port 3000 and proxies `/graphql` to port 3030.

To build a production-style binary locally:

```bash
make build-bin-local
```

This writes `./build/traggo-server`.

## Common tasks

| Command | Purpose |
| --- | --- |
| `make generate` | Regenerate GraphQL code after any `schema.graphql` or `ui/src/gql` change |
| `make format` | Format Go and UI files |
| `make lint` | Run Go vet/`goimports` checks and UI format/lint checks |
| `make test` | Run Go tests with `-race` plus UI tests |
| `make build-js` | Build the UI into `ui/build` |
| `make build-bin-local` | Build the UI, then a local binary at `./build/traggo-server` |
| `make release-snapshot` | Build snapshot release artifacts with goreleaser in Docker |

`make build` does nothing; use `make build-js` or `make build-bin-local` instead. See [Architecture](./architecture.md) for the codegen workflow.

## Troubleshooting

- `pattern build: no matching files found`: run `make build-js`.
- `ERR_OSSL_EVP_UNSUPPORTED`: set `NODE_OPTIONS=--openssl-legacy-provider`.
- `goimports: command not found`: add `$(go env GOPATH)/bin` to `PATH` and rerun `make download-tools`.
- CGO or `gcc` missing: install a C toolchain and make sure `CGO_ENABLED=1`.

---
_Traggo was created by [Jannis Mattheis](https://github.com/jmattheis) as [traggo/server](https://github.com/traggo/server). This page was written for the fork from the current code and is licensed under the [GPL-3.0](../LICENSE)._
