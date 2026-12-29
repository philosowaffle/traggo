---
id: MT-034
title: See the running timer from any page and tab
area: timespans
last_run: 2026-12-29
status: pass
last_run_by: Go Verification Engineer
notes: Fresh DB, real UI build. Header, tab title, +1 promotion, timesheet-list/calendar hiding, logout reset, focus refetch from another tab, profile switching and 500px layout all behaved as specified.
---

## Goal

A user who starts a timer can see it running in the page header and browser tab title while
working on other pages, and can stop it from the header.

## Preconditions

- Environment: `fresh` (see [index](./README.md#test-environments))
- Signed in as: admin

## Steps

1. Open the Timesheet list (`#/timesheet/list`), start a timer with a tag (for example
   `project:traggo`), and confirm no timer widget appears in the header on this page.
2. Go to Dashboards (`#/dashboards`). Confirm the header shows the running timer's elapsed time
   (`HH:MM:SS`), its tags, and a stop button, and that the browser tab title reads
   `<elapsed> · project:traggo · Traggo`.
3. Return to the Timesheet list and start a second timer with a different tag.
4. Go to User → Settings (`#/user/settings`). Confirm the header and tab title show the newer
   timer plus `+1`.
5. Click the stop button in the header. Confirm the newer timer is stopped, the older timer is
   promoted with no `+1`, and the completed span appears in the timesheet list and today's total.
6. Open the Calendar (`#/timesheet/calendar`) and confirm the header widget is hidden while the
   tab title still shows the older timer.
7. Stop the remaining timer from the header. Confirm the widget disappears and the tab title is
   `Traggo`.
8. Start a timer, then log out. Confirm the tab title returns to `Traggo` on the login screen.

## Expected outcome

- While a timer runs, non-timesheet pages show it in the AppBar with elapsed time, tags and a
  stop button, and the browser tab title shows elapsed time and tags, ending with `Traggo`.
- Multiple running timers show the most recently started one plus `+N`.
- Stopping from the header completes the span with the same results as stopping from the
  timesheet, promotes the next timer, and restores `Traggo` when the last timer stops or the
  user logs out.
- The header widget is hidden on both timesheet views.
