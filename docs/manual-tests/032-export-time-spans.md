---
id: MT-032
title: Export time spans
area: settings
last_run: 2026-12-28
status: pass
last_run_by: Go Verification Engineer
notes: Fresh DB, real UI build. Downloaded CSV/JSON from Settings; note comma/quote was CSV-quoted, running timer had empty cells / null end and duration, invalid range showed the warning.
---

## Goal

A user who wants to download their tracked time as a CSV or JSON file for a spreadsheet or another tool.

## Preconditions

- Environment: `fresh` (see [index](./README.md#test-environments))
- Signed in as: admin

## Steps

1. On the Timesheet list (`#/timesheet/list`), create a completed span for today with a tag and a note containing a comma, then start a second span and leave it running.
2. Open User → Settings (`#/user/settings`) and find the "Export time spans" card below the settings: dates default to the first day of the current month through today, with CSV/JSON format choices and text explaining that running timers have an empty end and duration.
3. Download the CSV file, open it, and confirm the header row, the completed span's tags and quoted note, and the running timer row with empty end and duration cells.
4. Download the JSON file and confirm the completed span has `key`/`value` tag objects and a numeric `durationSeconds`, while the running timer has `null` end and duration.
5. With more than one profile, switch to All profiles and download again; confirm the card names the active profile scope and the export covers it.

## Expected outcome

- Both files download with `traggo-timespans-<from>_<to>` filenames and contain today's spans with tags and notes.
- The CSV opens cleanly with the note's comma safely quoted, and the running timer is visible with an empty end and duration.
- The JSON is valid and represents the running timer with `null` end and duration.
