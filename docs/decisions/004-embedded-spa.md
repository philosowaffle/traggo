# 004 — Embedded single-page app served by the Go binary

**Date:** 2026-12-24
**Status:** Accepted (retroactive)

## Context

Traggo is distributed as a single binary and as a minimal container image. The React UI must be served alongside the GraphQL API without requiring a separate web server, CDN, or runtime asset directory.

## Decision

Compile the Vite-built React UI into the Go binary when built with the `ui` build tag, and serve it from the same router as the API.

- `ui/embed_ui.go` (`//go:build ui`) embeds `ui/build` with `//go:embed build` and derives `buildDir` with `fs.Sub`; `ui/embed_placeholder.go` (default build) embeds the single-page `ui/placeholder` so plain `go build ./...` and `go test ./...` work without a UI build.
- `ui.Register` registers a fixed route allowlist: `/`, `/index.html`, `/manifest.json`, `/assets/{resource}`, `/favicon.ico`, and four favicon PNGs. Fixed files are read at startup; with the real UI embedded, missing files cause a panic; with the placeholder, missing files return 404.
- `ui/build` is produced by `make build-js` (`cd ui && yarn build`, Vite 6.4.3) and is gitignored. `make build` (and `make build-bin-local`, an alias) runs `build-js` then `build-go` with `-tags 'netgo osusergo sqlite_omit_load_extension ui'`; `.goreleaser.yml` also builds with the `ui` tag. The UI entry is `ui/index.html`; Vite emits hashed assets under `ui/build/assets/`.
- The SPA uses `HashRouter`, so client routes live in the URL fragment and Go never needs a server-side history fallback.
- In development the backend runs on port 3030 and the Vite dev server (`cd ui && yarn start`) serves on port 5173, with `ui/vite.config.ts` proxying `/graphql` to `http://localhost:3030`.

## Consequences

- Deployment is a single binary or a `scratch` Docker image copying that binary; there are no static files to ship or CORS settings to configure.
- Only real-UI builds need `ui/build`: `make build`, release builds, and `go build -tags ui` fail until `make build-js` runs, while plain `go build ./...` and `go test ./...` use the placeholder page and compile without a UI build. `make ci` runs the full setup and build sequence.
- The fixed asset list and startup panics (when the real UI is embedded) mean changing build output names (for example adding routes or moving to `BrowserRouter`) also requires updating `ui/serve.go`. The placeholder build returns 404 for missing registered files and serves a minimal index page.
- There is no service worker or precache manifest in the Vite build (the CRA `service-worker.js` and `asset-manifest.json` routes are gone), and `ui/public/apple-touch-icon.png` is not registered by `ui.Register`.
- The Vite 6 build needs no `NODE_OPTIONS=--openssl-legacy-provider` on Node 17+ (the release workflow still sets it harmlessly); the old CRA/webpack toolchain and dev server on port 3000 are gone.

## Amendments

**Amended (2026-12-24):** The UI build moved from CRA/`react-scripts` 3.2 to Vite 6 (PR #21): the entry is `ui/index.html`, the dev server runs on port 5173 with the proxy in `ui/vite.config.ts`, output is `ui/build` with hashed `/assets/{resource}` files, no service worker or `asset-manifest.json` is emitted, and `NODE_OPTIONS=--openssl-legacy-provider` is no longer needed. FOUND-116 (PR #25) split embedding behind the `ui` build tag so plain `go build`/`go test` uses a placeholder page, made `make build` build the UI and binary with the real UI embedded, and added the `ui` tag to `.goreleaser.yml`. See Decision and Consequences above.

**Amended (2026-12-29):** FOUND-161 made Traggo installable as a web app. `ui/serve.go` now registers fixed UI assets from a `staticFiles` slice, which adds `/favicon-512x512.png`, `/maskable-icon-512x512.png`, and `/apple-touch-icon.png` alongside `/manifest.json`, `/favicon.ico`, and the existing favicon PNGs. The statement above that `apple-touch-icon.png` is not registered no longer applies. No service worker was added.
