# 011 — Account merge into a profile

**Date:** 2026-12-28
**Status:** Accepted

## Context

Stage 3 of traggo#66 lets a user bring an existing Traggo account into a profile of another account. It extends the profile model in [ADR 010](./010-profiles-and-profile-header.md). Every profile-scoped row carries `user_id` and `profile_id`, child rows hang off those rows via foreign keys, and there are no versioned migrations. The product decided: both new and existing destination profiles are in scope; destination tag definitions win and colliding names get a suffix; the source account is deleted in the same transaction with its devices/tokens revoked and settings dropped; self-serve uses the source account's password and an admin can merge any two accounts; SSO-derived accounts are handled by the admin path with a UI warning.

## Decision

- **One `merge` package, one transaction.** `merge.Accounts(tx, sourceID, targetID, mappings)` owns the whole merge inside the caller's transaction and moves rows in place with `UPDATE ... SET user_id = target, profile_id = dest`. Primary keys and child tables (`time_span_tags`, dashboard entries/ranges/tag filters, quick-add tags) stay valid, extending `MoveProfileTimeSpans`. Copying rows was rejected: it churns ids and needs range-id remapping.
- **Dry run is the real run rolled back.** `mergeAccount` and `mergeUsers` take `dryRun: Boolean!` and run the same `Accounts` code; a dry run rolls back, a real run commits. A separate preview query was rejected because it would drift from the real merge. An empty mapping list returns the default plan and the target's existing profiles so one mutation drives the whole dialog.
- **Conflict rules per destination profile**, processed in source-profile id order against the destination's current state:
  - a tag key already present (case-insensitive) drops the source definition and reports the key; the destination's colour and description stay;
  - a dashboard, quick-add set or new profile name that collides gets `Name (2)`, `Name (3)`, … with the base truncated by runes to 50 characters, and is reported as a rename.
- **Default plan:** the oldest source profile goes to a new profile named `<sourceUsername>`; other source profiles go to `<sourceUsername> - <profileName>`, both with the collision suffix rule applied.
- **Source deletion:** the source's devices are deleted first (counted as `devicesRevoked`), then after moving all rows the merge rechecks the source owns no profile-scoped rows (failing with "source account changed during merge, try again" on a concurrent write), deletes the source's `user_settings` row explicitly because it has no foreign key, deletes the now-empty source profiles, and deletes the source user. No device is created while verifying the source password.
- **Authorization:** `mergeAccount` takes the source username and password, targets `auth.GetUser(ctx)`, reuses the shared `device.LoginLimiter`, returns the login error text for unknown user or wrong password, and is rejected when password login is disabled. `mergeUsers` requires `ADMIN` and rejects using the signed-in admin's own account as the source. Both reject merging an account into itself and merging the only administrator into a non-admin.
- **SSO limitation accepted warn-only:** OIDC maps `users.name` to the username claim and has no identity table, so merging does not move an SSO login. If OIDC is enabled the UI warns that the source's SSO sign-in will no longer reach the data; the server does not block the merge.

## Consequences

- The boundary between stages stays in one place: stage 2 (global tags/dashboards) and stage 4 (tag copy, pinned quick starts) can reuse the merge transaction and conflict rules.
- The source username is freed only when the source user row is deleted at the end of the transaction; an in-flight Postgres/MySQL request writing for the source between the recheck and the delete is an accepted tiny risk (SQLite serialises on one connection).
- `merge` depends on `auth`, `database`, `device`, `model`, `user/password` and the generated GraphQL models; the root resolver embeds `merge.ResolverForMerge` alongside the other domain resolvers and passes it the shared login limiter and the password-login-disabled flag.

## Amendment (2026-12-29, FOUND-208)

Account merge is now admin-only. The self-serve `mergeAccount` mutation was removed, leaving `mergeUsers` as the only merge entry point; the resolver additionally re-checks `actor.Admin` as defense in depth. The following original statements are superseded:

- The dry-run wording at the top naming `mergeAccount` alongside `mergeUsers` — only `mergeUsers` remains.
- The **Authorization** bullet — there is no self-serve username/password path, no shared `LoginLimiter` use, and no password-login-disabled check in the merge resolver. `mergeUsers` requires `ADMIN` and still rejects using the signed-in admin's own account as the source.
- The consequence about `merge` depending on `device` and `user/password` and the root resolver passing the login limiter and password-login-disabled flag to `ResolverForMerge` — the merge package no longer depends on `device` or `user/password`, and `ResolverForMerge` holds only the database.
- External clients calling `mergeAccount` now get a GraphQL schema validation error; this is an accepted breaking change.
