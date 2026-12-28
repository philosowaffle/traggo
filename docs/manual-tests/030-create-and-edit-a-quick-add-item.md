---
id: MT-030
title: Create and edit a quick-add item
area: quickadd
last_run: never
status: not_run
last_run_by:
notes:
---

## Goal

A user who wants to create, edit, and remove custom quick-add tag sets from the Quick-add settings
page.

## Preconditions

- Environment: `fresh` (see [index](./README.md#test-environments))
- Signed in as: admin

## Steps

1. On User → Tags (`#/user/tags`), create tag keys `project` and `review`.
2. Open User → Quick-add (`#/user/quick-add`) and start creating a quick-add item.
3. Confirm the Tags field looks like the Name field (outlined border, label, required asterisk), and
   type in it to confirm the tag suggestions appear on top of the dialog rather than inside its
   scrolling area.
4. Enter a name such as "Morning sync", add two valued tags (`project:demo` and `review:today`), and
   confirm both appear as chips while the dialog actions remain usable.
5. Save the item and confirm it appears in the Quick-add table and as a Custom chip on the Daily
   page (`#/timesheet/list`).
6. Edit the item, change its name and tags, save, and confirm the updated values are shown.
7. Delete the item and confirm it is removed from the table.

## Expected outcome

- The Tags field is clearly editable and matches the Name field's affordance.
- Suggestions float fully above the dialog and do not scroll the dialog or block the Cancel/Create
  actions once a tag is completed.
- The created quick-add item can be edited and deleted, appears as a Custom chip on the Daily page,
  and the changes persist.
