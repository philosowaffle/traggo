---
id: MT-015
title: Chart time by tag
area: dashboards
last_run: 2026-12-27
status: pass
last_run_by: Go Verification Engineer
notes:
---

## Goal

A user who wants to see how their tracked time is distributed across a tag in a dashboard chart.

## Preconditions

- Environment: `seeded` (see [index](./README.md#test-environments))
- Signed in as: admin
- A dashboard to add the entry to (create one first, or reuse one from an earlier case).

## Steps

1. Open a dashboard (`#/dashboards` → Manage, then open the dashboard).
2. Enter Edit Dashboard mode and add a new entry.
3. Give the entry a title, choose a seeded tag key to group by (for example `proj`), set its own
   range to cover this week (for example `now/w` to `now`), and choose an interval such as Daily.
4. Preview the entry and confirm it renders with data.
5. Save the entry and exit editing.
6. Confirm the chart is shown in the dashboard and reload the page to confirm it persists.

## Expected outcome

- The preview shows a chart with the seeded time grouped by the tag key.
- After saving, the entry remains on the dashboard with its data after a reload.
