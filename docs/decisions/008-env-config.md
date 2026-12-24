# 008 — Configuration via environment variables and layered .env files

**Date:** 2026-12-24
**Status:** Accepted (retroactive)

## Context

Traggo is deployed as a container image or a single binary across varied self-hosted environments. Operators need zero-flag startup and a simple way to configure the default admin, port, database, and logging, both in Docker environment variables and local development files.

## Decision

Load all configuration through `config.Get` (`config/config.go`) using `envconfig` with the prefix `traggo` (`TRAGGO_*`) and struct-tag defaults, layered over dotenv files loaded by `godotenv`.

- File search order: `.env.development.local`, `.env.development`, `.env.local`, `.env` relative to the working directory in dev mode (or the executable directory in prod mode), then `~/.config/traggo/server.ini`, then `/etc/traggo/server.ini`.
- Existing process environment variables override file values.
- The surface is nine variables with defaults: `TRAGGO_PORT` (`3030`), `TRAGGO_LOG_LEVEL` (`info`), `TRAGGO_DEFAULT_USER_NAME` (`admin`), `TRAGGO_DEFAULT_USER_PASS` (`admin`), `TRAGGO_PASS_STRENGTH` (`10`), `TRAGGO_DATABASE_DIALECT` (`sqlite3`), `TRAGGO_DATABASE_CONNECTION` (`data/traggo.db`), `TRAGGO_GRAPHQL_MAX_BODY_BYTES` (`262144`), and `TRAGGO_GRAPHQL_COMPLEXITY_LIMIT` (`500`; `0` disables the limit).
- `.env.sample` documents the variables; `.env.development` is tracked and sets debug logging plus in-memory SQLite for development. Build mode defaults to `dev` and is set to `prod` by Makefile ldflags.
- Parse/validation errors are collected as `FutureLog` entries and emitted after logging is initialized; fatal errors exit with code 1.

## Consequences

- Containers and binaries need no CLI flags or config file; all common settings are env vars with sensible defaults.
- Precedence is implicit: process env wins over `.env*` files, prod reads files relative to the executable instead of the working directory, and `.ini` file names actually hold dotenv `KEY=VALUE` content.
- Secrets such as the default admin password can be injected through the environment, while the tracked `.env.development` and `.env.sample` remain non-secret examples.
- Changing configuration requires adding a field with a default in `config.Config`, validating it in `Get` if needed, updating `.env.sample`, and covering it with tests; the architecture doc and runbook must stay in sync.
