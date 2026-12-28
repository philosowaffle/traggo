---
id: MT-030
title: Merge an account into a profile
area: profiles
last_run: never
status: not_run
last_run_by:
notes:
---

## Goal

A user who kept time in a second Traggo account and wants its entries, tags, dashboards and
quick-add sets in their primary account as a profile, without retyping anything.

## Preconditions

- Environment: `fresh` (see [index](./README.md#test-environments))
- Signed in as: admin
- Create a second account (for example `personal` / `personal-pass`) and sign in as it to create a
  tag (for example `chores`), a time entry using that tag, a running timer, a dashboard and a
  quick-add set; then sign back in as `admin`.

## Steps

1. As `admin`, open User → Profiles (`#/user/profiles`) and confirm the tag `chores` also exists
   in `admin`'s `Default` profile so the merge has a tag-key conflict to report.
2. Choose to merge another account, enter `personal` and its password, and continue to the
   preview.
3. Confirm the preview shows the counts of entries, tags, dashboards and quick-add sets to move,
   the `chores` tag-key conflict, and that `personal` will be deleted with its devices/tokens
   revoked and settings not kept.
4. Change the destination of the source's `Default` profile to the existing `Default` profile,
   confirm the preview refreshes, then confirm the merge.
5. Confirm the final summary reports the moved counts and that `personal` is gone from the
   profiles and user lists.
6. Verify the merged entries (including the running timer), `admin`'s original `chores` tag, the
   renamed dashboard and quick-add set are present in the destination profile, and that `personal`
   can no longer log in.
7. As `admin`, open Admin → Users (`#/admin/users`), confirm the "Merge into…" action is disabled
   on `admin`'s own row, and use it on another account to merge that account into a chosen
   account; confirm the result summary is shown.

## Expected outcome

- An existing account can be merged into a new or existing profile of the primary account from
  Profiles using the source account's username and password.
- The preview matches the final result: moved entries/tags/dashboards/quick-add sets, tag
  conflicts, renames, and the source account being deleted with devices/tokens revoked.
- The source account can no longer log in, while all of its data is available in the primary
  account.
- An admin can merge any two accounts from Admin → Users, but not the signed-in account as the
  source.
