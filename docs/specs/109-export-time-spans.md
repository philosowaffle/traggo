# Spec: Export time spans as CSV/JSON

**Issue:** FOUND-109 (upstream [traggo/server#67](https://github.com/traggo/server/issues/67))
**Status:** Complete

## Problem

There is no way to export time data short of querying SQLite by hand, which blocks users who want to move their data out of Traggo or analyze it in a spreadsheet. This adds export-only CSV and JSON downloads of the current user's time spans for a date range, from the UI and from an authenticated HTTP endpoint scripts can call.

## Acceptance Criteria

- [x] `GET /export/timespans?format=csv|json&from=…&to=…` downloads every span overlapping the range with its tags and note, ordered oldest first, exported whole (`TestLoad_overlapAndBoundaries`, `TestLoad_attachesTagsAndPreservesRepeatedKeys`, `TestLoad_tagChunkingBeyond500Spans`, `TestHandler_csvResponseAndHeaders`, `TestHandler_jsonResponse`).
- [x] CSV opens cleanly in a spreadsheet: RFC 4180 quoting with CRLF line endings, header `start,end,duration_seconds,tags,note`, notes with commas, quotes and newlines round-trip (`TestWriteCSV`, `TestWriteCSV_emptyStillWritesHeader`).
- [x] JSON returns a top-level array of `{start, end, durationSeconds, tags: [{key, value}], note}` and `[]` for an empty range (`TestWriteJSON`, `TestWriteJSON_emptyInputIsArray`, `TestHandler_emptyRange`).
- [x] Timestamps are RFC3339 in the span's stored offset and durations are truncated whole seconds (`TestToRecord_finishedSpanWithOffsetAndTags`, `TestToRecord_truncatesFractionalSeconds`, `TestTimeSpan_StartInOffset`, `TestTimeSpan_EndInOffset`).
- [x] Running timers are included when they started at or before `to`: CSV leaves `end` and `duration_seconds` empty, JSON writes `null` for both (`TestToRecord_runningTimer`, `TestWriteCSV`, `TestWriteJSON`, `TestHandler_csvResponseAndHeaders`).
- [x] `from`/`to` accept RFC3339 or dates (date `to` means end of day), overlap comparison is inclusive wall-clock, and `from > to` or invalid parameters return `400` (`TestParseBound`, `TestHandler_rfc3339BoundsWithOffsets`, `TestHandler_badRequests`).
- [x] Auth is enforced for the existing token forms; only the requesting user's spans are returned, and the profile scope follows `X-Traggo-Profile` (`TestHandler_requiresAuth`, `TestHandler_acceptsHeaderAndQueryToken`, `TestHandler_profileScopesAndUserIsolation`, `TestLoad_otherUserAndProfileScope`, `TestHandler_foreignProfileIsNotFound`).
- [x] The Settings page has an "Export time spans" card with From/To dates, CSV/JSON format, a Download button that sends the active profile header and saves the response blob, and helper text explaining overlap and running-timer behavior (`exportUrl.test.ts`, `ExportCard.test.tsx`).
- [x] The endpoint, parameters, formats, auth, profile scope and running-timer behavior are documented in `docs/api.md`; the route and package are in `docs/architecture.md`; manual test MT-032 covers the UI journey.

## Notes

- Design: FOUND-109 solution design (2026-12-28). A single authenticated `GET` route was chosen over a GraphQL query so `curl` can download files directly with `Content-Disposition`, without GraphQL pagination or complexity limits.
- The `export` package loads matching spans first (one query, no `Preload`), then tags in chunks of 500 span ids, and encodes the full response before writing any bytes, so database or encoding errors still return a clean `500`.
- Tags are `key:value` pairs joined by `;` in CSV and a list of `{key, value}` in JSON; JSON is the lossless format because tag values can contain `;` or `:`. Repeated tag keys are preserved (compatible with FOUND-150).
- Import, long-lived personal tokens (FOUND-136), one column per tag key, and extra `id`/`profile` columns were left out of scope.