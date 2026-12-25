# Spec: Optional OIDC login

**Issue:** FOUND-97
**Status:** Implemented (2026-12-25)

## Problem

Operators who already run an identity provider want single sign-on for Traggo instead of separate passwords. The capability must be optional and leave existing password-login deployments unchanged when it is not configured.

## Scope

Port upstream `traggo/server#265` (commits `f8cedac`, `c113d66`, `8d073f3`, `ecdf1e1`, `1b8d1c2`; the first two commits `7f6df3f`/`1463140` were already in the fork via FOUND-85):

- OIDC authorization-code flow with PKCE (`S256`), `state`/`nonce`, ID-token verification (issuer, audience, signature, expiry), lazy provider discovery, claim-based username mapping, optional auto-register and admin-claim sync, optional password-login disable.
- `GET /auth/oidc/info`, `GET /auth/oidc/login`, and the callback route from `TRAGGO_OIDC_REDIRECT_URL`.
- `TRAGGO_OIDC_*` configuration with masked client secret and validation.
- "Login with SSO" button on the login page, using MUI 5 and Vite's `/auth` dev proxy.
- CA certificates in the scratch Docker image and `docs/oidc.md` plus fork docs updates.

Fork adaptations: module path, `device.Create` returning the raw token separately while storing its hash, password-login disable before the login limiter, GraphQL resolver options combined with the existing `LoginLimiter`, MUI 5/Vite UI, and current Go dependency versions (`go-oidc v3.22.0`, `x/oauth2 v0.38.0`, `go-jose/v4 v4.1.9`).

## Acceptance Criteria

- [x] Ported on a fork branch with upstream authorship preserved (PR linking upstream #265).
- [x] `go build ./...`, `go vet ./...`, `go test ./...`, and `go test -race` on touched packages pass.
- [x] UI `yarn build`, `yarn lint:check`, `yarn format:check`, and `CI=true yarn test` pass.
- [x] With `TRAGGO_OIDC_ISSUER` unset, behaviour is unchanged: `/auth/oidc/info` returns disabled/password-login, `/auth/oidc/login` is 404, password login works, and the login page has no SSO button.
- [x] Tests cover device raw-token/hash handling, password-login disable with the limiter, config parsing/validation, and the OIDC flow (existing user, unknown user, auto-register, admin sync, PKCE/state/nonce/audience/signature/replay, provider down, session-cookie round trip).
- [x] Manual Verify items exercised against the built binary; results recorded below.

## Verify results

Performed 2026-12-25 with the built production binary (`make build-go`, `-tags ui`) and a local OIDC test provider, because the environment had no Docker daemon to run Keycloak/authentik in a container. The provider served discovery, JWKS, authorize and token endpoints, signed RS256 ID tokens and validated PKCE/client credentials; claims were supplied per login.

| Check | Result |
| --- | --- |
| OIDC unset: behaviour unchanged, no SSO button | ✅ `/auth/oidc/info` = `{"enabled":false,"passwordLogin":true}` with `Cache-Control: no-store`; `/auth/oidc/login` = 404; password login via GraphQL succeeds; login page (Chromium) shows the password input and no SSO button. With `/auth/oidc/info` fetch aborted, the page falls back to password login only. |
| Existing user `alice` logs in | ✅ SSO flow lands on `/` logged in as `alice`; device list/current device shows `OIDC login` (`LongExpiry`); stored DB token is a 64-char SHA-256 hash while the cookie holds the raw token; reload and GraphQL `currentUser` keep the session. |
| Unknown user `bob`, auto-register off | ✅ Callback returns 403 `no matching user, ask an administrator to create one`; no session cookie set; no user created. |
| Auto-register on | ✅ `bob` is created and logged in as a non-admin user (`currentUser.admin = false`). |
| Admin-claim sync | ✅ With `groups`/`traggo-admins`: `alice` becomes admin; after removing the group and logging in again, `alice` is demoted (`admin = false`). |
| Password login disabled | ✅ `/auth/oidc/info` reports `passwordLogin:false`; login page shows only the contained "Login with SSO" button and no password form; two GraphQL `login` attempts with `LOGIN_MAX_ATTEMPTS=1` both return `password login is disabled, use single sign-on` (limiter not reached). |
| Provider unavailable | ✅ With the provider stopped, Traggo starts and `/healthz` works; `GET /auth/oidc/login` returns 502 `identity provider not available`. |
| Invalid config | ✅ `TRAGGO_OIDC_ISSUER` without client id/redirect URL exits 1 at startup logging `invalid oidc config: ...`; `traggo healthcheck` also exits 1. |
| Containerized IdP (Keycloak/authentik) | ⚠️ Not run: no Docker daemon in the verification environment. Covered instead by the local test provider above and the `httptest` IdP suite in `oidc/oidc_test.go`. |
| Docker image CA bundle | ⚠️ `docker build` not run (no Docker daemon); `docker/Dockerfile` adds upstream's `alpine:3.22` certs stage and copies `/etc/ssl/certs/ca-certificates.crt` into the scratch image while keeping the fork label and healthcheck. |

Automated checks: `go build ./...`, `go vet ./...`, `go test ./...`, `go test -race ./oidc ./device ./config ./graphql`, `make lint-go` (goimports gate), `make verify-generated`, `yarn install --frozen-lockfile`, `yarn generate`, `yarn format:check`, `yarn lint:check`, `yarn build`, `CI=true yarn test` (43/43).

## Notes

Upstream #265 did not exercise the OIDC flow itself; the fork adds the round-trip session-cookie test (`oidc/oidc_test.go`) and the raw-token `device.Create` unit test (`device/create_test.go`) so the hash/raw-token regression is caught. See [ADR 009](../decisions/009-oidc-login.md).
