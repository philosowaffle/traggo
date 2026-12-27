# Spec: Profiles (stage 1 — profiles, switching and migration)

**Issue:** FOUND-191 (implements stage 1 of [philosowaffle/traggo#66](https://github.com/philosowaffle/traggo/issues/66))
**Status:** Complete

## Problem

Time spans, tag definitions, dashboards and custom quick-add items all belong directly to a user account. Tracking work and personal life separately therefore means a separate account, losing shared tags, cross-account totals, and requiring logout/login to switch. Stage 1 introduces profiles inside one account so those things can be separated without a second account.

## Acceptance Criteria

- [x] An upgraded database moves every existing time span, tag definition, dashboard and quick-add set into a user's `Default` profile; repeat startups do nothing; the UI looks unchanged with one profile (`TestMigrateProfiles_BackfillsAllDataIntoDefault`, `TestMigrateProfiles_ReturnsError`, `TestEnsureDefaultProfile_CreatesOnlyOnce`, `Page hides the switcher with one profile and shows it with two`, `TestSmoke_Postgres`/`TestSmoke_MySQL` upgrade backfill).
- [x] Profile create, rename and delete work over GraphQL and in the UI; delete is blocked while entries exist until they are moved or deleted; the last profile and other users' profiles cannot be deleted (`TestProfiles_CreateRenameAndCounts`, `TestRemoveProfile`, `TestMoveProfileTimeSpans`, `ProfilesPage.test.tsx` create/rename/delete branches, fresh-count-before-delete and active-profile delete tests).
- [x] Switching changes the time span list, totals, calendar, tag list and suggestions, quick-add suggestions and custom sets, and dashboards to the active profile; the last profile is restored after reload/login (`TestProfileIsolation_ReadsAndTotals`, `TestProfileIsolation_TagsAndCascades`, `TestProfileIsolation_Dashboards`, `TestProfileIsolation_Stats`, `TestProfileIsolation_QuickAddTagSets`, `TestSetLastProfile`, `TestGQL_CurrentUser_lastProfileId`, `ProfileProvider sets the header and calls resetStore on switch`, `ProfileProvider clamps All profiles to the only remaining profile`, `filterTimersForProfile`).
- [x] A running timer stays visible and stoppable across switches and in All profiles, while single-profile totals count only that profile's timers; new entries go to the active profile; edits validate tags against the span's own profile and copies stay in the source profile (`TestProfileIsolation_TimersAndMutations`, `TestProfileIsolation_ReplaceTags`, `TestProfileIsolation_QuickAddTagSets`, `filterTimersForProfile`, `AddTagDialog` profile-override test, `TimeSpan.test.tsx` Continue visibility tests).
- [x] The All profiles view shows spans, calendar and totals across every profile with a profile chip; creating time is disabled with the hint "Choose a profile to add time"; tag, quick-add and dashboard pages show "Choose a profile"; Continue is hidden; All profiles is not remembered (`TestProfileIsolation_ReadsAndTotals`, `QuickAdd renders nothing in the All profiles view`, `TagPage shows choose a profile in the All profiles view`, `TimeSpan.test.tsx`, `CalendarPage.test.ts` profile-indicator helper test, `TestResolve`; full All-calendar hint/chip journey is exercised by manual MT-029).
- [x] API clients that do not send `X-Traggo-Profile` keep reading and writing the user's oldest profile (`TestResolve`, existing resolver tests).
- [x] The header link respects a per-operation override and the header is resolved for the impersonated user (`header link respects a per-operation override`, `TestResolve`).

## Notes

- Stage 1 only. Stages 2 (global tags with per-profile colour/hide, global dashboards), 3 (account merge) and 4 (copy tags, pinned quick starts) remain follow-up issues.
- Data model, header contract, backfill, delete/move rules and UI cache reset are recorded in [ADR 010](../decisions/010-profiles-and-profile-header.md).
