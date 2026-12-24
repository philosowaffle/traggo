# 007 — SQL-computed statistics with configurable intervals

**Date:** 2026-12-24
**Status:** Accepted (retroactive)

## Context

Dashboards and charts need time-spent totals per tag key/value across one or more date ranges, optionally split into hourly/daily/weekly/monthly/yearly buckets. The same data is used for relative ranges such as "this week" and "last month", which depend on the user's first day of the week setting.

## Decision

Compute statistics in SQL over the time-span tables rather than loading spans into Go.

- `stats(ranges, tags, excludeTags, requireTags)` builds one query with a CTE of range pairs, joins `time_span_tags` and a filtered `time_spans` subquery, and sums clipped durations grouped by query range, tag key, and value (`statistics/summary.go`). Durations use SQLite `julianday(...)` and `round(..., 0)`.
- `stats2(now, stats)` parses a relative/static range via `time.ParseRange` using `go-timemath` and the user's `FirstDayOfTheWeek` / `LastDayOfTheWeek`, expands it into interval buckets (`time/range.go`), and delegates to `stats` (`statistics/summary2.go`).
- Results fill in empty ranges and missing tag combinations in Go so charts receive consistent buckets (`fillEmptyRanges`, `fillEmptyTags`).

## Consequences

- One query handles arbitrary numbers of ranges and intervals, and range clipping happens at the database boundary, which keeps large data sets manageable.
- The SQL is SQLite-specific (`julianday`, `WITH ... (VALUES ...)`, `round`), which is the main reason MySQL/Postgres are unverified/supported-only-on-paper.
- Interval bucketing and range boundary semantics are subtle (week start/end from user settings, inclusive ranges, second rounding); changes need careful tests, and all existing tests run against SQLite only.
- Statistics behavior is coupled to the dual time columns (`start_user_time` / `end_user_time`) and to tag key strings, so changing tag or time storage also affects these queries.
