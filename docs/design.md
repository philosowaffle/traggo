# Design

Product and domain overview of traggo. For implementation details see [architecture.md](./architecture.md), for development and operations see [runbook.md](./runbook.md), and for significant technical choices see [decisions/](./decisions/).

## Purpose and scope

Traggo is a self-hosted, tag-based time tracking tool, originally created by Jannis Mattheis and now maintained as a community fork of the archived `traggo/server` project. In traggo there are no tasks; tracking consists of tagged time spans. Users decide what to track by defining their own tag keys and values (for example `project=traggo` or `type=meeting`), and can analyse the result with customizable dashboards.

- **Self-hosted**: runs as a single Go binary with the UI embedded, or as a Docker image; data lives in a local SQLite database by default.
- **Single user or multi-user**: an admin user manages other users and devices; each user has their own time spans, tag definitions, dashboards, settings, and devices.
- **Web-first**: a React single-page app is the main interface; device tokens support scripted or external clients over the GraphQL API.
- **License**: GPL-3.0, matching upstream.

Non-goals and boundaries:

- Not a task manager, issue tracker, or billing/invoicing system; there are no tasks, projects, or clients as first-class entities. Any such structure is expressed with tags.
- Not a hosted SaaS and no telemetry; the user runs and owns the server and data.
- SQLite is the supported default and the only backend for statistics. Postgres and MySQL/MariaDB startup plus tag/timespan CRUD are smoke-tested in CI (see [architecture.md](./architecture.md#persistence)).
- User documentation (install, configuration, terminology) lives in this repo under [docs/](./README.md); the archived upstream site is no longer referenced.

## Domain concepts

- **Tag**: a key/value pair attached to a time span (for example `type=programming`). A **tag definition** is a per-user record for a key with a display colour; definitions drive tag suggestions and dashboard colours, while values are free-form strings. Keys are lowercased, cannot contain spaces, and are unique per user in application code. Renaming a tag updates all time spans, tag definitions, and dashboard references; deleting a tag removes its span tags and is blocked if a dashboard entry references it.
- **Time span**: a tracked interval with a start, an optional end, tags, and a note. A span with no end is a running timer; users can have multiple active timers and can start, stop, copy, edit, and delete spans. Times are stored both as UTC instants and as the user's local wall-clock time with the UTC offset, so calendar and day-boundary views preserve the local time and original time zone. `oldStart` is a computed value returned on updates, not persisted.
- **Dashboard**: a per-user collection of **entries** (charts or tables) and named **date ranges**. An entry selects tag keys, optional include/exclude tag filters, an aggregation interval (`hourly`, `daily`, `weekly`, `monthly`, `yearly`, or `single` for one total), and either a named range or an inline relative/static range. Entries have a title, an optional total row, a chart type (`PieChart`, `BarChart`, `StackedBarChart`, `LineChart`, `VerticalTable`, or `HorizontalTable`), and independent desktop/mobile grid positions. Charts are backed by `statistics` queries that aggregate tracked time per tag value over the selected intervals.
- **Statistics**: aggregated time spent per tag key/value across one or more ranges, bucketed by interval. `stats` accepts explicit ranges, tag keys, and required/excluded tag filters; `stats2` builds ranges from a relative range expression and the user's week settings before delegating to `stats`.
- **Device**: a login/session token for a user. Devices have a name and an expiry type (`ShortExpiry`: 1 hour of inactivity, `LongExpiry`: 30 days of inactivity, `NoExpiry`: never expires by inactivity; its browser session cookie lasts one year). An API token is a device created with an optional absolute expiry (`ExpiresAt`); it stops working when either its absolute expiry passes or its inactivity expiry elapses. The web UI stores a session cookie backed by a device; the devices page lists devices and creates API tokens whose token can be used as `Authorization: Bearer <token>` (legacy `Authorization: traggo <token>` still works). Users can remove their own devices; admins can impersonate other users, including through their own API tokens.
- **User and settings**: users have a name, bcrypt-hashed password, and an `admin` flag. Each user has UI settings: theme (`GruvboxDark`, `GruvboxLight`, `MaterialDark`, `MaterialLight`), date locale (`American`, `American24h`, `German`, `Australian`, `British`, `ISO8601`), first day of the week (`Monday`-`Sunday`), datetime input style (`Fancy`, `Native`), dashboard duration format (`Days`, `Hours`), and calendar entry color (`Generated`, `Tag`). Defaults are `GruvboxDark`, `American`, `Monday`, `Fancy`, `Days`, and `Generated` until the user saves settings.

The entity relationships and storage details are in the mermaid ER diagram in [architecture.md](./architecture.md#domain-model).

## Main user flows

1. **First run and sign in**: on an empty database the server creates an admin user from `TRAGGO_DEFAULT_USER_NAME` / `TRAGGO_DEFAULT_USER_PASS` (default `admin` / `admin`; change these before first start). A visitor is redirected to `/user/login`; logging in creates a device and session cookie, with a "remember me" choice mapping to `LongExpiry` or `ShortExpiry`. Admins can create other users from `/admin/users` and manage devices from `/user/devices`.
2. **Track time**: on `/timesheet/list` the user starts a timer with tags and an optional note, sees active timers alongside completed spans for the day, and stops, edits, or deletes them. `/timesheet/calendar` shows spans for a date range on a calendar and supports creating and editing spans there. Tag suggestions come from the user's tag definitions and existing values.
3. **Manage tags**: on `/user/tags` the user creates tag definitions with a colour, renames or recolours existing keys, and deletes tags. Renames propagate to time spans and dashboard entries; deletion is refused while a dashboard entry still references the tag.
4. **Build and view dashboards**: on `/dashboards` the user creates dashboards and opens `/dashboard/:id` to add entries, choose an interval and range, filter by included/excluded tags, and arrange charts and tables in a responsive grid. Named ranges are created on the dashboard for reuse; entries can also define one-off relative or static ranges.
5. **Adjust settings and devices**: `/user/settings` changes theme, date locale, first day of the week, and datetime input style, which affect calendar rendering, week boundaries, and statistics bucketing. `/user/devices` creates API tokens and manages device expiry. Logging out calls the `logout` mutation, which revokes the current device and clears the session cookie.

## UI surface

The SPA is built from `ui/src` and uses client-side routing through `HashRouter`; the Go server only serves the shell and assets.

| Route | Screen | Main modules under `ui/src/` |
| --- | --- | --- |
| `/user/login` | Login | `login/LoginPage.tsx`, `login/LoginForm.tsx` |
| `/timesheet/list` | Daily time-sheet list and active trackers | `timespan/DailyPage.tsx`, `timespan/Tracker.tsx`, `timespan/ActiveTrackers.tsx`, `timespan/DoneTrackers.tsx`, `timespan/TimeSpan.tsx` |
| `/timesheet/calendar` | Calendar view | `timespan/calendar/CalendarPage.tsx`, `timespan/calendar/FullCalendarStyling.tsx`, `timespan/calendar/eventColor.ts` |
| `/dashboards`, `/dashboard/:id` | Dashboard list and detail | `dashboard/DashboardsPage.tsx`, `dashboard/DashboardPage.tsx`, `dashboard/DateRanges.tsx`, `dashboard/Entry/*` |
| `/user/tags` | Tag management | `tag/TagPage.tsx`, `tag/AddTagDialog.tsx`, `tag/TagSelector.tsx`, `tag/FormTagSelector.tsx` |
| `/user/devices` | Device management | `devices/DevicesPage.tsx`, `devices/AddDeviceDialog.tsx` |
| `/user/settings` | User settings | `setting/SettingsPage.tsx`, `provider/ThemeProvider.tsx`, `provider/UserSettingsProvider.tsx` |
| `/admin/users` (admin only) | User management | `user/UsersPage.tsx`, `user/AddUserDialog.tsx` |
| all pages | Navigation shell, dashboard list, logout, version, running-timer header and tab title | `common/Page.tsx`, `common/ActiveTimerIndicator.tsx` |

The folder-to-backend-feature mapping, component/provider structure, and GraphQL operation locations are described in [architecture.md](./architecture.md#frontend).

## Where implementation lives

- [architecture.md](./architecture.md): package map, request and GraphQL data flow, GraphQL/codegen workflow (including adding a field end to end), domain model ER diagram, persistence, auth/sessions, frontend embedding, configuration surface, conventions, testing, dependencies, and known gaps.
- [decisions/](./decisions/): retroactive ADRs for the significant existing technical choices (GraphQL/gqlgen, GORM + AutoMigrate, device-token auth, embedded SPA, dual time storage, tag-based domain, SQL statistics, environment configuration).
- [runbook.md](./runbook.md): prerequisites, clean-clone setup, build and codegen commands, configuration reference, Docker/deployment, backup notes, releases, CI, and troubleshooting.
- [process.md](./process.md): contributor workflow and conventions, including which standards are still targets.
- [README.md](./README.md): index of user and contributor docs (install, configuration, dev setup, terminology).
