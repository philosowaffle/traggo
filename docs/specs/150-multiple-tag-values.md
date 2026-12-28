# Spec: Multiple values for one tag key on a time span

**Issue:** FOUND-150
**Status:** Complete

## Problem

Users want to tag one time span with several values of the same key (for example `pet:a` and `pet:b`). The data model already stores `TimeSpanTag` rows without a unique constraint, and the statistics SQL groups by `(key, string_value)`, but server validation (`timespan/tagcheck.go`) and the UI tag selector reject a second value for a key. Upstream: traggo/server#227.

## Acceptance Criteria

- [x] Create, update, copy and start a timer with `pet:a` and `pet:b`: this succeeds and returns both. Removing one keeps the other (`Test_Create_withMultipleValuesForSameKey`, `Test_Update_withMultipleValuesForSameKey`, `TestCopy_withMultipleValuesForSameKey`, `TagSelector` "lets a span tag input add two values for the same key").
- [x] Exact duplicate `pet:a` + `pet:a` is rejected on every write path with `tag 'pet:a' is present multiple times`. Unknown keys and profile isolation are still enforced (`Test_Create_fail_tagAddedMultipleTimes`, `Test_Update_fail_tagAddedMultipleTimes`, `TestCreateQuickAddTagSet_validation`).
- [x] Quick-add sets accept `project:a` + `project:b` and reject exact duplicates. The dialog allows them (`TestCreateQuickAddTagSet_allowsMultipleValuesForSameKey`, `TestCreateQuickAddTagSet_validation`).
- [x] `replaceTimeSpanTags` keeps unrelated values of the same key or of the `to` key. It creates no duplicate when `to` already exists. `from == to` is a no-op. Behavior is the same in both modes (`TestReplace_simple`, `TestReplace_discard`, `TestReplace_override`, `TestReplace_multiuser`, `TestReplace_sameKey_keepsOtherValues`, `TestReplace_existingTo_createsNoDuplicate`, `TestReplace_fromEqualsTo_isNoop`).
- [x] The timespan/tracker tag input lets you add a second value for a key, suggests unused values for it, and rejects exact duplicates with a clear message. The dashboard key selector is unchanged (`addValues with duplicate keys allowed` cases in `tagSelectorEntry.test.ts`, `TagSelector` suggestion/duplicate tests, `TestQuickAddTagSets_onlyOwnInCreationOrder`).
- [x] Auto quick-start keeps `pet:a` + `pet:b` from a recent span (`topTagSets` "keeps distinct values for the same key and collapses exact duplicates within a span" in `quickadd.test.ts`).
- [x] Statistics give full-duration credit per value, and filters work at exact `key:value` level (`TestStats` "multiple values for the same key", "multiple values for the same key with include", "multiple values for the same key with exclude").
- [x] Docs above are updated. `go test ./...`, UI tests, lint and typecheck pass.

## Notes

- Duplicate detection is per `key:value` pair in `timespan.TagsExist`; quick-add inherits the same rule. No GraphQL schema or database migration change.
- `ReplaceTimeSpanTags` compares exact pairs and `OverrideMode` no longer changes the result; unrelated values and existing exact `to` pairs are preserved.
- The UI enables `allowDuplicateKeys` on the timespan, tracker and quick-add tag selectors while still rejecting exact `key:value` duplicates. Chips are keyed by index + label so legacy duplicate rows (FOUND-148) render without React key collisions.
- Dashboards credit the full span duration to each value; totals across one key can exceed wall time. This matches existing behavior when a span has several selected keys.
- Out of scope: FOUND-148 data cleanup or a DB unique index, FOUND-171 tag grouping/wildcards, and changing how durations are split.
