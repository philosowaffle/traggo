# 005 — Dual time storage: UTC instant plus user wall-clock and offset

**Date:** 2026-12-24
**Status:** Accepted (retroactive)

## Context

Time tracking is inherently timezone-sensitive. Calendar views and daily statistics need day boundaries in the user's local time, while sorting, range queries, and API consumers need unambiguous instants. A time span may also be recorded in a timezone different from the one used when it is later viewed.

## Decision

Store each time span with both absolute and local representations (`model/timespan.go`):

- `StartUTC` / `EndUTC` hold UTC instants (`EndUTC` is NULL while a timer is running).
- `StartUserTime` / `EndUserTime` hold wall-clock values without zone, used for local-day calendar and statistics boundaries.
- `OffsetUTC` records the span's original UTC offset in seconds; conversions back to API values use `time.FixedZone` (`timespan/convert.go`).
- The GraphQL `Time` scalar serializes and parses RFC3339 (`model/time.go`); the API returns times in the span's original offset. `oldStart` is computed on update and is not stored.

### Invariant

Each span has exactly one offset, `OffsetUTC`, taken from its start. Both user-time columns are wall-clock values in that offset, so for every row:

1. `start_user_time == wallclock(start_utc in FixedZone(offset_utc))`
2. `end_user_time == wallclock(end_utc in FixedZone(offset_utc))`, or both end columns are NULL (running timer)

"Wallclock" means the same Y-M-D h:m:s.ns fields tagged `time.UTC`, which is what `model.Time.OmitTimeZone` produces. Because both ends use the same offset, `end_user_time - start_user_time == end_utc - start_utc` holds on every row.

DST: a span started at 01:30 CEST and stopped at 02:10 CET is stored as 01:30 → 03:10 (+02:00), which is 1h40, the real elapsed time. Bucketing uses the start offset for the whole span; this is intended.

The `*_user_time` columns are not instants: they are zone-less wall clocks interpreted in `offset_utc` and must never be read as instants. Anyone who needs an instant reads `*_utc`. This keeps the storage portable (MySQL `DATETIME` has no zone, and GORM v1 writes SQLite times as UTC-tagged strings) and resolves upstream #221 as intentional; the API already returns `+02:00` via `StartInOffset` / `EndInOffset`.

## Repair migration

Existing rows written before the invariant was enforced are repaired automatically at startup by `migrateTimeSpanUserTimes` (`database/timespans.go`). It runs in one transaction, tracked by the one-shot schema marker `timespan-user-time-v1`, is idempotent even without the marker, and deletes nothing:

- For each row it derives the legacy start offset from `start_user_time - start_utc`. When that differs from `offset_utc` and is a whole number of minutes within ±14 hours, it sets `offset_utc` to the derived value; otherwise it logs a warning with the row id and leaves the row untouched.
- Ended rows get `end_user_time` recomputed from `end_utc` and the span's offset using `model.UserWallClock`.
- Only `offset_utc` and `end_user_time` are updated via `UpdateColumns`, so ids, tags and notes are never touched. Running timers keep NULL ends (they only get an offset repair if needed).
- Legacy rows whose `offset_utc` was 0 while `start_user_time` was local wall-clock will display in their original local offset in the API and UI instead of UTC; this corrects their times.

## Consequences

- Calendar/day queries can compare against user-local columns without loading a timezone database or converting query parameters per row; API responses still reconstruct the original local time.
- Every write must keep the duplicated columns and offset consistent through `model.TimeSpan.SetEnd` and `model.UserWallClock` (`model/timespan.go`): `timespanToInternal` (create, update, copy) and `stop.go` all set ends this way, so changes to time handling must go through those helpers/converters.
- Changing a span's timezone shifts the stored user-time columns; offset handling is fixed per span rather than re-derived from a tz database, which keeps old spans stable but means DST transitions are represented by stored offsets rather than recomputed locally.
- Statistics SQL compares `start_user_time` / `end_user_time` against range boundaries, so its semantics are tied to the stored wall-clock columns.
