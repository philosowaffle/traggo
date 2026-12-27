---
id: MT-003
title: Sign in with SSO
area: auth
last_run: 2026-12-27
status: blocked
last_run_by: Go Verification Engineer
notes: no identity provider available for OIDC
---

## Goal

A user who wants to sign in to Traggo with an organisation's OpenID Connect single sign-on account.

## Preconditions

- Environment: `fresh` with OIDC configured against a reachable identity provider (see
  [OIDC configuration](../oidc.md))
- Signed in as: signed out
- A provider account whose username matches a Traggo user, or auto-registration enabled.
- If no identity provider is available in the test environment, run the case as `blocked` and
  record the reason in `notes`.

## Steps

1. Open the login page (`#/user/login`).
2. Choose "Login with SSO".
3. Complete sign-in at the identity provider.
4. Confirm the provider redirects back to Traggo and you are signed in.
5. Check the Timesheet list loads and your username is shown in the user menu.

## Expected outcome

- The SSO round trip lands back in Traggo signed in as the expected user.
- The signed-in app is usable, including the Timesheet list and user menu.
