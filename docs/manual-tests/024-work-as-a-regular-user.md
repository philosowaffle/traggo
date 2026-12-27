---
id: MT-024
title: Work as a regular user
area: users
last_run: 2026-12-27
status: pass
last_run_by: Go Verification Engineer
notes:
---

## Goal

A regular (non-admin) team member who wants to track their own time without seeing other users'
data or admin controls.

## Preconditions

- Environment: `fresh` (see [index](./README.md#test-environments))
- Signed in as: admin to set up, then signed out and back in as the created regular user.

## Steps

1. As admin, open the Timesheet list (`#/timesheet/list`) and create a completed span with a note
   and tag that identifies it as the admin's.
2. Open Admin → Users (`#/admin/users`) and create a non-admin user with a name and password.
3. Log out and sign in as the new regular user.
4. Confirm the sidebar has no Admin section and the user menu shows the regular user's name.
5. Open the Timesheet list and confirm the admin's span is not visible and the totals reflect no
   admin data.
6. Start and stop a timer as the regular user and confirm the new span appears for them.
7. Log out and sign back in as admin, then confirm the admin's span is still present and the
   regular user's span is not shown.

## Expected outcome

- A non-admin user has no access to Admin → Users.
- Each user sees and totals only their own time spans.
