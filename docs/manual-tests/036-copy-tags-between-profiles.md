---
id: MT-036
title: Copy tags between profiles
area: tags
last_run: 2026-12-30
status: pass
last_run_by: Go Verification Engineer
notes:
---

## Goal

A user who wants to copy selected profile tags into another profile without moving time entries.

## Preconditions

- Environment: `fresh` (see [index](./README.md#test-environments))
- Signed in as: admin
- Two profiles exist (for example Default and Work)

## Steps

1. Open User → Profiles and create a second profile, then switch to the first profile.
2. On User → Tags, create two tags, for example `project` and `client`.
3. Select one or both tag checkboxes and use Copy to profile to copy them into the other profile.
4. Switch to the target profile and open User → Tags to confirm the copied tags appear with the same colours and descriptions.
5. Add a tag with the same key to the target profile, switch back, and copy that key again.

## Expected outcome

- The copy dialog lists only other profiles.
- The success message reports how many tags were copied and skipped.
- Copied tags are independent tag definitions; existing target tags are skipped unchanged.
- Time entries are never moved or duplicated.
