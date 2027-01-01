---
id: MT-038
title: Color calendar entries by tag
area: settings
last_run: 2027-01-01
status: pass
last_run_by: Go Verification Engineer
notes: Verified week, 5-day and day views (month view is not exposed in the calendar toolbar), all four themes, All profiles override, reload/re-login, and START placeholder.
---

## Goal

A user who wants to scan the calendar and see where time went by coloring entries with their first tag's color.

## Preconditions

- Environment: `seeded` (see [index](./README.md#test-environments))
- Signed in as: admin
- Tags with distinct colors, including one `#ffffff` tag and one `#000000` tag; a past span with several of these tags, an untagged span this week, and a running timer.
- In All profiles, a global tag with a color override for the span's profile.

## Steps

1. Open the calendar (`#/timesheet/calendar`) with the default Calendar entry color setting and note the entry colors.
2. Open User → Settings (`#/user/settings`) and set Calendar entry color to First tag's color.
3. Return to the calendar and check the multi-tag span and the running timer: each uses its first tag's color, and the untagged span keeps its previous generated color.
4. Set the tags' colors to `#ffffff` and `#000000` and check each of the four themes: text on every entry stays readable and near-white/near-black entries remain distinct from the surface.
5. Switch to All profiles and confirm the span with a global tag override shows the override color.
6. Reload the page, then log out and sign back in, checking the setting and colors persist.
7. Set Calendar entry color back to Generated (default) and confirm entries look exactly as they did in step 1.

## Expected outcome

- First tag's color colors the span and running timer only when the setting is on; untagged entries and the START placeholder keep the default look.
- Entry text and borders stay legible in both light and dark themes for light and dark tag colors.
- The setting persists across reload and re-login, and Generated restores the original calendar colors.
