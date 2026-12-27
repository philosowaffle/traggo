---
id: MT-002
title: Sign in and stay signed in
area: auth
last_run: 2026-12-27
status: pass
last_run_by: Go Verification Engineer
notes:
---

## Goal

A user who wants to sign in, stay signed in across reloads when choosing "Remember Me", and sign
out cleanly when done.

## Preconditions

- Environment: `fresh` (see [index](./README.md#test-environments))
- Signed in as: signed out

## Steps

1. Open the login page (`#/user/login`) and sign in as `admin` / `admin` with "Remember Me"
   checked.
2. Reload the page and confirm you are still signed in and on the same screen.
3. Open the user menu and log out.
4. Confirm you return to the login page.
5. Sign in again as `admin` / `admin` without "Remember Me" and confirm you reach the Timesheet
   list.

## Expected outcome

- The first sign-in succeeds and a reload does not ask you to sign in again.
- Logging out returns to the login page, and signing in again without "Remember Me" works.
