---
id: MT-001
title: First run as default admin
area: auth
last_run: 2026-12-27
status: pass
last_run_by: Go Verification Engineer
notes:
---

## Goal

A user who wants to start a brand-new Traggo instance, sign in with the default admin account,
and see the app ready to use.

## Preconditions

- Environment: `fresh` (see [index](./README.md#test-environments))
- Signed in as: signed out
- The app is built with the real UI and started against an empty database.

## Steps

1. Open the app root in the browser.
2. Sign in with the default admin credentials (`admin` / `admin`).
3. Confirm you land on the Timesheet list (`#/timesheet/list`).
4. Check the sidebar shows Dashboards (with no dashboards added yet and a Manage link), Timesheet
   (List and Calendar), User (Tags, Devices, Settings), Admin (Users), and a version label at the
   top.
5. Open the user menu and confirm it contains Settings and Logout.

## Expected outcome

- Signing in succeeds and the Timesheet list is shown.
- Every sidebar section and the user menu listed above are present, and the version label is
  displayed.
