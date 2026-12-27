---
id: MT-010
title: Adjust time on the calendar
area: timespans
last_run: 2026-12-27
status: pass
last_run_by: Go Verification Engineer
notes:
---

## Goal

A user who wants to fine-tune when work happened on the calendar by moving or resizing spans, and
to start and stop a timer from the calendar.

## Preconditions

- Environment: `seeded` (see [index](./README.md#test-environments))
- Signed in as: admin

## Steps

1. Open the Calendar (`#/timesheet/calendar`) and find a completed span in the current week.
2. Drag the span to a different time of day and confirm it moves.
3. Resize the span from its edge to change its duration and confirm the new duration is shown.
4. Reload the page and confirm both the new start time and duration persisted.
5. Start a timer from the calendar's START placeholder and confirm a running event appears.
6. Stop the running timer from the event and confirm it becomes a completed span.

## Expected outcome

- Dragging and resizing update the span's start time and duration and survive a reload.
- The placeholder starts a timer, and stopping it from the calendar event completes the span.
