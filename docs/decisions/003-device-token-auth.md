# 003 — Device-token authentication with cookie sessions

**Date:** 2026-12-24
**Status:** Accepted (retroactive)

## Context

Traggo is a multi-user, self-hosted tool accessed through a browser SPA and through scripted API clients. It needs login, revocable sessions, and a way for users or admins to mint tokens for other clients without operating an external identity provider.

## Decision

Represent every login as a `Device` row with a unique 20-character random token (`crypto/rand`) and an expiry type; there is no session store, JWT, or roles table.

- `login` verifies a bcrypt password and creates a device, returning `{token, user, device}`; with `cookie: true` it also sets a `traggo` session cookie whose `MaxAge` matches the device type.
- `auth.Middleware` runs on every route and accepts the token from, in order: `Authorization: traggo <token>`, the `traggo` cookie, then a `token` query/form value. It resolves the device and user into request context.
- The session cookie is `Path=/`, `HttpOnly`, `SameSite=Lax`, and `Secure` when the request is TLS or `X-Forwarded-Proto: https`; `ActiveAt` refresh re-sets the cookie.
- Authorization is `@hasRole(role: USER|ADMIN)` backed by the `User.Admin` boolean. Admin devices may send `X-Traggo-Impersonate: <userID>` to act as another user.
- A background goroutine deletes expired `ShortExpiry` (1 hour) and `LongExpiry` (30 day) devices every 10 minutes; `NoExpiry` devices (1 year) are kept until removed. The UI logs out by calling `removeCurrentDevice`.

## Consequences

- Authentication is simple to reason about and tooling-friendly: API clients use one `Authorization` header, browsers use one cookie, and revoking a device immediately invalidates its token.
- Tokens are stored in plaintext in `devices.token`; there is no login rate limiting, no per-request expiry check (an expired device token may remain accepted until the 10-minute cleanup sweep), and no dedicated logout mutation that clears the cookie server-side.
- Password hashing cost is configurable through `TRAGGO_PASS_STRENGTH`; adding external identity providers or fine-grained roles would require new tables and schema changes.
- Device management is exposed as product features (`/user/devices`, device mutation fields), so the auth model is also part of the user-facing API.
