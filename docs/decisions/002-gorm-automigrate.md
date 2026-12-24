# 002 — GORM v1 with startup AutoMigrate and multi-dialect intent

**Date:** 2026-12-24
**Status:** Accepted (retroactive)

## Context

Traggo is self-hosted and needs a zero-setup persistence layer with a local SQLite default while leaving room for other databases used by some deployments. The original implementation chose GORM v1 and wanted optional MySQL/Postgres support.

## Decision

Use `github.com/jinzhu/gorm` v1.9.2 with GORM models in `model/` and the `model.All()` list as the schema registry.

- `database.New` blank-imports the sqlite3, mysql, and postgres dialects, so `TRAGGO_DATABASE_DIALECT` can select any of them.
- On every startup `database.New` runs `db.AutoMigrate(model.All()...)`; there are no versioned migration files.
- SQLite is configured with one open connection and `PRAGMA foreign_keys = ON`; other dialects use a 10-connection pool. A missing SQLite directory is created automatically.
- All tests use SQLite via `test.InMemoryDB`.

## Consequences

- Local setup needs no database server or migration step: pointing at a SQLite file and starting the binary creates or upgrades the schema.
- Schema changes require care on upgrades: AutoMigrate only adds missing tables/columns/indexes, cannot roll back, and has no version tracking, so backups are needed before upgrading.
- MySQL/Postgres support is nominal. The statistics query uses SQLite-specific `julianday`, CTE, and `round` syntax (`statistics/summary.go`), SQLite-only pragmas are applied, and no test runs on another database. The docs treat SQLite as the supported path and MySQL/Postgres as dialects imported but unverified.
- GORM v1 is legacy (v1.9.2, current development is `gorm.io/gorm` v2), and its bundled `go-sqlite3` v1.10.0 carries an old SQLite (3.25.2).
- Application code is responsible for referential rules that the schema does not enforce (for example string-keyed tags and dashboard config), so multi-step writes use explicit transactions.
