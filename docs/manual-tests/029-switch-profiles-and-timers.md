---
id: MT-029
title: Switch profiles and keep timers running
area: profiles
last_run: 2026-12-27
status: pass
last_run_by: Go Verification Engineer
notes: Verified on fb2b115; single-profile totals, All calendar chips/hint, Continue hidden, AddTagDialog in All, and All-to-concrete delete switch re-checked.
---

## Goal

A user who wants to switch between profiles without logging in again and keep a running timer
visible until it is stopped, including in the All profiles view.

## Preconditions

- Environment: `seeded` (see [index](./README.md#test-environments))
- Signed in as: admin
- At least two profiles exist, for example `Default` and `Work`, with different tags and entries
  (create them following MT-028 if needed).

## Steps

1. With the sample profile active, start a timer with one of its tags.
2. Switch to the other profile using the profile selector in the sidebar.
3. Confirm the timesheet list, totals, tags and dashboards now show only the other profile, while
   the running timer from the first profile is still visible and can be stopped.
4. Reload the page and confirm the last selected profile is still active.
5. Switch to All profiles and confirm entries and totals from both profiles are shown with a
   profile chip, creating time is disabled with the "Choose a profile to add time" hint, and the
   timer can still be stopped.
6. Open Tags, Quick-add and Dashboards in All profiles and confirm they ask to choose a profile.

## Expected outcome

- Switching profiles updates the time data, tags, quick starts and dashboards without logging out.
- A timer started in one profile keeps running in that profile and stays visible and stoppable
  after switching or in All profiles.
- The last concrete profile survives a reload; All profiles does not.
