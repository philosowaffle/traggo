---
id: MT-019
title: Arrange a dashboard
area: dashboards
last_run: 2026-12-27
status: pass
last_run_by: Go Verification Engineer
notes:
---

## Goal

A user who wants to lay out their dashboard charts, tidy up entries they no longer need, and check
how the layout looks on desktop and mobile widths.

## Preconditions

- Environment: `seeded` (see [index](./README.md#test-environments))
- Signed in as: admin
- A dashboard with at least two entries (add them following the MT-015 flow if needed).

## Steps

1. Open the dashboard and enter Edit Dashboard mode.
2. Drag one entry by its drag handle to a new position and resize it from its corner.
3. Delete one entry and confirm the deletion.
4. Switch to Mobile View, arrange an entry, then switch back to Desktop View.
5. Exit editing and reload the page.
6. Confirm the entries keep their desktop positions and sizes, and that the mobile layout change
   persisted when switching to Mobile View again.

## Expected outcome

- Entries can be dragged, resized, and deleted from the dashboard.
- Desktop and mobile layouts are saved separately and survive a page reload.
