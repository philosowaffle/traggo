# 001 — GraphQL-first API with schema-first gqlgen codegen

**Date:** 2026-12-24
**Status:** Accepted (retroactive)

## Context

Traggo serves one web UI and scripted clients (device tokens) from a single Go HTTP server. The Go backend and TypeScript frontend need one typed API contract without maintaining duplicated request and response types by hand.

## Decision

Use GraphQL as the only API. A single root `schema.graphql` is the source of truth:

- gqlgen generates the executable schema and Go models into gitignored `generated/gqlschema` and `generated/gqlmodel` (`gqlgen.yml`, `make generate-go`).
- Per-domain resolver structs are embedded into one root in `graphql/resolver.go`; domain packages own their persistence directly.
- Authorization is declarative through the `@hasRole(role: Role!)` directive (`auth/hasrole.go`), with `USER` and `ADMIN` levels.
- The UI generates TypeScript operation types from the same schema with Apollo CLI (`make generate-js`, output in `ui/src/gql/__generated__/`).
- The handler also serves the gqlgen Playground on `Accept: text/html` and bounds request cost with body-size, parser-token and optional complexity limits (`graphql/handler.go`).

## Consequences

- One schema change drives both Go and TypeScript codegen, keeping client and server field names and types in lockstep.
- Generated artifacts are not committed, so a clean clone must run `make generate` (and have `make download-tools` / `make install` done) before compiling or building the UI.
- Resolvers are thin and domain-owned; there is no shared service layer, so each resolver must handle validation, transactions, and user scoping consistently.
- Clients use a single `/graphql` endpoint instead of REST routes. The UI's Apollo cache is manually patched for many mutations because the schema does not provide subscriptions or normalized update policies.
- Upgrading gqlgen requires regenerating code and keeping generated model names in sync with resolver method signatures.
