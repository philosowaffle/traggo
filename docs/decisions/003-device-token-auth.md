# 003 — Device-token authentication with cookie sessions

**Date:** 2026-12-24
**Status:** Accepted (retroactive)

## Context

Traggo is a multi-user, self-hosted tool accessed through a browser SPA and through scripted API clients. It needs login, revocable sessions, and a way for users or admins to mint tokens for other clients without operating an external identity provider.

## Decision

Represent every login as a `Device` row with a unique 20-character random token (`crypto/rand`) and an expiry type; there is no session store, JWT, or roles table.

- `login` verifies a bcrypt password and creates a device, returning `{token, user, device}`; with `cookie: true` it also sets a `traggo` session cookie whose `MaxAge` matches the device type. The raw token is only returned here and from `createDevice`; `devices.token` stores its 64-character lowercase hex SHA-256 hash (`auth/token`). Failed logins are throttled per username by an in-memory fixed-window limiter (`TRAGGO_LOGIN_MAX_ATTEMPTS` default 10 per `TRAGGO_LOGIN_ATTEMPT_WINDOW` default 15m; `0` disables; a successful login resets the counter).
- `auth.Middleware` runs on every route except the wrapped `/healthz`, accepts the token from, in order: `Authorization: traggo <token>`, the `traggo` cookie, then a `token` query/form value, looks up the device by `token.Hash(rawToken)`, and resolves the device and user into request context. Expired devices are deleted at authentication time and their matching cookie cleared.
- The session cookie is `Path=/`, `HttpOnly`, `SameSite=Lax`, and `Secure` when the request is TLS or `X-Forwarded-Proto: https`, or when `TRAGGO_COOKIE_FORCE_SECURE=true`; `ActiveAt` refresh re-sets the cookie.
- Authorization is `@hasRole(role: USER|ADMIN)` backed by the `User.Admin` boolean. Admin devices may send `X-Traggo-Impersonate: <userID>` to act as another user.
- Device expiry is enforced per request (`Device.Expired`), and a background goroutine also deletes expired `ShortExpiry` (1 hour of inactivity) and `LongExpiry` (30 day) devices every 10 minutes; `NoExpiry` devices never expire (their browser cookie lasts one year).
- The public `logout` mutation deletes the current device when authenticated and clears the session cookie (`MaxAge: -1`); the UI calls it. The older `removeCurrentDevice` mutation still exists and deletes the current device without clearing the cookie server-side.

## Consequences

- Authentication is simple to reason about and tooling-friendly: API clients use one `Authorization` header, browsers use one cookie, and revoking a device immediately invalidates its token.
- Tokens are stored as SHA-256 hashes, not plaintext; the raw token is only available at login or device creation. Startup `migrateDeviceTokens` deletes legacy non-64-character tokens and logs a warning, so users upgrading from plaintext-token versions must log in again.
- Device expiry is enforced at authentication time (with a 10-minute background cleanup sweep as well), failed logins are throttled per username in memory, `logout` revokes the device and clears the cookie, and `TRAGGO_COOKIE_FORCE_SECURE` can force the `Secure` cookie flag. Remaining limitations: the login limiter is per-process in memory (not shared across replicas and reset on restart), and token/cookie security still relies on TLS termination and a sane password.
- Password hashing cost is configurable through `TRAGGO_PASS_STRENGTH`; adding external identity providers or fine-grained roles would require new tables and schema changes.
- Device management is exposed as product features (`/user/devices`, device mutation fields), so the auth model is also part of the user-facing API.

## Amendments

**Amended (2026-12-24):** Auth hardening (FOUND-118, PR #26) changed token storage from plaintext to SHA-256 hashes, added per-request expiry rejection, failed-login throttling, `TRAGGO_COOKIE_FORCE_SECURE`, and the `logout` mutation, and added startup invalidation of legacy plaintext tokens. See Decision and Consequences above.

**Amended (2026-12-25):** Optional OIDC login (FOUND-97) adds an external identity provider as another way to obtain a regular `LongExpiry` device token; see [ADR 009](./009-oidc-login.md).

**Amended (2027-01-01):** Personal API tokens (FOUND-136) reuse `Device` with a nullable absolute `ExpiresAt` and accept `Authorization: Bearer <token>`; see [ADR 014](./014-personal-api-tokens.md).
