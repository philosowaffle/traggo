---
id: MT-033
title: Tag a span with several values of one key
area: timespans
last_run: 2026-12-28
status: pass
last_run_by: Go Verification Engineer
notes: Dashboard showed both current values with the span's full 1h duration (pet:a/pet:b before the step 4 edit, pet:b/pet:c after it).
---

## Goal

A user who wants to tag one time span with several values for the same tag key, such as
`pet:a` and `pet:b`.

## Preconditions

- Environment: `fresh` (see [index](./README.md#test-environments))
- Signed in as: admin

## Steps

1. On User → Tags (`#/user/tags`), create a tag key `pet`.
2. On the timesheet page, track a span with `pet:a` and `pet:b`, and confirm both values appear
   as chips on the span.
3. Edit the span and try to add `pet:a` again; confirm the exact duplicate is rejected while the
   two distinct values remain.
4. Edit one value so it reads `pet:c`; confirm the other value is still present.
5. On a dashboard (`#/dashboard/:id`) with an entry for the `pet` key, confirm both `pet:a` and
   `pet:b` values are shown with the span's full duration.

## Expected outcome

- A span can carry multiple distinct values for one key and both are kept when editing or removing
  one value.
- Adding the exact same `key:value` twice is rejected with a clear message.
- The dashboard reports each value with the span's full duration.
