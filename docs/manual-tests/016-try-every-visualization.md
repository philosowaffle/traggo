---
id: MT-016
title: Try every visualization
area: dashboards
last_run: 2026-12-27
status: pass
last_run_by: Go Verification Engineer
notes:
---

## Goal

A user who wants to present their tracked time using any chart or table type and any time interval
that fits the question they are asking.

## Preconditions

- Environment: `seeded` (see [index](./README.md#test-environments))
- Signed in as: admin
- A dashboard with an entry covering this week and grouping by a seeded tag key such as `proj`
  (create one following MT-015 if needed).

## Steps

1. Edit the dashboard entry and open its preview.
2. Preview the entry as each chart type in turn: PieChart, BarChart, StackedBarChart, LineChart,
   VerticalTable, and HorizontalTable.
3. Choose a chart type that uses intervals (for example BarChart) and preview it with each interval:
   Hourly, Daily, Weekly, Monthly, Yearly, and Single.
4. Confirm each preview renders the appropriate chart or table with the expected aggregated time.
5. Save the entry and confirm the dashboard shows the chosen type.

## Expected outcome

- Every visualization type and interval can be selected and previews without errors.
- Chart and table output reflects the selected aggregation, and the saved entry renders on the
  dashboard.
