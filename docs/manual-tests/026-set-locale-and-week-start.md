---
id: MT-026
title: Set locale and week start
area: settings
last_run: 2026-12-27
status: pass
last_run_by: Go Verification Engineer
notes:
---

## Goal

A user who wants dates and times formatted in their locale and wants their week to start on the
day that matches how they plan their work.

## Preconditions

- Environment: `seeded` (see [index](./README.md#test-environments))
- Signed in as: admin

## Steps

1. Open User → Settings (`#/user/settings`).
2. Change the Date Locale to another option (for example German) and note the notice that a reload
   is required.
3. Change the First day of the week to a different day (for example Sunday).
4. Reload the page and confirm both settings are still selected.
5. Open the Calendar (`#/timesheet/calendar`) and confirm the week starts on the chosen day and the
   date and time labels use the chosen locale.
6. Open the Timesheet list (`#/timesheet/list`) and confirm the displayed dates and times use the
   locale and the week totals follow the chosen week start.
7. Change the Date Locale to **ISO 8601 (YYYY-MM-DD, 24h)** and confirm dates and times render as
   ISO 8601: the timesheet day header shows `Monday, 2026-01-05`, the picker shows
   `2026-01-05 14:30`, and a dashboard label shows `2026-01-05`.

## Expected outcome

- Locale and first-day-of-week settings persist after a reload.
- The calendar week start, header labels, and time formats reflect the chosen locale and week
  start, and week totals follow the configured week boundary.
