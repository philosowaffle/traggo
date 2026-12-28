# 006 — Tag-based domain with string-key binding and denormalized dashboard config

**Date:** 2026-12-24
**Status:** Accepted (retroactive)

## Context

Traggo's product model is deliberately built on tags rather than tasks or projects: users attach arbitrary key/value tags to time spans and configure dashboards that group and filter by those tags. The schema needed to stay flexible while supporting per-user tag colours and dashboard charts over tag keys.

## Decision

Store tags as string key/value pairs bound by key name in application code, and denormalize dashboard configuration onto rows.

- `TimeSpanTag` rows hold `TimeSpanID`, `Key`, and `StringValue` with no foreign key to `TagDefinition`.
- `TagDefinition` records per-user `Key` and `Color`; `Usages` is computed (`gorm:"-"`). Uniqueness of `(UserID, Key)`, lowercasing, space validation, duplicate-tag checks, and known-tag checks are enforced in resolver code (`timespan/tagcheck.go`, `tag/create.go`). Since FOUND-150, duplicate-tag checks are per `key:value` pair rather than per key, so a time span may have several distinct values for one key; there is still no database constraint against exact duplicate rows.
- Renaming a tag cascades in a transaction through `TagDefinition`, `TimeSpanTag.Key`, and the comma-separated `DashboardEntry.Keys` strings (`tag/update.go`). Deleting a tag removes its span tags and is blocked while a dashboard entry references the key (`tag/remove.go`).
- Dashboard entries store `Keys` as a comma-separated string, relative/static range strings, `RangeID` (or `-1` for inline ranges), tag filters as include/exclude rows (`DashboardTagFilter`), and desktop/mobile positions as JSON strings (`dashboard/convert/position.go`).

## Consequences

- New tag types and dashboard capabilities need no schema migration; tags remain flexible and user-defined.
- Referential integrity is application-enforced and stringly typed: every rename/delete path must update or check all copies (tag definitions, span tags, dashboard keys), and a missed path can leave dangling strings.
- Dashboard entries cannot rely on database foreign keys for tags or combo keys; resolving a dashboard requires code that splits keys and maps filters.
- Dashboards load related entries, filters, and ranges with GORM preloads (`dashboard/get.go`), keeping reads simple at the cost of denormalized writes.
