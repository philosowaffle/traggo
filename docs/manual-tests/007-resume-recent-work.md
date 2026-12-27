---
id: MT-007
title: Resume recent work
area: timespans
last_run: 2026-12-27
status: pass
last_run_by: Go Verification Engineer
notes:
---

## Goal

A user who wants to quickly resume recent work without re-entering tags: start a recent tag set,
continue an earlier span, or copy a span's tags into the tracker.

## Preconditions

- Environment: `seeded` (see [index](./README.md#test-environments))
- Signed in as: admin

## Steps

1. Open the Timesheet list (`#/timesheet/list`) and confirm the Quick start row suggests recent tag
   sets.
2. Choose a Quick start chip and confirm a running timer appears under Active Timers with those
   tags; stop it.
3. On a completed span, use Continue and confirm a new running timer starts with that span's tags
   and note; stop it.
4. Make sure the tracker's tag selector is empty, then use a completed span's More actions menu to
   choose Copy tags.
5. Confirm the span's tags appear in the tracker, and start a timer from the tracker.

## Expected outcome

- Quick start begins a timer with the recent tag set.
- Continue starts a new timer with the original span's tags and note.
- Copy tags fills the tracker with the span's tags, and the started timer carries them.
