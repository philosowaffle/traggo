---
id: MT-004
title: Track time with a timer
area: timespans
last_run: 2026-12-27
status: pass
last_run_by: Go Verification Engineer
notes:
---

## Goal

A user who wants to start tracking time in real time with tags and a note, and stop the timer when
done.

## Preconditions

- Environment: `fresh` (see [index](./README.md#test-environments))
- Signed in as: admin

## Steps

1. Open the Timesheet list (`#/timesheet/list`).
2. In the tracker, select one or two tags (for example `project:traggo`), creating the tag
   definitions when prompted.
3. Start the timer.
4. Confirm the running span appears under Active Timers.
5. Open its More actions menu, show the note, and add a short note.
6. Stop the timer.
7. Confirm the span moves to today's completed spans and keeps its tags and note.

## Expected outcome

- Starting the timer creates a visible running span with the chosen tags.
- Stopping it completes the span, which shows under today with the same tags and note.
- Today's total reflects the new span.
