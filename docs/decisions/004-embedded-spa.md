# 004 — Embedded single-page app served by the Go binary

**Date:** 2026-12-24
**Status:** Accepted (retroactive)

## Context

Traggo is distributed as a single binary and as a minimal container image. The React UI must be served alongside the GraphQL API without requiring a separate web server, CDN, or runtime asset directory.

## Decision

Compile the CRA UI build into the Go binary and serve it from the same router as the API.

- `ui/serve.go` embeds `ui/build` with `//go:embed build` and derives `buildDir` with `fs.Sub`.
- `ui.Register` registers a fixed route allowlist: `/`, `/index.html`, `/manifest.json`, `/service-worker.js`, `/asset-manifest.json`, `/static/{type}/{resource}`, `/favicon.ico`, and four favicon PNGs. Fixed files are read at startup; missing files cause a panic.
- `ui/build` is produced by `make build-js` (`cd ui && yarn build`) and is gitignored. `make build-bin-local` depends on `build-js` through `pre-build`.
- The SPA uses `HashRouter`, so client routes live in the URL fragment and Go never needs a server-side history fallback.
- In development the backend runs on port 3030 and the CRA dev server (`cd ui && yarn start`) proxies `/graphql` to it.

## Consequences

- Deployment is a single binary or a `scratch` Docker image copying that binary; there are no static files to ship or CORS settings to configure.
- Build order is coupled: `ui/build` must exist before Go compiles, so a clean clone must run `make build-js` (or `make build-bin-local`) before `go build`/`go test`. This is a frequent fresh-clone failure and is documented in the runbook.
- The fixed asset list and startup panics mean changing build output names (for example adding routes or moving to `BrowserRouter`) also requires updating `ui/serve.go`.
- The service worker and precache manifest are built by CRA but not registered by the app and not fully routed by `serve.go`; enabling them would need additional routes.
- The UI build depends on the old CRA/webpack toolchain, which needs `NODE_OPTIONS=--openssl-legacy-provider` on Node 17+.
