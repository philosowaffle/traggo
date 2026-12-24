# 005 — Dual time storage: UTC instant plus user wall-clock and offset

**Date:** 2026-12-24
**Status:** Accepted (retroactive)

## Context

Time tracking is inherently timezone-sensitive. Calendar views and daily statistics need day boundaries in the user's local time, while sorting, range queries, and API consumers need unambiguous instants. A time span may also be recorded in a timezone different from the one used when it is later viewed.

## Decision

Store each time span with both absolute and local representations (`model/timespan.go`):

- `StartUTC` / `EndUTC` hold UTC instants (`EndUTC` is NULL while a timer is running).
- `StartUserTime` / `EndUserTime` hold the wall-clock values without zone, used for local-day calendar and statistics boundaries.
- `OffsetUTC` records the span's original UTC offset in seconds; conversions back to API values use `time.FixedZone` (`timespan/convert.go`).
- The GraphQL `Time` scalar serializes and parses RFC3339 (`model/time.go`); the API returns times in the span's original offset. `oldStart` is computed on update and is not stored.

## Consequences

- Calendar/day queries can compare against user-local columns without loading a timezone database or converting query parameters per row; API responses still reconstruct the original local time.
- Every write must keep the duplicated columns and offset consistent; they are produced centrally by `timespanToInternal` / `timeSpanToExternal` and by the stop/update paths, so changes to time handling must go through those converters.
- Changing a span's timezone shifts the stored user-time columns; offset handling is fixed per span rather than re-derived from a tz database, which keeps old spans stable but means DST transitions are represented by stored offsets rather than recomputed locally.
- Statistics SQL compares `start_user_time` / `end_user_time` against range boundaries, so its semantics are tied to the stored wall-clock columns.
