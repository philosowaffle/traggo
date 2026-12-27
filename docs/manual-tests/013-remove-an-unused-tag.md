---
id: MT-013
title: Remove an unused tag
area: tags
last_run: 2026-12-27
status: pass
last_run_by: Go Verification Engineer
notes:
---

## Goal

A user who wants to remove a tag definition they no longer use.

## Preconditions

- Environment: `fresh` (see [index](./README.md#test-environments))
- Signed in as: admin

## Steps

1. Open User → Tags (`#/user/tags`) and create a tag that no time span or dashboard entry
   references.
2. Confirm the tag is listed with zero usages.
3. Delete that tag and confirm the deletion.
4. Confirm the tag is no longer listed on the tags page.
5. Open the Timesheet list (`#/timesheet/list`) and type the deleted tag's key in the tracker's tag
   selector; confirm it no longer finds an existing tag definition and only offers to create it
   again.

## Expected outcome

- The unreferenced tag is deleted and removed from the tags table.
- Typing its key in the tracker no longer finds an existing tag and only offers to create a new one.
