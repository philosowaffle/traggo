---
id: MT-017
title: Reuse date ranges
area: dashboards
last_run: 2026-12-27
status: pass
last_run_by: Go Verification Engineer
notes:
---

## Goal

A user who wants to define a named date range once and reuse it across dashboard entries, while
also being able to give an entry its own one-off range.

## Preconditions

- Environment: `seeded` (see [index](./README.md#test-environments))
- Signed in as: admin
- A dashboard exists (create one following MT-014 if needed).

## Steps

1. Open the dashboard in Edit Dashboard mode.
2. Add a named range, rename it (for example "This week"), and set its dates to cover this week
   (`now/w` to `now`).
3. Add an entry that uses the Global range option to bind to that named range, and save it.
4. Add a second entry that uses the entry-local Static range with a relative expression (for
   example `now-1w` to `now`).
5. Add a third entry that uses the entry-local Static range with fixed dates (today's date in
   `YYYY-MM-DD` format for the start and end).
6. Save the entries, then rename the named range and confirm the entry bound to it still renders.
7. Remove the entry bound to the named range, delete the named range from its menu, and confirm it
   is gone.

## Expected outcome

- Named ranges can be created, renamed, bound to entries, and deleted once unused.
- Entry-local ranges work with both relative expressions and fixed dates, and all entries render
  their data.
