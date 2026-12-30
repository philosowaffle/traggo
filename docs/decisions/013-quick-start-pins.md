# 013 — Quick-start pins

**Date:** 2026-12-30
**Status:** Accepted

## Context

Stage 4 of the profiles work adds pinned quick starts: a user can pin a tag set to the active profile or globally. ADR 012 already established `NULL` `profile_id` as global and the `CreateGlobal` guard for tables that can hold global rows.

The existing `quick_add_tag_sets` table stores FOUND-189 named custom quick-add items. They require a per-profile unique name, appear in their own "Custom" column, and are never deduplicated against automatic suggestions. Pins are unnamed, render before automatic suggestions, and hide matching suggestions.

## Decision

- **Separate tables:** pins use `quick_start_pins` and `quick_start_pin_tags`, not `quick_add_tag_sets`. `QuickStartPin.ProfileID` is nullable (`NULL` = global) with the same `CreateGlobal` / `BeforeCreate` guard as `TagDefinition`.
- **No migration risk:** `migrateProfiles` does not touch `quick_start_pins`, so a global pin cannot be reassigned to the oldest profile on restart.
- **Cleanup is explicit where MySQL needs it:** deleting a profile deletes its pins and their tags; global pins survive. Account merge moves profile and global pins, dropping exact duplicates already pinned by the target, and includes `QuickStartPin` in the residual source-row check.
- **Tag renames:** renaming a global tag rewrites keys in all of the user's pins. Renaming a profile tag rewrites only pins owned by that profile. Global pins are not rewritten by a profile rename; if the old key no longer resolves in that profile, the pin is hidden there but remains elsewhere.
- **Tag deletes:** no change. Stale pin tags stay stored and the client hides pins with unresolved keys, matching custom quick-add items.
- **Duplicate rule:** a pin with the same canonical tag set (sorted, deduplicated `key`/`value` pairs) cannot be added twice in the same scope. A profile pin and a global pin may contain the same set; the client shows the first one and hides the duplicate.

## Consequences

- Pins and custom quick-add items have independent validation, retrieval, and UI behavior while sharing `validateTags` for tag value and existence checks.
- The new GraphQL query `quickStartPins` returns profile pins plus global pins in `id` order; filtering by resolvable tags remains a client helper.
