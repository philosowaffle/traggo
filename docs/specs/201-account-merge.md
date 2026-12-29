# Spec: Merge an existing account into a profile (stage 3)

**Issue:** FOUND-201 (implements stage 3 of [philosowaffle/traggo#66](https://github.com/philosowaffle/traggo/issues/66))
**Status:** Complete

> Amended by FOUND-208: account merge is admin-only. The self-serve `mergeAccount` mutation was removed; `mergeUsers` is the only merge API. Calling the removed `mergeAccount` now fails schema validation.

## Problem

Users who track different parts of life (for example work and personal) currently run separate Traggo accounts. Profiles (stage 1, [FOUND-191](./191-profiles.md)) let one account hold that data, but nothing moves existing accounts into one yet. This adds an account merge that moves an existing account into a profile of the primary account, keeping its time entries, tags, dashboards and quick-add sets without silently losing anything.

## Acceptance Criteria

- [x] An account can be merged into either a new profile of the primary account (named after the source account by default) or an existing profile; each source profile maps to one destination, and unmapped source profiles use the default plan (`TestMerge_IntoNewProfile_MovesEverything`, `TestMerge_DefaultPlan`).
- [x] All time entries (running timers included), tag definitions (keys, colours, descriptions), dashboards with their entries, ranges and tag filters, and quick-add sets move with their primary keys and child rows intact (`TestMerge_IntoNewProfile_MovesEverything`).
- [x] Tag-key conflicts in a destination keep the destination's definition, report the conflicting keys and keep span tag values; colliding dashboard, quick-add and new-profile names get a ` (2)`, ` (3)`, … suffix that respects the 50-character cap and are reported as renames (`TestMerge_IntoExistingProfile_TagConflictDestinationWins`, `TestMerge_NameCollisions_Suffixed`, `TestMerge_TwoSourceProfilesSameDestination`).
- [x] The result reports counts of moved time entries, tags, dashboards and quick-add sets overall and per source profile, plus devices/API tokens revoked (`TestMerge_IntoNewProfile_MovesEverything`, UI dialog preview).
- [x] The merge is atomic: a failure late in the transaction leaves the source account and its data untouched (`TestMerge_Atomic_RollsBackOnError`).
- [x] A dry run previews the exact result of the real merge without changing the database, and returns the target's existing profiles for the mapping picker (`TestMerge_DryRun_NoChanges`, `TestMergeUsers_DryRun_NullsNewProfileID`).
- [x] Only administrators can merge accounts: `mergeUsers` requires `ADMIN` in the schema directive and re-checks it in the resolver, rejecting non-admins with `permission denied` and changing nothing (`TestMergeUsers_NonAdminRejected`, `TestMergeUsers_RequiresAdmin`). An admin can merge any two accounts, including into the signed-in admin's own account (`TestMergeUsers_AdminCanMergeIntoOwnAccount`).
- [x] Invalid operations are rejected: merging an account into itself, foreign or unknown target profiles, duplicate or unknown source mappings, both destination kinds at once, an empty new-profile name, an admin merging the account they are signed in as, and merging the only administrator into a non-admin (`TestMerge_RejectsSameUser`, `TestMerge_RejectsForeignTargetProfile`, `TestMerge_RejectsDuplicateSourceMapping`, `TestMerge_RejectsRemovingLastAdmin`, `TestMergeUsers_AdminCannotMergeSignedInAccount`).
- [x] The source account is deleted in the same transaction: its devices/API tokens are revoked, its settings are not carried over, and its now-empty profiles are removed (`TestMerge_IntoNewProfile_MovesEverything`).
- [x] The merge works on SQLite and is exercised through the Postgres/MySQL smoke test (`TestSmoke_Postgres`, `TestSmoke_MySQL`).
- [x] UI: Profiles shows no merge control; admin Users has "Merge into…" disabled on the signed-in user's own row, and the dialog previews, re-runs the dry run when a destination changes, warns when OIDC is enabled, confirms, refreshes the profile switcher, and shows the final summary (`MergeAccountDialog.test.tsx`, `ProfilesPage.test.tsx`, `UsersPage.test.tsx`).

## Notes

- Design and decision record: [ADR 011](../decisions/011-account-merge.md). The merge moves rows in place (`UPDATE user_id/profile_id`) inside one transaction; dry run runs the same code and rolls back.
- Tags are compared case-insensitively and definitions are matched by key string; time span tags and dashboard entry keys store key/value strings, so keeping the destination's definition leaves existing values intact.
- An account created through OIDC auto-registration has a random unknown password; the admin path can still merge it. Merging does not move the OIDC username mapping; the UI warns when OIDC is enabled. This is the accepted warn-only limitation.
- Without a database concurrency lock, a concurrent write on Postgres/MySQL between the recheck and the source delete is an accepted residual risk; the source's devices are revoked first and SQLite serialises on one connection.
- The source account's settings (`user_settings` has no foreign key) are deleted explicitly. The target's `last_profile_id` is unchanged.
