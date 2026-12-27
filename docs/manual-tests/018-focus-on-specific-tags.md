---
id: MT-018
title: Focus on specific tags
area: dashboards
last_run: 2026-12-27
status: pass
last_run_by: Go Verification Engineer
notes:
---

## Goal

A user who wants a dashboard entry to count only specific tag values and to show totals in its
tooltip.

## Preconditions

- Environment: `seeded` (see [index](./README.md#test-environments))
- Signed in as: admin
- A dashboard to add the entry to (see MT-014).

## Steps

1. Open the dashboard in Edit Dashboard mode and add a dashboard entry.
2. Give it a title, select tag keys to report on (for example `proj` and `type`), choose a range
   covering this week, and pick a chart type such as BarChart or StackedBarChart.
3. Check the seeded timesheet for tag values in use, then set Exclude to one value (for example
   `type:meeting`) and Include to one value (for example `proj:traggo`).
4. Turn on the total option for the chart or table (for example "Show Total in tooltip").
5. Preview the entry and confirm only the included/excluded data is counted and the total is shown.
6. Save the entry and confirm it renders on the dashboard with the same filter and total.

## Expected outcome

- Include and Exclude restrict the data shown in the entry to matching spans.
- The total is shown in the tooltip (or table totals where applicable) and matches the displayed
  values.
