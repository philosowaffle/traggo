---
id: MT-011
title: Set up tags
area: tags
last_run: 2026-12-29
status: pass
last_run_by: Go Verification Engineer
notes:
---

## Goal

A user who wants to define the tags they track time against, with a colour, from either the tags
page or the time tracker.

## Preconditions

- Environment: `fresh` (see [index](./README.md#test-environments))
- Signed in as: admin

## Steps

1. Open User → Tags (`#/user/tags`).
2. Create a tag with a name and a colour, and confirm it appears in the tag table with that colour.
   Type an exact hex colour (for example `#1a2b3c`) in the hex field and confirm the picker follows.
3. Open the Timesheet list (`#/timesheet/list`).
4. In the tracker's tag selector, type a new tag key and choose the option to create it; give it a
   colour and confirm it is added to the tracker.
5. Return to User → Tags and confirm both tags are listed.
6. Back in the tracker, type each key and confirm both tags are suggested.

## Expected outcome

- Tags created from the tags page and from the tracker both appear on the tags page with the chosen
  colours.
- Both tags are offered as suggestions in the tracker's tag selector.
