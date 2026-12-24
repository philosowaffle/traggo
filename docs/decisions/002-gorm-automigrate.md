# 002 — GORM v1 with startup AutoMigrate and multi-dialect intent

**Date:** 2026-12-24
**Status:** Accepted (retroactive)

## Context

Traggo is self-hosted and needs a zero-setup persistence layer with a local SQLite default while leaving room for other databases used by some deployments. The original implementation chose GORM v1 and wanted optional MySQL/Postgres support.

## Decision

Use `github.com/jinzhu/gorm` v1.9.2 with GORM models in `model/` and the `model.All()` list as the schema registry.

- `database.New` blank-imports the sqlite3, mysql, and postgres dialects, so `TRAGGO_DATABASE_DIALECT` can select any of them.
- On every startup `database.New` runs `db.AutoMigrate(model.All()...)`; there are no versioned migration files. `model.All()` is dependency-ordered (`User` before `TagDefinition`) and migration errors abort startup.
- SQLite is configured with one open connection and `PRAGMA foreign_keys = ON`; other dialects use a 10-connection pool. A missing SQLite directory is created automatically.
- All unit tests use SQLite via `test.InMemoryDB`; an env-gated smoke test (`test/integration/smoke_test.go`, CI `db-smoke` job) runs fresh-database startup, admin login, and tag/timespan CRUD against Postgres 16 and MariaDB 11.4.
- `database.QuoteIdent` quotes reserved identifiers (`key`, `keys`) in raw SQL for the active dialect.

## Consequences

- Local setup needs no database server or migration step: pointing at a SQLite file and starting the binary creates or upgrades the schema.
- Schema changes require care on upgrades: AutoMigrate only adds missing tables/columns/indexes, cannot roll back, and has no version tracking, so backups are needed before upgrading. Startup also deletes legacy plaintext device tokens whose length is not 64 characters (`migrateDeviceTokens`), so affected users must log in again.
- MySQL/Postgres support covers fresh-database startup, admin login, and tag/timespan CRUD, smoke-tested in CI (FOUND-124, PR #32). Statistics remain SQLite-only: the statistics query uses SQLite-specific `julianday`, CTE, and `round` syntax (`statistics/summary.go`), and regular unit tests run only on SQLite. The docs treat SQLite as the supported path and MySQL/Postgres as smoke-tested CRUD backends without statistics. The MySQL driver requires MySQL ≥ 8.0 or MariaDB ≥ 10.11; Oracle MySQL 8 may still hit error 1093 in `replaceTimeSpanTags`.
- GORM v1 is legacy (v1.9.2, current development is `gorm.io/gorm` v2). The bundled `go-sqlite3` was bumped to v1.14.55 (SQLite 3.55.0) by the dependency sweep (FOUND-117, PR #30).
- Application code is responsible for referential rules that the schema does not enforce (for example string-keyed tags and dashboard config), so multi-step writes use explicit transactions.

## Amendments

**Amended (2026-12-24):** FOUND-124 (PR #32) fixed fresh Postgres/MySQL startup and MySQL tag queries, added dialect-aware identifier quoting, and added the CI `db-smoke` job for Postgres 16 and MariaDB 11.4. The statistics SQL is still SQLite-only, and regular unit tests still run on SQLite. The Go dependency sweep (FOUND-117, PR #30) bumped `mattn/go-sqlite3` to v1.14.55 (bundling SQLite 3.55.0); GORM stays at v1.9.2 on purpose. See Decision and Consequences above.
