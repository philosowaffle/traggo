---
id: MT-027
title: Choose duration format
area: settings
last_run: 2026-12-27
status: pass
last_run_by: Go Verification Engineer
notes:
---

## Goal

A user who wants to read long durations either broken into days and hours or as a plain number of
hours.

## Preconditions

- Environment: `seeded` (see [index](./README.md#test-environments))
- Signed in as: admin
- A dashboard with an entry showing durations (create one following MT-015 if none exists).

## Steps

1. Open User → Settings (`#/user/settings`).
2. Set Dashboard duration format to Days.
3. Open the dashboard entry and confirm durations are shown in days/hours/minutes format.
4. Return to Settings, set Dashboard duration format to Hours, and note the success message.
5. Open the dashboard entry again and confirm durations are now shown in hours and minutes.
6. Reload the page and confirm the Hours format persists.

## Expected outcome

- Switching the duration format changes how durations are displayed in the dashboard.
- The setting persists after a reload and the displayed time values stay the same, only their
  format changes.
