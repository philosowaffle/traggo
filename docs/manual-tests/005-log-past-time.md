---
id: MT-005
title: Log past time
area: timespans
last_run: 2026-12-27
status: pass
last_run_by: Go Verification Engineer
notes:
---

## Goal

A user who wants to add a completed time span for work they already did earlier today.

## Preconditions

- Environment: `fresh` (see [index](./README.md#test-environments))
- Signed in as: admin
- A tag definition exists if you want to tag the span during setup, for example create one in a
  first step or choose one created earlier in the session.

## Steps

1. Open the Timesheet list (`#/timesheet/list`).
2. Switch the tracker to Manual mode.
3. Select one or more tags for the work (create a tag definition if prompted).
4. Set a start time and an end time earlier today.
5. Add the span.
6. Confirm the span appears under today's completed spans with the chosen times and tags.

## Expected outcome

- The manual span is created with the exact start and end times entered.
- It appears under today and today's total reflects the added duration.
