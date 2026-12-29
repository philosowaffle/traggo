---
id: MT-035
title: Install Traggo as an app
area: deployment
last_run: 2026-12-29
status: blocked
last_run_by: Go Verification Engineer
notes: No Android/iOS device or HTTPS available; headless Chromium confirmed the manifest has no errors or installability errors at / and behind a prefix-stripping /traggo/ sub-path, and all icons load.
---

## Goal

A user who wants to install Traggo as a standalone home-screen or desktop app.

## Preconditions

- Environment: `fresh` (see [index](./README.md#test-environments))
- Signed in as: admin
- A production build (`make build` binary or the Docker image) served over HTTPS for mobile
  devices; `http://localhost:3030` is sufficient for the desktop step.

## Steps

1. On desktop Chrome or Edge, open Traggo and check DevTools → Application → Manifest:
   the manifest loads without errors, shows 192 px and 512 px icons plus a maskable icon,
   and the theme colour matches the app.
2. Install Traggo from the browser's install button and launch it; confirm it opens in its
   own window without the browser toolbar.
3. On Android Chrome, open Traggo, choose **Install app** (or **Add to Home screen**), and
   confirm the launcher icon is not cropped or letterboxed.
4. Launch the installed Android app; confirm it opens standalone without the browser bar.
5. On iOS Safari, tap **Share → Add to Home Screen**; confirm the icon is opaque and the
   title reads "Traggo".
6. Launch the installed iOS app; confirm it opens standalone without the browser bar.
7. Optional sub-path variant: serve Traggo behind a prefix-stripping reverse proxy at
   `/traggo/`, then confirm the manifest and icons load with 200 responses and the installed
   app launches at `/traggo/`.

## Expected outcome

- Desktop Chrome/Edge shows the install button and launches Traggo in its own window.
- Android installs with a masked icon and opens standalone.
- iOS uses `apple-touch-icon.png` and opens standalone.
- Install and launch also work under a prefix-stripping sub-path.
