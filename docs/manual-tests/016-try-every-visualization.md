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
6. With a VerticalTable preview, confirm the `Date` header shows an ascending sort arrow. Click `Date`
   to sort newest first, then click a tag column and confirm rows sort by duration ascending and
   descending on repeated clicks. Check that values sort numerically (for example `9h` before `10h`).
   Repeat with the other tag columns and the `Total` column.
7. With a HorizontalTable preview, confirm the first column header reads `Tag` and that date column
   headers are sortable. Click a date header and confirm tag rows sort by that interval's duration
   ascending/descending while the `Total` row stays last. Click `Tag` and confirm alphabetical sort.
   Check that the sort arrow moves to the active column.
8. Change the dashboard's duration format between Days and Hours and confirm the same ordering is
   kept. Change the date range and confirm the sort survives; reload the page and confirm it resets.
9. Repeat steps 6–7 on the saved dashboard (not just the preview).

## Expected outcome

- Every visualization type and interval can be selected and previews without errors.
- Chart and table output reflects the selected aggregation, and the saved entry renders on the
  dashboard.
- Both table types can be sorted by every column, one column at a time, without affecting charts.
  Duration columns sort by raw time and the horizontal `Total` row stays last.
