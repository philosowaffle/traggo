# 010 — Profiles and the profile header

**Date:** 2026-12-27
**Status:** Accepted

## Context

The original request (traggo#66) asks for separate tags, quick starts and dashboards within one account. The existing data model attaches `TimeSpan`, `TagDefinition`, `Dashboard` and `QuickAddTagSet` directly to `users.id`, and every resolver filters by `auth.GetUser(ctx).ID`. There are no versioned migrations: `database.New` runs `AutoMigrate` on every startup (ADR 002).

## Decision

- Add `model.Profile{ID, UserID, Name}` under `User` and a `ProfileID` column on `TimeSpan`, `TagDefinition`, `Dashboard` and `QuickAddTagSet`. Existing `UserID` columns stay for ownership checks and user cascades; the invariant `profile.user_id == row.user_id` is enforced in application code. `BeforeCreate` hooks reject rows without a profile.
- `ProfileID` columns are created nullable by `AutoMigrate`; stage 1 forbids NULL/0 in application code. Stage 2 can use NULL for global tags/dashboards/quick-add sets without a second backfill.
- A startup `migrateProfiles` step runs in one transaction after `AutoMigrate` and before the database is returned. It creates a `Default` profile for every user with none and assigns any NULL/0 `profile_id` rows to that user's oldest profile. Unlike `migrateDeviceTokens`, a failure fails startup so data cannot silently become unreachable.
- `auth.Middleware` copies the raw `X-Traggo-Profile` header into the context. `profile.Resolve` turns it into a `Scope`: `<id>` must belong to the authenticated (possibly impersonated) user; `all` selects every profile of that user; a missing header selects the oldest profile. Writes that create or mutate by tag key require a single profile.
- `users.last_profile_id` (no FK, validated on read) remembers the last concrete profile chosen by the UI. `setLastProfile` updates it; All profiles is never remembered. The UI sends the header on every operation through one Apollo link, with per-operation overrides when editing a span from another profile.
- Profiles are partitions under one user rather than shared workspaces: there is no membership, sharing or per-profile roles. A profile delete requires spans to be moved or deleted first; tags, dashboards and quick-add sets cascade with the profile. Moving spans copies missing tag definitions into the target profile without overwriting existing ones.
- Switching profiles resets the Apollo store rather than the login session; the user stays signed in.

## Consequences

- Existing scripts and API tokens behave as before (oldest profile) unless they opt into a profile through the header.
- AutoMigrate remains the only schema mechanism; upgrade safety relies on the idempotent backfill running on every startup and failing loudly.
- New profile-scoped queries must resolve a scope and filter with explicit `profile_id IN (?)` conditions (never struct-literal conditions, which drop zero values in GORM v1).
- Global tags, global dashboards, account merge, copied tags and pinned quick starts are follow-up work on top of this schema. Stage 2 must guard or retire `migrateProfiles` before using NULL `profile_id` for global tags/dashboards; otherwise the next startup would reassign those global rows to the user's oldest profile.
