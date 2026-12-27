---
id: MT-020
title: Issue an API token
area: devices
last_run: 2026-12-27
status: pass
last_run_by: Go Verification Engineer
notes:
---

## Goal

A user who wants to connect a script or external client to their Traggo account using a device
token.

## Preconditions

- Environment: `fresh` (see [index](./README.md#test-environments))
- Signed in as: admin
- A shell with `curl` available to call the GraphQL endpoint (see [GraphQL API](../api.md)).

## Steps

1. Open User → Devices (`#/user/devices`).
2. Create a device with a name and an expiry type.
3. Copy the one-time token displayed in the confirmation dialog, then close it.
4. Call the GraphQL endpoint with the token in an `Authorization: traggo <token>` header, querying
   `currentUser`.
5. Confirm the response contains the admin user's details.

## Expected outcome

- The device is created and its token is shown once.
- An authenticated GraphQL request with `Authorization: traggo <token>` returns the current user
  (`admin`).
