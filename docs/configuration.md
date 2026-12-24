# Configuration

## Environment variables

| Variable | Default | Description |
| --- | --- | --- |
| `TRAGGO_PORT` | `3030` | HTTP listen port |
| `TRAGGO_LOG_LEVEL` | `info` | Log level parsed by `zerolog.ParseLevel`: `trace`, `debug`, `info`, `warn`, `error`, `fatal`, `panic`, `disabled`, or `nolevel` (numeric levels are also accepted); invalid values fail startup. `.env.sample` documents the common `debug`–`panic` set |
| `TRAGGO_DEFAULT_USER_NAME` | `admin` | Admin username created only when the users table is empty |
| `TRAGGO_DEFAULT_USER_PASS` | `admin` | Admin password created only when the users table is empty (bcrypt-hashed using `TRAGGO_PASS_STRENGTH`) |
| `TRAGGO_PASS_STRENGTH` | `10` | bcrypt cost for password hashing |
| `TRAGGO_DATABASE_DIALECT` | `sqlite3` | Database dialect: `sqlite3` (supported default), `postgres`, or `mysql`. Postgres and MySQL/MariaDB startup plus tag/timespan CRUD are smoke-tested in CI; statistics are still SQLite-only |
| `TRAGGO_DATABASE_CONNECTION` | `data/traggo.db` | SQLite file path or Postgres/MySQL DSN; the parent directory is created automatically for SQLite |
| `TRAGGO_GRAPHQL_MAX_BODY_BYTES` | `262144` | Maximum GraphQL request body size in bytes; larger requests get HTTP 413; must be greater than `0` or startup fails |
| `TRAGGO_GRAPHQL_COMPLEXITY_LIMIT` | `500` | Maximum GraphQL query complexity (each requested field, including aliases, adds to it); `0` disables the limit; must be `0` or greater or startup fails |
| `TRAGGO_COOKIE_FORCE_SECURE` | `false` | Force the `Secure` flag on the session cookie even when the request is not HTTPS |
| `TRAGGO_LOGIN_MAX_ATTEMPTS` | `10` | Maximum failed login attempts per username within `TRAGGO_LOGIN_ATTEMPT_WINDOW`; `0` disables throttling; must be `0` or greater or startup fails |
| `TRAGGO_LOGIN_ATTEMPT_WINDOW` | `15m` | Window for failed login throttling; must be greater than `0` or startup fails |
| `TRAGGO_READ_HEADER_TIMEOUT` | `5s` | HTTP server header read timeout; must be greater than `0` or startup fails |
| `TRAGGO_READ_TIMEOUT` | `30s` | HTTP server full-request read timeout; must be greater than `0` or startup fails |
| `TRAGGO_WRITE_TIMEOUT` | `60s` | HTTP server response write timeout; must be greater than `0` or startup fails |
| `TRAGGO_IDLE_TIMEOUT` | `120s` | HTTP keep-alive idle timeout; must be greater than `0` or startup fails |
| `TRAGGO_SHUTDOWN_TIMEOUT` | `5s` | Graceful shutdown drain timeout on SIGINT/SIGTERM; must be greater than `0` and stay below the container stop grace period (`docker stop` defaults to 10s) |

## Configuration files

Files are loaded in this order:

1. `.env.development.local`
2. `.env.development`
3. `.env.local`
4. `.env`
5. `~/.config/traggo/server.ini`
6. `/etc/traggo/server.ini`

All files use dotenv `KEY=VALUE` content, including the `.ini` files. The first four are resolved relative to the **binary's directory** in release builds and the **working directory** in development mode (`go run`).

Precedence: real environment variables win over every file, and a file earlier in the list wins over a later one. See [`.env.sample`](../.env.sample) for a commented template.

The tracked `.env.development` enables debug logging and in-memory SQLite for development. `.env.local` is not currently listed in `.gitignore`; avoid storing secrets there.

## Database

SQLite (`sqlite3`) is the supported default dialect. The connection value can be a file path or a SQLite DSN such as the in-memory `file::memory:?mode=memory&cache=shared` used by `.env.development`.

`postgres` and `mysql` are accepted dialect values with DSN connection strings. Fresh-database startup, admin login, and tag/timespan CRUD for Postgres and MySQL/MariaDB are covered by the CI smoke test (`test/integration/smoke_test.go`), but statistics (`statistics/summary.go`) are still SQLite-only. If MySQL is used, the driver requires MySQL ≥ 8.0 or MariaDB ≥ 10.11.

## Examples

Docker with a custom port, debug logging, and an absolute database path:

```bash
docker run -p 8080:8080 \
  -e TRAGGO_PORT=8080 \
  -e TRAGGO_LOG_LEVEL=debug \
  -e TRAGGO_DATABASE_CONNECTION=/opt/traggo/data/traggo.db \
  -v ./traggodata:/opt/traggo/data \
  ghcr.io/philosowaffle/traggo:latest
```

A `.env` file with the same settings:

```dotenv
TRAGGO_PORT=8080
TRAGGO_LOG_LEVEL=debug
TRAGGO_DATABASE_CONNECTION=/var/lib/traggo/traggo.db
```

---
_Traggo was created by [Jannis Mattheis](https://github.com/jmattheis) as [traggo/server](https://github.com/traggo/server). This page was written for the fork from the current code and is licensed under the [GPL-3.0](../LICENSE)._
