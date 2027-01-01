# Manual end-user test suite

Happy-path user-journey tests that a person or agent can work through in the browser to confirm
that Traggo's end-user goals are still achievable. Cases are run with the
[manual-testing skill](../../.claude/skills/manual-testing/SKILL.md); maintenance rules for
developer and verification agents are in [process.md](../process.md#manual-test-suite).

Files are named `NNN-slug.md`; `_template.md` is a copy-ready template and not a case.

## Status values

- `not_run` — the case has not been run since it was written or last changed.
- `pass` — every step was completed and the expected outcome was met.
- `fail` — a step or the expected outcome did not work.
- `blocked` — the case could not be run because of the test environment (for example, no identity
  provider for SSO).

## Test environments

Each case's **Preconditions** names one of two environment profiles. The commands for building and
running the app live in [dev-setup.md](../dev-setup.md), [runbook.md](../runbook.md), and
[install.md](../install.md) — follow those docs rather than copying commands from test cases. Both
profiles need the real UI (a `make build` binary, a release binary/container, or the Vite dev server
on port 5173); the placeholder page from a plain `go run .` is not enough.

- **`fresh`** — an empty SQLite database. Start the app with a database file that does not exist yet
  (for example `TRAGGO_DATABASE_CONNECTION=manual-test.db`), then sign in with the default admin
  credentials. The server creates `admin` / `admin` on first start when the users table is empty.
  To reset the profile, stop the server and delete the database file.
- **`seeded`** — a database with sample users, tag definitions, and time spans. Run the seeder
  described in [runbook.md](../runbook.md#sample-data), then start the app against the seeded
  database and sign in as `admin` / `admin`. Delete the database file to reset.

Things to know while testing:

- The SPA uses hash routing, so routes live after `#` (for example
  `http://localhost:3030/#/user/tags`).
- Time-dependent screens use the current date and timezone. Steps say "today" and "this week"
  rather than fixed dates.
- Data that a case creates itself (tags, spans, dashboards, devices, users) comes from its own steps
  unless listed under Preconditions.

## Cases

| ID | Title | Description | Area | Last run | Status |
| --- | --- | --- | --- | --- | --- |
| [MT-001](./001-first-run-as-default-admin.md) | First run as default admin | Start a fresh instance, sign in as admin/admin, and land on the timesheet. | auth | 2026-12-27 | pass |
| [MT-002](./002-sign-in-and-stay-signed-in.md) | Sign in and stay signed in | Sign in, stay signed in with "Remember me", log out, and sign in again. | auth | 2026-12-27 | pass |
| [MT-003](./003-sign-in-with-sso.md) | Sign in with SSO | Sign in through a configured OpenID Connect provider. | auth | 2026-12-27 | blocked |
| [MT-004](./004-track-time-with-a-timer.md) | Track time with a timer | Start a timer with tags and a note, see it running, and stop it. | timespans | 2026-12-27 | pass |
| [MT-005](./005-log-past-time.md) | Log past time | Add a completed time span with explicit start and end times. | timespans | 2026-12-27 | pass |
| [MT-006](./006-correct-a-time-entry.md) | Correct a time entry | Edit a span's tags, times, and note inline, then delete another span. | timespans | 2026-12-27 | pass |
| [MT-007](./007-resume-recent-work.md) | Resume recent work | Quick-start a recent tag set, continue a span, and copy tags into the tracker. | timespans | 2026-12-27 | pass |
| [MT-008](./008-review-recent-time.md) | Review recent time | Read today, this week, and per-day totals and load older spans. | timespans | 2026-12-27 | pass |
| [MT-009](./009-plan-time-on-the-calendar.md) | Plan time on the calendar | Browse calendar views, create a span from a slot, then edit and delete it. | timespans | 2026-12-27 | pass |
| [MT-010](./010-adjust-time-on-the-calendar.md) | Adjust time on the calendar | Drag and resize spans and start and stop a timer from the calendar. | timespans | 2026-12-27 | pass |
| [MT-011](./011-set-up-tags.md) | Set up tags | Create tags with colours from the tag page and the trackers tag selector. | tags | 2026-12-30 | pass |
| [MT-012](./012-rename-or-recolor-a-tag.md) | Rename or recolor a tag | Rename and recolour a tag and see the change on spans and dashboards. | tags | 2026-12-29 | pass |
| [MT-013](./013-remove-an-unused-tag.md) | Remove an unused tag | Create an unreferenced tag, delete it, and confirm it is gone from suggestions. | tags | 2026-12-27 | pass |
| [MT-014](./014-create-and-manage-dashboards.md) | Create and manage dashboards | Create a dashboard, find it in the sidebar, rename it, and delete it. | dashboards | 2026-12-27 | pass |
| [MT-015](./015-chart-time-by-tag.md) | Chart time by tag | Add a dashboard entry with tags, a range, and an interval; preview and save it. | dashboards | 2026-12-27 | pass |
| [MT-016](./016-try-every-visualization.md) | Try every visualization | Preview every chart and table type and every interval for a dashboard entry. | dashboards | 2026-12-31 | pass |
| [MT-017](./017-reuse-date-ranges.md) | Reuse date ranges | Create, rename, and delete a named range; bind an entry and use one-off ranges. | dashboards | 2026-12-27 | pass |
| [MT-018](./018-focus-on-specific-tags.md) | Focus on specific tags | Filter an entry with include and exclude tags and turn on totals. | dashboards | 2026-12-27 | pass |
| [MT-019](./019-arrange-a-dashboard.md) | Arrange a dashboard | Edit and delete entries, move and resize them, and switch layouts. | dashboards | 2026-12-27 | pass |
| [MT-020](./020-issue-an-api-token.md) | Issue an API token | Create a device, copy its one-time token, and call the GraphQL API with it. | devices | 2026-12-27 | pass |
| [MT-021](./021-manage-signed-in-devices.md) | Manage signed-in devices | Identify the current device, edit a device, and delete another device. | devices | 2026-12-27 | pass |
| [MT-022](./022-add-a-team-member.md) | Add a team member | As admin, create a regular user and an admin user and see both listed. | users | 2026-12-27 | pass |
| [MT-023](./023-manage-user-accounts.md) | Manage user accounts | As admin, edit a user's name, password, and admin flag, then delete a user. | users | 2026-12-27 | pass |
| [MT-024](./024-work-as-a-regular-user.md) | Work as a regular user | A non-admin signs in, has no admin area, and sees only their own data. | users | 2026-12-27 | pass |
| [MT-025](./025-personalize-appearance-and-input.md) | Personalize appearance and input | Change the theme and datetime input style and confirm both persist. | settings | 2026-12-27 | pass |
| [MT-026](./026-set-locale-and-week-start.md) | Set locale and week start | Change the date locale and first day of the week and see them applied. | settings | 2026-12-31 | pass |
| [MT-027](./027-choose-duration-format.md) | Choose duration format | Switch the dashboard duration format between Days and Hours. | settings | 2026-12-27 | pass |
| [MT-028](./028-manage-profiles.md) | Manage profiles | Create, rename and delete profiles, moving or deleting entries first. | profiles | 2026-12-27 | pass |
| [MT-029](./029-switch-profiles-and-timers.md) | Switch profiles and keep timers running | Switch profiles without logging in, keep timers visible, and use All profiles. | profiles | 2026-12-27 | pass |
| [MT-030](./030-merge-an-account-into-a-profile.md) | Merge an account into a profile | As admin, merge a second account into a new or existing profile with conflict handling; confirm non-admins have no merge access. | profiles | 2026-12-29 | pass |
| [MT-031](./031-create-and-edit-a-quick-add-item.md) | Create and edit a quick-add item | Create, edit, and remove a quick-add item and confirm the Tags field and suggestion list work. | quickadd | never | not_run |
| [MT-032](./032-export-time-spans.md) | Export time spans | Download CSV and JSON exports of a date range from Settings and verify tags, notes, and running timers. | settings | 2026-12-28 | pass |
| [MT-033](./033-tag-a-span-with-several-values.md) | Tag a span with several values of one key | Tag a span with two values for the same key, check duplicate rejection, edit a value, and see both in a dashboard. | timespans | 2026-12-28 | pass |
| [MT-034](./034-see-the-running-timer-anywhere.md) | See the running timer from any page and tab | Start a timer, check the header and tab title on other pages, stop and promote multiple timers from the header, and confirm the title resets. | timespans | 2026-12-29 | pass |
| [MT-035](./035-install-as-an-app.md) | Install Traggo as an app | Install Traggo on desktop, Android, and iOS, and confirm it opens standalone; optionally check a sub-path deployment. | deployment | 2026-12-29 | blocked |
| [MT-036](./036-copy-tags-between-profiles.md) | Copy tags between profiles | Copy selected profile tags into another profile and confirm skipped conflicts. | tags | 2026-12-30 | pass |
| [MT-037](./037-pin-quick-start-tag-sets.md) | Pin and unpin quick-start tag sets | Pin quick-start sets to a profile or all profiles and unpin them. | quickadd | 2026-12-30 | pass |
| [MT-038](./038-color-calendar-by-tag.md) | Color calendar entries by tag | Turn on first-tag calendar coloring, check legibility across themes, and confirm persistence. | settings | 2027-01-01 | pass |

## Coverage map

| Surface | Route | Cases |
| --- | --- | --- |
| Login | `#/user/login` | MT-001, MT-002, MT-003 |
| Deployment: first run / default admin | server start with empty database | MT-001 |
| Deployment: OIDC | `/auth/oidc/*`, `#/user/login` | MT-003 |
| Install as an app | `/`, `manifest.json`, icons | MT-035 |
| Timesheet list | `#/timesheet/list` | MT-004, MT-005, MT-006, MT-007, MT-008, MT-029, MT-033, MT-034, MT-037 |
| Calendar | `#/timesheet/calendar` | MT-009, MT-010, MT-038 |
| Profiles | `#/user/profiles` | MT-028, MT-029, MT-030 |
| Tags | `#/user/tags` | MT-011, MT-012, MT-013, MT-036 |
| Quick-add | `#/user/quick-add` | MT-031 |
| Dashboards list | `#/dashboards` | MT-014 |
| Dashboard detail and statistics | `#/dashboard/:id` | MT-015, MT-016, MT-017, MT-018, MT-019, MT-027, MT-033 |
| Devices | `#/user/devices` | MT-020, MT-021 |
| Users (admin) | `#/admin/users` | MT-022, MT-023, MT-024, MT-030 |
| Settings | `#/user/settings` | MT-025, MT-026, MT-027, MT-032, MT-038 |
| Navigation shell (sidebar, profile switcher, user menu, version, active-timer header and tab title) | all pages | MT-001, MT-002, MT-014, MT-024, MT-029, MT-034 |

## Retired IDs

None.

---
_Traggo was created by [Jannis Mattheis](https://github.com/jmattheis) as [traggo/server](https://github.com/traggo/server). This page was written for the fork from the current code and is licensed under the [GPL-3.0](../../LICENSE)._
