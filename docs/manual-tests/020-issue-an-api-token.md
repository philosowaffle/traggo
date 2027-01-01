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

A user who wants to connect a script or external client to their Traggo account using a personal
API token.

## Preconditions

- Environment: `fresh` (see [index](./README.md#test-environments))
- Signed in as: admin
- A shell with `curl` available to call the GraphQL endpoint (see [GraphQL API](../api.md)).

## Steps

1. Open User → Settings and follow the **API tokens** card to User → Devices (`#/user/devices`).
2. Create a token with a name and the **30 days** expiry option.
3. Copy the one-time token displayed in the confirmation dialog, then close it.
4. Confirm the Devices table shows an **Expires** value and the **Last used** column.
5. Call the GraphQL endpoint with `Authorization: Bearer <token>`, querying `currentUser`.
6. Confirm `/export/timespans?format=csv&from=2026-12-01&to=2026-12-31` with the same Bearer header
   returns a CSV response (or an empty range result).
7. Revoke the token on the Devices page and repeat the GraphQL request.

## Expected outcome

- The token is created and shown once, with an absolute expiry shown in the list.
- GraphQL and export requests with `Authorization: Bearer <token>` succeed until revocation.
- `Authorization: traggo <token>` also still works.
- After revocation the token no longer authenticates (the request is rejected / has no user).
