# Terminology

## Time span

A time span is one tracked interval. It has a start time, an optional end time, any number of tags, and a note.

A time span with no end is a running timer. You can have several timers running at once, and you can start, stop, copy, edit, and delete spans. Traggo keeps the original time zone of each span, so calendar and day views show the local time you recorded.

## Tag

A tag is a key/value pair attached to a time span, displayed as `key:value`. Keys are lowercase and cannot contain spaces; values are free-form strings. For example, you might use a `project` tag with values like `traggo`, or a `type` tag with values like `email`, `programming`, and `meeting`. A time span can have several values for the same key (for example `pet:a` and `pet:b`), but not the same `key:value` twice.

Each user defines their own tag keys and colours. A tag definition can have an optional description, shown in tag settings and in tag suggestions. Tag definitions provide suggestions for tag keys and values, and colours are used in the UI and dashboards. Renaming a tag updates its time spans, its definition, and dashboard entries that reference it. Deleting a tag removes it from time spans and is blocked while a dashboard entry still references the key.

## Dashboard

A dashboard is a collection of entries (charts or tables) and optional named date ranges. An entry selects tag keys, optional include/exclude tag filters, an aggregation interval, and a date range. Entries have a title and can optionally show a total row.

Chart types are `PieChart`, `BarChart`, `StackedBarChart`, `LineChart`, `VerticalTable`, and `HorizontalTable`. Aggregation intervals are `hourly`, `daily`, `weekly`, `monthly`, `yearly`, and `single` (one total for the whole range). Entries can use a named range or an inline range. A span with several values of a selected key counts its full duration toward each value, so totals across that key can be more than the tracked time.

## Date ranges

A range has a `from` and a `to` value.

Static ranges use RFC3339 timestamps, for example `2026-01-01T00:00:00Z`.

Relative ranges start with `now` and accept `+`, `-`, and `/` operations with the units `s` (second), `m` (minute), `h` (hour), `d` (day), `w` (week), `M` (month), and `y` (year). The `/unit` operation rounds to the start of the unit for `from` or the end of the unit for `to`. Week boundaries follow the user's first-day-of-week setting.

Examples: `now-1d`, `now/w`, `now-1M/M`, and `now-1w/w+5d`.

## Devices

A login creates a device. Devices can be set to expire after one hour of inactivity (`ShortExpiry`), 30 days of inactivity (`LongExpiry`), or never (`NoExpiry`; its browser session cookie lasts one year and its token remains valid until the device is removed).

Manage devices at `/user/devices` (linked from Settings), where you can create a device and copy its authentication token. API clients send the token as `Authorization: Bearer <token>`; legacy `Authorization: traggo <token>` still works. See [GraphQL API](./api.md#authentication) for authentication details.

An **API token** is a device created for scripts and services, optionally with an absolute expiry (`expiresInDays`, stored as `Device.expiresAt`). A device expires when either its absolute expiry passes or its inactivity expiry elapses. API tokens have their owner's full permissions; per-token scopes are not supported.

## Users

Each user's profiles, time spans, tags, dashboards, quick-add items, settings, and devices are isolated from other users. Admins can create, edit, and delete users at `/admin/users`. On an empty database, the server creates an initial admin from `TRAGGO_DEFAULT_USER_NAME` and `TRAGGO_DEFAULT_USER_PASS`.

## Profile

A profile is a partition of one user's time spans, tag definitions, dashboards and custom quick-add items (for example Work and Personal). Each user has at least one profile; on upgrade or user creation the first profile is named `Default`. A profile can be created, renamed, and deleted; deletion first requires its time entries to be moved to another profile or deleted, and its tags, dashboards and quick-add items are deleted with it. The last profile cannot be deleted.

The UI shows a profile switcher when a user has two or more profiles and remembers the last concrete profile chosen; **All profiles** is a transient view that shows spans, calendar and totals across profiles and does not allow creating time. API clients select a profile per request with the `X-Traggo-Profile` header (`<profile id>` or `all`); when it is absent the user's oldest profile is used.

## Account merge

Account merge moves an existing Traggo account into one or more profiles of another account in one transaction: its time entries (running timers included), tag definitions, dashboards and quick-add sets move, and the source account is deleted with its devices and API tokens revoked and its settings dropped. Account merge is admin-only: an admin can merge any two accounts from Users, including into their own account, except using the signed-in account as the source. Each source profile goes to a new profile (named after the source account by default) or an existing profile. On a tag-key conflict the destination's definition wins and the conflicting keys are reported; colliding dashboard, quick-add and new-profile names get a numbered suffix. A merge can be previewed with a dry run before it is committed.

## User settings

Each user can change these settings at `/user/settings`:

- **Theme:** `GruvboxDark`, `GruvboxLight`, `MaterialDark`, or `MaterialLight`
- **Date locale:** `American`, `American24h`, `German`, `Australian`, `British`, or `ISO8601`
- **First day of the week:** `Monday` through `Sunday`
- **Datetime input style:** `Fancy` or `Native`
- **Dashboard duration format:** `Days` or `Hours`
- **Calendar entry color:** `Generated` or `Tag`

Defaults are `GruvboxDark`, `American`, `Monday`, `Fancy`, `Days`, and `Generated`. Changing the date locale requires a page reload to apply fully. With calendar entry color set to `Tag`, an entry uses the color of its first tag in stored order (falling back to the generated color for untagged spans or tags without a valid hex color); running timers follow the same rule.

---
_Traggo was created by [Jannis Mattheis](https://github.com/jmattheis) as [traggo/server](https://github.com/traggo/server). This page was written for the fork from the current code and is licensed under the [GPL-3.0](../LICENSE)._
