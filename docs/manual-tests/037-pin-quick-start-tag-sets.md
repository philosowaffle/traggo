---
id: MT-037
title: Pin and unpin quick-start tag sets
area: quickadd
last_run: 2026-12-30
status: pass
last_run_by: Go Verification Engineer
notes:
---

## Goal

A user who wants favourite tag sets pinned above automatic quick-start suggestions for this profile or all profiles.

## Preconditions

- Environment: `fresh` (see [index](./README.md#test-environments))
- Signed in as: admin
- Tags `project` and `client` exist with at least one tracked time entry

## Steps

1. On the Daily page, find an automatic quick-start suggestion and use its pin action to pin it to this profile.
2. Pin another suggestion to all profiles.
3. Confirm the pinned chips appear before the automatic suggestions and that a pinned set is not shown twice.
4. Switch to another profile and confirm the profile pin is absent while the global pin is present.
5. Unpin one of the pinned chips and confirm it disappears.

## Expected outcome

- Pinned chips render before automatic suggestions in creation order.
- Profile pins show only in their profile and global pins show in profiles where their tags resolve.
- Unpinning removes the pin without affecting automatic suggestions.
