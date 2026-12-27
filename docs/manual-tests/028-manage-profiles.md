---
id: MT-028
title: Manage profiles
area: profiles
last_run: 2026-12-27
status: pass
last_run_by: Go Verification Engineer
notes: Verified on fb2b115; fresh count and delete-dialog behavior re-checked on SPA navigation.
---

## Goal

A user who wants to keep work and personal time in one account with separate profiles, and who
needs to rename or safely delete a profile.

## Preconditions

- Environment: `seeded` (see [index](./README.md#test-environments))
- Signed in as: admin
- The seeded sample data exists in the profile named `Default`.

## Steps

1. Open User → Profiles (`#/user/profiles`).
2. Create a profile named `Work` and confirm it appears with its entry count.
3. Rename `Work` to `Job` and confirm the new name is shown.
4. Create a second profile named `Personal`, then open the delete action for `Default` (which has
   sample entries).
5. Confirm delete is blocked until entries are handled, then choose to move the entries to `Job`
   and finish deleting.
6. Verify `Default` is gone, its entries now appear under `Job`, and the last remaining profile
   cannot be deleted.
7. Create another profile, add a time entry to it, then delete it choosing to delete its entries;
   confirm the tags, dashboards and quick-add items note was shown and the profile is gone.

## Expected outcome

- Profiles can be created, renamed and deleted from `/user/profiles`, with entry counts shown.
- Deleting a profile with entries requires moving them to another profile or deleting them.
- The last profile cannot be deleted.
