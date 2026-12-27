---
id: MT-025
title: Personalize appearance and input
area: settings
last_run: 2026-12-27
status: pass
last_run_by: Go Verification Engineer
notes:
---

## Goal

A user who wants the app to look the way they prefer and to enter dates and times with the input
style that suits them.

## Preconditions

- Environment: `fresh` (see [index](./README.md#test-environments))
- Signed in as: admin

## Steps

1. Open User → Settings (`#/user/settings`).
2. Change the Theme to another option and confirm the app switches to that colour scheme.
3. Change the Datetime input style to Native.
4. Open the Timesheet list (`#/timesheet/list`), switch the tracker to Manual mode, and confirm
   the start and end time fields use the browser's native date/time input.
5. Reload the page and confirm the chosen theme and input style are still applied.

## Expected outcome

- The theme change applies immediately across the app.
- The datetime input style switch changes the tracker's time inputs, and both settings persist
  after a reload.
