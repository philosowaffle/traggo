# Spec: Use tag color in the calendar view

**Issue:** FOUND-166 (upstream [traggo/server#243](https://github.com/traggo/server/issues/243))
**Status:** Complete

## Problem

Calendar entries are colored by a generated hash of their sorted tags, so a week view does not show which tags the time belongs to even though tag definitions already have colors.

## Acceptance Criteria

- [x] **Opt-in setting.** `calendarEntryColor` (`CalendarEntryColor`: `Generated` or `Tag`) is stored per user in `user_settings` and defaults to `Generated`, so existing users see no change (`setting/get_test.go`, `setting/usersettings_test.go`).
- [x] **First tag wins.** With `Tag` selected, an entry uses the color of `ts.tags[0]`, the same order the entry title and edit-popup chips use. `findDefinition` resolves profile-specific definitions and global profile overrides (`ui/src/timespan/calendar/eventColor.test.ts`).
- [x] **Readable text.** Tag-colored entries render at `opacity: 1` so the visible fill is the tag hex; the text color is `#000` or `#fff`, whichever has the higher WCAG contrast against that hex. The better of black and white always reaches about 4.58:1, passing AA. Tag-colored entries also get a 1px border in `alpha(textColor, 0.35)` so near-white or near-black tags stay distinct from either theme's calendar surface (`contrastTextColor` tests).
- [x] **Generated default unchanged.** With the setting off, the exact previous `calculateColor` fill, border, and `getContrastText` path is used (`eventColors` generated-mode snapshot tests).
- [x] **Untagged entries keep the default.** Untagged spans, spans whose definition is missing, and definitions whose color is not a valid hex string all fall back to the generated path. The synthetic START placeholder is untouched.
- [x] **Running timers follow the same rule.** Timers flow through the same event mapping as completed spans.
- [x] **Persisted per user.** The setting is saved through `setUserSettings` and read back through `userSettings`, surviving reload and re-login through the existing settings query/refetch.
- [x] **Docs and manual test.** `docs/terminology.md`, `docs/manual-tests/038-color-calendar-by-tag.md`, and the manual-test index are updated.

## Notes

- **Setting shape:** enum `CalendarEntryColor { Generated, Tag }`, following `DurationFormat`. Pre-upgrade rows read as `""` and map to `Generated`; no versioned migration is needed because `AutoMigrate` adds the column.
- **Display order limitation:** "first tag" is `ts.tags[0]` as GraphQL returns it. `TimeSpanTag` has no position column or primary key and reads use `Preload("Tags")` without `ORDER BY`; SQLite usually returns insertion order, but Postgres/MySQL and an SQLite `VACUUM` do not guarantee it. The worst case is that a multi-tag entry shows another of its tags' colors, still matching the chip order shown. Adding a position column was intentionally out of scope.
- **API note:** `calendarEntryColor` is a non-null field on `InputUserSettings`, so external `setUserSettings` callers must send it (same as `durationFormat`).
- **Reuse:** `FOUND-157` (configurable calendar time interval) can copy this setting's backend and settings-page plumbing.
- **Out of scope:** multi-tag stripes or gradients, tag ordering/position column, a general settings framework.
