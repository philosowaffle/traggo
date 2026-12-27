---
id: MT-022
title: Add a team member
area: users
last_run: 2026-12-27
status: pass
last_run_by: Go Verification Engineer
notes:
---

## Goal

An admin who wants to give other people their own Traggo accounts, including another admin.

## Preconditions

- Environment: `fresh` (see [index](./README.md#test-environments))
- Signed in as: admin

## Steps

1. Open Admin → Users (`#/admin/users`).
2. Create a user with a name and password, leaving Admin unchecked.
3. Confirm the new user appears in the table marked as not an admin.
4. Create another user with a name and password and Admin checked.
5. Confirm the second user appears in the table marked as an admin.

## Expected outcome

- Both users are listed with the correct Admin column value.
- The current admin remains marked "(current)" in the table.
