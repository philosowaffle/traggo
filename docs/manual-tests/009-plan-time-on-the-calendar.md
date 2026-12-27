---
id: MT-009
title: Plan time on the calendar
area: timespans
last_run: 2026-12-27
status: pass
last_run_by: Go Verification Engineer
notes:
---

## Goal

A user who wants to look at their time on a calendar, move around dates and views, and plan a
span directly on the calendar.

## Preconditions

- Environment: `seeded` (see [index](./README.md#test-environments))
- Signed in as: admin

## Steps

1. Open the Calendar (`#/timesheet/calendar`).
2. Switch between the week, 5 day, and day views.
3. Use previous, next, and today to move the visible date range, then return to today.
4. Create a span by selecting an empty time slot.
5. Open the new span and change its tags and note, then close the popup.
6. Open the span again and delete it.

## Expected outcome

- All three views render and the date navigation moves and returns the calendar as expected.
- Selecting a slot creates a span at that time.
- Edits to the span are saved, and the deleted span is no longer shown.
