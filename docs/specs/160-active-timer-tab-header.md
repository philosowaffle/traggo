# Spec: Active timer in tab title and page header

**Issue:** FOUND-160 (upstream [traggo/server#117](https://github.com/traggo/server/issues/117))
**Status:** Complete

## Problem

While a timer is running, users only see it on the timesheet screens. On dashboards, tags, settings, devices, profiles, quick-add and admin pages there is no sign that a timer is running, and the browser tab title stays static (`Traggo`), so users cannot tell from another tab whether they are still tracking time.

## Acceptance Criteria

- [x] **Single running timer.** On any page outside the timesheet, the AppBar shows the timer's elapsed time (updating about once per second from wall-clock time), its tags in stored order as `key:value` pairs, and a stop button. With no tags the tag/separator is omitted (`buildTabTitle`, `ActiveTimerIndicator.test.tsx`).
- [x] **Tab title.** With a running timer, `document.title` is `<elapsed HH:MM:SS> · <tags joined by " · "> · Traggo`; hours do not wrap at 24. With no running timer, `document.title` is exactly `Traggo` (`formatElapsedClock`, `buildTabTitle`, `ActiveTimerIndicator.test.tsx`).
- [x] **Multiple running timers.** The header and tab title show the most recently started timer plus `+N` for the other running timers. Stopping the primary promotes the next most recent and decrements `N`; stopping the last removes the widget and restores the title (`selectPrimaryTimer`, `ActiveTimerIndicator.test.tsx`).
- [x] **Stop from header.** Clicking stop stops the displayed timer (only the primary when several run) with the same `end` timestamp and cache/refetch side effects as stopping from the timesheet via the shared `useStopTimer` hook. The button is disabled while the request is pending (`ActiveTimerIndicator.test.tsx`, `TimeSpan.test.tsx`).
- [x] **Route coverage.** The header widget is hidden on `/timesheet/list` and `/timesheet/calendar` (both already show running timers) and visible on other logged-in routes such as `/dashboards`, `/user/settings` and `/admin/users` (`ActiveTimerIndicator.test.tsx`).
- [x] **Cache-driven updates, no polling.** The shell reuses the existing `Trackers` query (same document, no variables), so start/stop/delete from existing entry points update the indicator without reload. Elapsed ticks locally. A single `Trackers` refetch runs when the window regains focus (`ActiveTimerIndicator.test.tsx`).
- [x] **Profiles.** Running timers from every profile are included, matching Active Trackers and the `timers` resolver; profile switches keep it accurate (`selectPrimaryTimer` covers all returned timers; existing profile reset refetches active queries).
- [x] **Session end.** Logging out, session expiry or unmounting `Page` restores `document.title` to `Traggo` (`ActiveTimerIndicator.test.tsx`).
- [x] **Responsive/layout.** The tag text is hidden below the `sm` breakpoint, keeping stop, elapsed and `+N` visible without pushing the user menu off-screen.
- [x] **No backend change.** No changes under `timespan/` (Go), `generated/` or `schema.graphql`; UI codegen is unaffected because the existing `Trackers` operation is reused.
- [x] Spec, manual test MT-034, index/coverage map and `docs/design.md` are updated.

## Notes

- Design: FOUND-160 solution design (2026-12-29). One `ActiveTimerIndicator` component in the AppBar owns the single `Trackers` query, primary selection, focus refetch and title effects; a child `RunningTimer` owns the 1-second interval and stop mutation so the whole `Page` does not re-render every second.
- Decisions: both `/timesheet/list` and `/timesheet/calendar` count as the timesheet and hide the widget; all profiles' running timers are shown; the brand is `Traggo` to match `index.html`; the tab title refetches once on window focus.
- Pure helpers live in `ui/src/timespan/activeTimer.ts`; shared stop behavior lives in `ui/src/timespan/useStopTimer.ts` and is reused by `TimeSpan.tsx`.
- No database, migration, config or API docs changes.
