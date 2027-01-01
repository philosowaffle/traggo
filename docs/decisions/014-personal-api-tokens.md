# 014 — Personal API tokens

**Date:** 2027-01-01
**Status:** Accepted

## Context

Scripts and services need a long-lived token that a user can create, name, list and revoke without storing their password. The existing `Device` model already provides named tokens, hashed-at-rest storage, per-request revocation, cascade deletion with the user, role-based permissions, and shared authentication on `/graphql` and `/export/timespans`. Its expiry, however, is only sliding inactivity (`ShortExpiry`, `LongExpiry`, `NoExpiry`) and the `Authorization` header only accepted the `traggo` scheme.

## Decision

Reuse `Device` as the single token model for both browser sessions and API tokens:

- Add a nullable `Device.ExpiresAt *time.Time`. `nil` means no absolute expiry.
- `Device.Expired` returns true when either `ExpiresAt` has passed or the existing inactivity rule has elapsed. Existing device types and `Seconds()` (cookie `MaxAge`) are unchanged.
- Extend `createDevice(name, type, expiresInDays)` with an optional `expiresInDays` (1–3650); it sets `ExpiresAt` in UTC. `login` and OIDC sessions pass `nil`. Expiry cannot be changed after creation.
- `Device.expiresAt` is exposed in GraphQL and the Devices page.
- `auth.getToken` accepts `Authorization: Bearer <token>` (case-insensitive scheme) alongside legacy `Authorization: traggo <token>`.
- Cleanup deletes rows whose absolute expiry has passed.
- The UI offers 30/90/365 days or Never when creating a token, shows the token once, and links to the Devices page from Settings.

No per-token scopes, OAuth, or admin-managed tokens for other users. A token has its owner's full permissions, including admin impersonation for admin users.

## Consequences

- One auth path, one middleware lookup, immediate revocation and user-delete cascade continue to work for both sessions and API tokens.
- Existing scripts using `Authorization: traggo` and existing login/device rows are unaffected.
- A user can still separate browser sessions from script tokens only by naming; a dedicated `Kind` column can be added later if needed.
