# Spec: Custom Quick-Add tag sets

**Issue:** FOUND-189
**Status:** Complete

## Problem

FOUND-134 added an automatic "Quick start" chip row on the Daily page derived from recent time spans. Users want to also define their own quick-add items (a friendly name plus one or more tags) and manage them from a settings page, with the automatic column left unchanged.

## Acceptance Criteria

- [x] `AutoMigrate` creates `quick_add_tag_sets` and `quick_add_tag_set_tags` on a fresh and existing DB at startup; deleting a user cascades to both (`TestGQL_RemoveUser_succeeds_removesQuickAddTagSets`, smoke test `TestSmoke_Postgres`/`TestSmoke_MySQL`).
- [x] `quickAddTagSets` returns only the signed-in user's items in creation (`id` ascending) order, with their saved tag order (`TestQuickAddTagSets_onlyOwnInCreationOrder`, `TestQuickAddTagSets_emptyReturnsEmptySlice`).
- [x] `createQuickAddTagSet` trims and validates the name (1–50 runes, case-insensitive unique per user), requires at least one tag, rejects duplicate key:value pairs and unknown keys (FOUND-150), and rejects empty or whitespace/colon values (`TestCreateQuickAddTagSet_validation`, `TestCreateQuickAddTagSet_success`).
- [x] `updateQuickAddTagSet` applies the same validation, allows the item's own name, replaces its tags atomically, and rejects ids not owned by the caller (`TestUpdateQuickAddTagSet_successReplacesTagsInOrder`, `TestUpdateQuickAddTagSet_rejectsOtherItemName`, `TestUpdateQuickAddTagSet_validation`, `TestUpdateQuickAddTagSet_rejectsOtherUsersItem`).
- [x] `removeQuickAddTagSet` deletes only the caller's item and its tag rows; rejects another user's id (`TestRemoveQuickAddTagSet_removesItemAndTags`, `TestRemoveQuickAddTagSet_rejectsOtherUsersItem`).
- [x] Renaming a tag updates the stored key on all of the user's custom items in the same transaction (`TestUpdateTag_rename_updatesQuickAddTagSets`).
- [x] Deleting a tag never deletes the item or its stored tag row; the item stays stored and becomes stale (`TestRemoveTag_keepsQuickAddTagSets`).
- [x] Stale items are hidden from quick add before rendering, so a click cannot call `StartTimer` with a missing key (`customQuickAdd.test.ts`, QuickAdd "hides stale custom items").
- [x] With no custom items the Daily page renders as before (same auto row, no Custom column); with neither auto nor custom items nothing renders (QuickAdd "renders the auto row unchanged with no custom items").
- [x] With auto and custom items both columns render (auto left, Custom right); with only custom items only the Custom column renders (QuickAdd "renders both columns with custom items", "renders only the custom column when there are no auto sets").
- [ ] At 320, 375, 750 and 1000px widths the columns stack auto-first, neither overflows horizontally, and Tracker is unchanged. Layout uses `flex: 1 1 280px` columns with `minWidth: 0` and existing wrapping chip styles; manual screenshot verification at these widths is still required because there is no E2E browser suite.
- [x] A custom chip shows its friendly name; hover/focus shows the tag list; auto chips keep their current tag-list title/label (`title` assert + tooltip focus test in `QuickAdd.test.tsx`).
- [x] Clicking a custom chip starts one new timer with exactly its saved tags and an empty note, single-flighted with auto chips (`QuickAdd.test.tsx` double-click test).
- [x] `/user/quick-add` is reachable from the User nav with the title "User / Quick-add"; lists, creates, edits and deletes items with confirmation using the existing tag selector with tag creation disabled; errors surface via snackbar (`QuickAddSettingsPage.test.tsx`).
- [x] A stale item is hidden on Daily and flagged in settings with its missing keys; editing drops stale tags on save (alert shown) and restores the item; deleting removes it from both (`QuickAddSettingsPage.test.tsx`, `customQuickAdd.test.ts`).
- [x] Names longer than 50 characters and tag values that are empty or contain whitespace or `:` are rejected server-side.
- [x] Tag order is preserved as saved in the tooltip and settings list (`TestQuickAddTagSets_onlyOwnInCreationOrder`, `customQuickAdd.test.ts`).

## Notes

- Persistence uses `model.QuickAddTagSet` and `model.QuickAddTagSetTag` in `model/quickadd.go`, appended to `model.All()`. `QuickAddTagSetTag.Key` deliberately has no FK to `tag_definitions` so deleted tags leave items present but stale. Tag rename cascades in `tag/update.go`; tag delete has no change.
- No `missingTagKeys` GraphQL field: stale detection is a pure client helper over the already-loaded `Tags` query (`ui/src/timespan/customQuickAdd.ts`).
- Backend package `quickadd/` validates and stores; it reuses exported `timespan.TagsExist` so start and quick-add share one tag validation rule; since FOUND-150 that rule allows distinct values for one key and rejects exact `key:value` duplicates.
- Tag order is kept via child `ID` auto-increment and `ORDER BY id`; update deletes and reinserts children in input order.
- UI: `QuickAdd.tsx` adds the second column only when visible custom items exist; the single-column branch renders the exact pre-existing JSX. Settings live at `ui/src/quickadd/QuickAddSettingsPage.tsx` with `QuickAddItemDialog.tsx`.
- Nav: `/user/quick-add` in the User drawer section after Tags, label "Quick-add", title "User / Quick-add", `Bolt` icon.
