---
id: MT-008
title: Review recent time
area: timespans
last_run: 2026-12-27
status: pass
last_run_by: Go Verification Engineer
notes:
---

## Goal

A user who wants to review how much time they tracked today and this week, day by day, and browse
older entries.

## Preconditions

- Environment: `seeded` (see [index](./README.md#test-environments))
- Signed in as: admin

## Steps

1. Open the Timesheet list (`#/timesheet/list`).
2. Read the "Today" and "This week" totals shown near the top.
3. Look through the day sections below the active trackers and confirm each day shows a total and
   its completed spans.
4. Scroll to the bottom of the list and confirm older days load as you reach the end.
5. Confirm the week total is consistent with the day totals shown for this week.

## Expected outcome

- Today's total, this week's total, and per-day totals are displayed and use the user's duration
  format.
- Scrolling to the end loads additional older days without leaving the page.
