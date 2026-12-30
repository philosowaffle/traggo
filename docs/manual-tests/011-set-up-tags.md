---
id: MT-011
title: Set up tags
area: tags
last_run: 2026-12-30
status: pass
last_run_by: Go Verification Engineer
notes: "Verified on PR #81: both tag-create entry points preselect palette colors; typed hex override and edit flow unchanged."
---

## Goal

A user who wants to define the tags they track time against, with a colour, from either the tags
page or the time tracker.

## Preconditions

- Environment: `fresh` (see [index](./README.md#test-environments))
- Signed in as: admin

## Steps

1. Open User → Tags (`#/user/tags`).
2. Open the Create Tag dialog. Before setting a colour, confirm it opens with a preselected colour.
   Close it and open it again, and confirm the preselected colour can change.
3. Create a tag with a name and an exact hex colour (for example `#1a2b3c`), and confirm it appears
   in the tag table with that colour. Confirm the picker follows the typed hex value.
4. Open the Timesheet list (`#/timesheet/list`).
5. In the tracker's tag selector, type a new tag key and choose the option to create it. Create one
   tag without touching the colour and confirm it is added to the tracker with the preselected
   colour.
6. Return to User → Tags and confirm both tags are listed.
7. Back in the tracker, type each key and confirm both tags are suggested.

## Expected outcome

- Tags created from the tags page and from the tracker both appear on the tags page with the chosen
  colours.
- New-tag dialogs preselect a color from the default palette; overriding it saves the chosen color.
- Both tags are offered as suggestions in the tracker's tag selector.
