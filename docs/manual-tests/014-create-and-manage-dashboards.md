---
id: MT-014
title: Create and manage dashboards
area: dashboards
last_run: 2026-12-27
status: pass
last_run_by: Go Verification Engineer
notes:
---

## Goal

A user who wants to create dashboards, find them in the navigation, rename them, and remove ones
they no longer need.

## Preconditions

- Environment: `fresh` (see [index](./README.md#test-environments))
- Signed in as: admin

## Steps

1. Open Dashboards → Manage (`#/dashboards`) from the sidebar.
2. Create a dashboard with a name and confirm it appears in the dashboard table.
3. Confirm the new dashboard also appears in the sidebar under Dashboards.
4. Rename the dashboard and confirm both the table and the sidebar show the new name.
5. Open the dashboard from the sidebar and confirm its detail page loads.
6. Return to Manage, delete the dashboard, and confirm it is removed from the table and sidebar.

## Expected outcome

- Creating a dashboard adds it to Manage and to the sidebar.
- Renaming updates both places, the dashboard page opens from the sidebar, and deletion removes it
  everywhere.
