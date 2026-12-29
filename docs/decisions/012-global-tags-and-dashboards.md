# 012 — Global tags and global dashboards

**Date:** 2026-12-29
**Status:** Accepted

## Context

ADR 010 added profiles and left `profile_id` nullable on `tag_definitions`, `dashboards` and `quick_add_tag_sets`, intending `NULL` to mean global. Stage 2 turns that contract on for tags and dashboards, while quick-add sets stay per-profile until stage 4.

Two constraints shaped the design:

- `TagDefinition` has no primary key; a tag is identified by `(user_id, profile_id, key)`. GORM v1 AutoMigrate cannot add an auto-increment primary key to an existing table, so side tables key by `(profile_id, key)` instead of `tag_definition_id`.
- `database.New` runs `migrateProfiles` on every startup, and it used to assign every `NULL` row to the user's oldest profile. Without a one-shot marker, global rows would be reassigned on the next restart.

## Decision

- **Global rows** have `user_id` set and `profile_id IS NULL`. `TagDefinition.ProfileID` and `Dashboard.ProfileID` are `*int`. `BeforeCreate` still rejects a missing profile unless `TagDefinition.CreateGlobal` is set, and `Dashboard` enforces that `ProfileID != nil` exactly when `GlobalScope == ""`.
- **Upgrade safety:** a `schema_markers` row named `profiles-backfill-v1` records that the legacy `NULL` backfill ran. While the marker is absent, `migrateProfiles` runs the full backfill on all four tables and inserts the marker. Afterwards it backfills `time_spans` and `quick_add_tag_sets` on `NULL OR 0`, but `tag_definitions` and `dashboards` on `profile_id = 0` only. Downgrading to a stage-1 binary after creating global rows is not supported; it would assign those rows to the oldest profile.
- **Key uniqueness is application-enforced:** a profile tag may not share a key with a global tag, case-insensitively. Checks run inside the write path and every lookup uses `LOWER(key)`. SQLite serializes writes with one connection; on Postgres/MySQL a user racing themselves in two tabs is the only gap, and that is accepted. Same-key tags in two different profiles remain allowed.
- **Per-profile overrides** live in `tag_profile_overrides(profile_id, key)` with `color` (empty means inherit) and `hidden`. They apply only to global tags. `Tags` returns hidden global tags with `hidden: true` so existing entries keep their color and description; suggestions and pickers filter hidden tags out. `TagsExist` accepts hidden tags. Reset to global deletes the override row when it is neither colored nor hidden.
- **Make global** promotes a profile tag to `profile_id = NULL` in one transaction, absorbs same-key tags from the user's other profiles, and creates a color override in each profile whose color differed. The promoted tag's description wins and differences are reported in the dry-run result.
- **Global dashboard scope** is an explicit `global_scope` column (`all` or `chosen`) plus `dashboard_profiles(dashboard_id, profile_id)`. Global dashboards are visible from every profile; the scope only decides whose time is counted. Deleting a profile removes its scope rows and leaves a chosen dashboard global with an empty scope (it counts nothing rather than silently widening to all).
- **Stats scope comes from the server:** `stats2` takes an optional `dashboardId`, loads the dashboard, checks ownership and resolves the profile IDs itself. The client never sends raw profile IDs for dashboard stats.
- **New side tables are cleaned up explicitly** on profile delete, global tag delete and dashboard scope changes, because MySQL InnoDB ignores inline column `REFERENCES` clauses. The FK declarations remain for SQLite and Postgres.
- **Account merge** moves source global tags and dashboards after the per-profile loop. A source global tag conflicting with a target global or profile tag is dropped and reported; when the conflict is only with target profile tags, a profile copy is created in destination profiles that lack the key so moved spans stay editable. Overrides and chosen-profile scopes are remapped through the source-to-destination profile mapping, and the dry-run preview includes all global counts, conflicts and renames.

## Consequences

- A global tag or dashboard is a single row with `NULL` `profile_id`; per-profile state lives in side tables, not shadow copies.
- Global dashboards remain blocked in the All-profiles UI view by the existing `ChooseProfile` gate; lifting that is a possible follow-up.
- Tag rename still does not rewrite `dashboard_tag_filters.key`, `entriesUsingTag` still uses substring `LIKE` matching, and entry/range lookups still do not verify dashboard ownership. These are pre-existing gaps tracked separately.
