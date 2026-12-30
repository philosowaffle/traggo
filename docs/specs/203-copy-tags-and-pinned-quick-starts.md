# Spec: Copy tags between profiles and pinned quick starts

**Issue:** FOUND-203
**Status:** Complete

## Problem

Users can keep tags shared with global tags, but sometimes want to copy an existing set of profile-local tags into another profile as independent tag definitions. Users also want favourite quick-start tag sets pinned above the automatic suggestions, either for one profile or for all profiles.

## Acceptance Criteria

### Copying tags

- [x] Selected tags from the active profile are copied into one other profile owned by the caller, returning copied and skipped keys (`TestCopyTagsToProfile_successKeepsColorDescriptionAndDoesNotMoveSpans`).
- [x] Copied tags keep their color and description and create only tag definitions; time spans and time-span tags are not moved or duplicated (`TestCopyTagsToProfile_successKeepsColorDescriptionAndDoesNotMoveSpans`).
- [x] A target tag with the same key, compared case-insensitively, is skipped and left unchanged; repeating the copy skips everything (`TestCopyTagsToProfile_skipsCaseInsensitiveConflictAndRepeatCopy`).
- [x] Duplicate keys in one request are deduplicated case-insensitively (`TestCopyTagsToProfile_skipsCaseInsensitiveConflictAndRepeatCopy`).
- [x] Copying to the same profile, an unknown or foreign profile, an empty key list, a global key, or an unknown key returns the specified error (`TestCopyTagsToProfile_errors`).
- [x] Copying from All profiles is rejected (`TestCopyTagsToProfile_errors`).
- [x] Another user's tags are unaffected (`TestCopyTagsToProfile_anotherUsersTagsAreUnaffected`).
- [x] The Tags page shows row checkboxes only for profile-local tags when a profile is active and the user has two or more profiles; the header checkbox selects all selectable rows; the copy action is disabled with no selection (`TagPageCopy.test.tsx`).
- [x] The copy dialog targets only other profiles and the success snackbar reports copied and skipped counts (`TagPageCopy.test.tsx`).

### Pinned quick starts

- [x] A pin can belong to the active profile or to all profiles (`profileId = NULL`), and its tags are stored in canonical sorted order (`TestPinQuickStart_profileAndGlobalPinsSortTags`).
- [x] A duplicate set is rejected in the same scope, while the same set may be pinned both to a profile and globally (`TestPinQuickStart_rejectsSameScopeDuplicate`).
- [x] Pins validate tags against the active profile, reject empty/invalid/unknown tags and All profiles, and accept a hidden global tag (`TestPinQuickStart_validation`).
- [x] `quickStartPins` returns the active profile's pins plus global pins in creation order without other profiles' or users' pins (`TestQuickStartPins_scopesAndOrder`).
- [x] A pin can be unpinned by its owner only, deleting its tag rows too (`TestUnpinQuickStart_ownerOnly`).
- [x] Deleting a profile removes its pins but leaves global pins intact (`TestRemoveProfile_RemovesProfilePinsAndKeepsGlobalPins`).
- [x] Renaming a profile tag rewrites that profile's pins only; renaming a global tag rewrites all of the user's pins (`TestUpdateTag_renameUpdatesQuickStartPins`, `TestUpdateTag_globalRenameUpdatesAllQuickStartPins`). Accepted behavior: global pins are not rewritten by a profile rename.
- [x] Account merge moves profile and global pins, drops exact duplicates, and does not fail the residual check (`TestMerge_MovesQuickStartPinsAndDropsDuplicates`, `TestMerge_GlobalQuickStartPinsDoNotFailResidualCheck`).
- [x] A global pin keeps `profile_id IS NULL` after `migrateProfiles` runs on restart (`TestMigrateProfiles_GlobalQuickStartPinSurvivesRestart`).
- [x] Pins render before automatic suggestions; a suggestion matching a pin is hidden; a global pin with an unresolved key is hidden; pins alone are enough to render the component (`QuickAdd.test.tsx`, `quickStartPins.test.ts`).
- [x] A matching suggestion is unpinned or pinned to the profile/globally from the quick-add and tracker UI (`QuickAdd.test.tsx`).

## Notes

- Storage is `model/quickstartpin.go` (`quick_start_pins`, `quick_start_pin_tags`), appended to `model.All()`. See ADR 013.
- Backend: `tag/copy.go`, `quickadd/pin.go`, `quickadd/pins.go`, `quickadd/unpin.go`; `quickadd/validate.go` extracts `validateTags` shared with custom items.
- UI helpers: `tagSetKey` in `ui/src/timespan/quickadd.ts`, visibility/dedupe in `ui/src/timespan/quickStartPins.ts`.
- Pins are not managed on the Quick-add settings page in this stage.
