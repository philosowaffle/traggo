---
id: MT-023
title: Manage user accounts
area: users
last_run: 2026-12-27
status: pass
last_run_by: Go Verification Engineer
notes:
---

## Goal

An admin who wants to update a team member's name, reset their password, grant admin access, or
remove an account.

## Preconditions

- Environment: `fresh` (see [index](./README.md#test-environments))
- Signed in as: admin

## Steps

1. Open Admin → Users (`#/admin/users`) and create a regular user with a name and password.
2. Edit that user: set a new name and check Admin, then type a new password last (changing the name
   or Admin clears the password field), and save.
3. Confirm the table shows the new name and marks the user as an admin.
4. Log out and sign in as that user with the new name and new password; confirm the app loads and
   the Admin section is available.
5. Log out and sign back in as the default admin.
6. Delete the other user and confirm the deletion; confirm the user is removed from the table.

## Expected outcome

- The edited name, password, and admin flag take effect and the user can sign in with the new
  credentials and see admin features.
- Deleting the user removes them from the users table.
