---
id: MT-021
title: Manage signed-in devices
area: devices
last_run: 2026-12-27
status: pass
last_run_by: Go Verification Engineer
notes:
---

## Goal

A user who wants to see where they are signed in, label a device, adjust how long it stays
signed in, and remove a device they no longer use.

## Preconditions

- Environment: `fresh` (see [index](./README.md#test-environments))
- Signed in as: admin

## Steps

1. Open User → Devices (`#/user/devices`).
2. Confirm the browser's own device is listed and marked "(current)".
3. Create an additional device with a name and expiry type, and close its token dialog.
4. Edit the new device: rename it and change its expiry type, then save.
5. Confirm the new name and expiry type are shown in the table.
6. Delete the new non-current device and confirm it is removed, while the "(current)" device stays.

## Expected outcome

- The current browser device is clearly marked "(current)".
- The extra device can be created, renamed, given a different expiry type, and deleted without
  affecting the current device.
