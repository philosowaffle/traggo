---
id: MT-012
title: Rename or recolor a tag
area: tags
last_run: 2026-12-29
status: pass
last_run_by: Go Verification Engineer
notes:
---

## Goal

A user who wants to rename a tag or change its colour once and have tracked time and dashboards
use the new name, with tag chips showing the new colour.

## Preconditions

- Environment: `seeded` (see [index](./README.md#test-environments))
- Signed in as: admin
- A dashboard entry exists that uses one of the seeded tag keys (for example `proj`). If the seeded
  dashboard has no entries yet, create one quickly following MT-015.

## Steps

1. Open User → Tags (`#/user/tags`) and note a tag key that is used by spans and by a dashboard
   entry, along with its current colour.
2. Edit that tag: give it a new key and choose a new colour, then save. Also check that typing an
   invalid hex colour (for example `#12`) shows an inline error and blocks Save.
3. Open the Timesheet list (`#/timesheet/list`) and confirm spans now show the new tag key.
4. Open the dashboard with the entry that used the tag and confirm the entry still renders and uses
   the renamed tag.
5. Return to User → Tags and confirm the new key and colour are shown.

## Expected outcome

- The renamed and recoloured tag is saved.
- Time spans and the dashboard entry reference the new key and still render.
- Tag chips show the new colour; dashboard charts keep their own chart palette.
