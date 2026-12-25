# 009 — Optional OIDC login

**Date:** 2026-12-25
**Status:** Accepted

## Context

Self-hosted deployments often want to authenticate Traggo users through an existing identity provider instead of managing separate passwords. Upstream PR `traggo/server#265` adds optional OpenID Connect single sign-on, and the fork needs the same capability without changing authentication when it is not configured.

The fork already stores device tokens as SHA-256 hashes (ADR 003), so upstream's `device.Create` returning only the hashed device cannot be used unchanged for session cookies.

## Decision

- OIDC is an optional authorization-code flow with PKCE (`S256`), `state` and `nonce`, using `github.com/coreos/go-oidc/v3` and `golang.org/x/oauth2`. It is disabled unless `TRAGGO_OIDC_ISSUER` is set; provider discovery is lazy so Traggo still starts when the provider is unavailable. Users are mapped by a configurable ID-token claim (`TRAGGO_OIDC_USERNAME_CLAIM`, default `preferred_username`) with optional auto-register and optional admin-claim synchronisation; password login can be rejected with `TRAGGO_OIDC_DISABLE_PASSWORD_LOGIN`.
- OIDC logins create normal `LongExpiry` devices named `OIDC login` and set the regular Traggo session cookie. `device.Create` returns the device row and the raw token separately: the row stores the hash, and the raw token is what goes into the cookie. This extends ADR 003's device-token model rather than replacing it.
- Flow state (`state`, `nonce`, PKCE verifier) is stored in a stateless, HMAC-signed, `HttpOnly`, `SameSite=Lax` cookie named `traggo_oidc` with a 10-minute lifetime. Its HMAC key is generated per process; there is no server-side flow store.
- Configuration lives in `TRAGGO_OIDC_*` with the client secret masked in JSON/debug logging; the scratch Docker image includes a CA bundle for outgoing TLS; the login page asks `GET /auth/oidc/info` and shows a "Login with SSO" button; Vite proxies `/auth` in development.

## Consequences

- Existing deployments see no behaviour change while `TRAGGO_OIDC_ISSUER` is unset: `/auth/oidc/info` reports disabled, only password login is shown, and login/callback routes are not registered.
- An OIDC session is revocable and expires like any other device; device management, logout, cookie hardening and the failed-login throttle continue to apply. The password-login disable check runs before the throttle limiter, so rejected attempts do not consume throttle slots.
- Users are matched by name, so whoever controls a matching username at the provider can log in as that local user; only enable OIDC with a trusted provider whose usernames are unique and not self-chosen.
- Because the flow-cookie HMAC key is generated per process, a restart or a second replica without sticky sessions invalidates logins that are in progress (the callback returns 400 and the user retries).
- With admin-claim sync enabled, an OIDC login named `admin` that lacks the admin claim demotes the default `admin` account; operators should keep another admin or leave admin sync off.
- `device.Create` callers must use the returned raw token for cookies/tokens and never persist or compare it with the stored hash.
