---
id: MT-006
title: Correct a time entry
area: timespans
last_run: 2026-12-27
status: pass
last_run_by: Go Verification Engineer
notes:
---

## Goal

A user who wants to fix a completed time entry by changing its tags, start and end times, and note,
or by removing an entry they no longer need.

## Preconditions

- Environment: `seeded` (see [index](./README.md#test-environments))
- Signed in as: admin

## Steps

1. Open the Timesheet list (`#/timesheet/list`).
2. Find a completed span and change its tags inline by editing the tag values or adding and removing
   tags.
3. Change its start time and its end time.
4. Open its More actions menu, show the notes, and enter a note.
5. Reload the page and confirm the new tags, times, and note are still shown.
6. Find another completed span, delete it from More actions, and confirm it disappears and the day's
   total updates.

## Expected outcome

- Edited tags, start and end times, and the note persist after a reload.
- The deleted span is gone from the list and the totals no longer include it.
