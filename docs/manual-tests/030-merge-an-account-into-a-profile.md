---
id: MT-030
title: Merge an account into a profile
area: profiles
last_run: 2026-12-29
status: pass
last_run_by: Go Verification Engineer
notes: Fresh DB, real UI build. Initial preview mapped Default to a new personal profile; changing the destination to the existing Default reported the chores conflict and dashboard/quick-add renames. Merging into the existing profile left one profile (no switcher); merging target into admin's new profiles made the profile switcher appear without reload. Non-admin Profiles, admin Users access, and mergeUsers API denial were verified with the database unchanged.
---

## Goal

An administrator can bring the entries, tags, dashboards and quick-add sets of a second Traggo
account into a primary account as a profile, without retyping anything. Non-admins have no access
to account merge.

## Preconditions

- Environment: `fresh` (see [index](./README.md#test-environments))
- Signed in as: admin
- Create a second account (for example `personal` / `personal-pass`) and sign in as it to create a
  tag (for example `chores`), a time entry using that tag, a running timer, a dashboard and a
  quick-add set; then sign back in as `admin`.
- Create three more accounts (for example `other`, `target` and `second`) for the later merge cases.

## Steps

1. As `admin`, open User → Profiles (`#/user/profiles`) and confirm there is no "Merge another
   account" button or other merge control.
2. Open Admin → Users (`#/admin/users`) and confirm the "Merge into…" action is disabled on
   `admin`'s own row. Also confirm the tag `chores` exists in `admin`'s `Default` profile so the
   merge has a tag-key conflict to report.
3. Use "Merge into…" on `personal`, choose `admin` as the target, and continue to the preview.
4. Confirm the initial preview shows the counts of entries, tags, dashboards and quick-add sets to
   move, maps the source `Default` profile to a new profile (`Default → personal (new profile)`),
   and says `personal` will be deleted with its devices/tokens revoked and settings not kept.
   Because the destination is a new profile, the `chores` tag-key conflict is not reported yet.
5. Change the destination of the source's `Default` profile to the existing `Default` profile.
   Confirm the preview refreshes and now reports the `chores` tag-key conflict and any renamed
   dashboard/quick-add set, then confirm the merge.
6. Confirm the final summary reports the moved counts and that `personal` is gone from the user
   list. Since its data was mapped into the existing `Default` profile, `admin` still has only one
   profile and no profile switcher appears.
7. Verify the merged entries (including the running timer), `admin`'s original `chores` tag, the
   renamed dashboard and quick-add set are present in `Default`, and that `personal` can no longer
   log in.
8. As `admin`, use "Merge into…" on `other` and choose `target` as the target; confirm the dry-run
   preview, then confirm the merge. Confirm the result summary is shown and that `other` is gone
   from the user list.
9. As `admin`, use "Merge into…" on `target`, choose `admin` as the target, keep the default
   destination (a new profile named after the source), and confirm the merge. Confirm the final
   summary reports the moved counts and that the new profile appears in the profile switcher
   without reloading the page.
10. Sign in as a non-admin user, open Profiles and confirm there is no merge control; confirm the
    admin Users page is not reachable. As that non-admin, POST `mergeUsers` to the GraphQL API and
    confirm it returns `permission denied` and the database is unchanged.

## Expected outcome

- Profiles shows no merge control for any user.
- An admin can merge any two accounts from Admin → Users, including merging a second account into
  their own account, with a dry-run preview, mapping changes, conflict handling and a final
  summary.
- The initial preview matches a merge into a new profile (no tag-key conflict yet); changing the
  destination to an existing profile refreshes the preview and reports tag conflicts and renames.
- The final result matches the preview: moved entries/tags/dashboards/quick-add sets, tag
  conflicts, renames, and the source account being deleted with devices/tokens revoked.
- The source account can no longer log in, while all of its data is available in the target
  account. Merging into a new profile shows that profile in the admin's profile switcher without
  a reload; merging into an existing profile does not add a switcher entry.
- A non-admin cannot merge accounts through the API or the UI, and nothing changes.
