# GraphQL API

Traggo's web UI talks to the same GraphQL API that scripts can use. Everything the UI can do is available there, and the examples below show how to authenticate and run the most common tasks from a shell.

## Endpoint

`POST <base-url>/graphql` on the same origin and port as the UI (default `http://localhost:3030/graphql`). Send a JSON body with the following shape and `Content-Type: application/json`:

```json
{"query": "query { version { name } }", "variables": {}}
```

`GET` is also supported, with the query in the URL. `<base-url>` is wherever you serve Traggo, so include any subpath or reverse-proxy prefix you use.

## Authentication

### Log in and get a token

Call the `login` mutation with a username, password, device name, device type, and whether to also set a browser cookie:

```graphql
mutation {
  login(username: "admin", pass: "admin", deviceName: "graphql-docs", type: LongExpiry, cookie: false) {
    token
  }
}
```

The returned `token` is shown only when the device is created. It is stored hashed on the server and cannot be retrieved again.

### Send the token

API clients send the token in the `Authorization` header. `Bearer` is recommended:

```text
Authorization: Bearer <token>
```

The legacy `Authorization: traggo <token>` scheme is still accepted, as is a lowercase `bearer` scheme (header schemes are case-insensitive).

With `cookie: true`, `login` also sets an `HttpOnly` `traggo` cookie. That cookie is meant for browsers and is sent automatically by the UI. The `token` query parameter is also accepted, but is discouraged because URLs end up in proxy and browser logs.

### Device types and expiry

| Type | Expiry |
| --- | --- |
| `ShortExpiry` | 1 hour of inactivity |
| `LongExpiry` | 30 days of inactivity |
| `NoExpiry` | Never expires by inactivity |

A device can also have an **absolute** expiry. Absolute expiry is set at creation with `expiresInDays` (1 to 3650 days) and stored in `Device.expiresAt`. A device expires when **either** its absolute expiry has passed **or** its inactivity expiry has elapsed. `expiresAt` is `null` when no absolute expiry was set. Inactivity expiry keeps working as before, so a script that runs regularly keeps a sliding-expiry device active, while an absolute expiry ends the token on schedule no matter how often it is used.

Use `NoExpiry` with `expiresInDays` (or no expiry at all) for scripts.

### Tokens without your password

To avoid putting your password in a script, create an API token while logged in instead. An API token is a device created with an optional absolute expiry:

```graphql
mutation {
  createDevice(name: "sync-script", type: NoExpiry, expiresInDays: 90) {
    token
  }
}
```

Omit `expiresInDays` for a token that never expires. Listing devices (`devices`) shows `name`, `createdAt`, `expiresAt` (or `null`), `activeAt` (last used) and `type`; the raw token is never returned again.

You can also create and revoke API tokens in the UI on the Devices page at `/user/devices` (linked from User → Settings). The dialog offers 30 days, 90 days (default), 365 days, or Never, and shows the token once. This is the recommended way to set up a long-lived script token.

An API token acts as its owning user with that user's full permissions. In particular, an admin user's token has admin rights, including `X-Traggo-Impersonate`.

### Revoke

`logout` revokes the current token and clears the session cookie. To revoke another device, call `removeDevice(id: <id>)` or remove it on the Devices page.

### Single sign-on and rate limits

When `TRAGGO_OIDC_DISABLE_PASSWORD_LOGIN=true`, the `login` mutation fails with `password login is disabled, use single sign-on`. Sign in through single sign-on in the browser, then create a device token on the Devices page. Failed password logins are throttled per username. See [Configuration](./configuration.md) for `TRAGGO_OIDC_*`, `TRAGGO_LOGIN_MAX_ATTEMPTS`, and `TRAGGO_LOGIN_ATTEMPT_WINDOW`.

All data is scoped to the token's user. The `users` query is admin-only.

### Profiles

Time spans, tag definitions, dashboards and quick-add sets belong to one **profile** within the user account. Select the profile for each request with the `X-Traggo-Profile` header:

```text
X-Traggo-Profile: 2
```

Use `X-Traggo-Profile: all` to read across every profile (list, calendar and totals only; creating time requires a single profile). When the header is missing, the server uses the user's oldest profile, so existing scripts keep working unchanged. Query `profiles { id name timeSpanCount }` to discover profile ids, and use the `createProfile`, `updateProfile`, `removeProfile`, `moveProfileTimeSpans` and `setLastProfile` mutations to manage them. Running timers are returned from every profile regardless of the header, each with its `profileId`. See [Profiles](./terminology.md#profile).

## Examples

The examples assume `curl` and `jq` are installed and that Traggo is running at `http://localhost:3030` with a fresh database, so the default `admin` / `admin` account exists. Run the blocks in order in one shell session; only change `TRAGGO_URL` if your instance lives elsewhere.

Set the base URL and log in. The username and password are sent as GraphQL variables rather than interpolated into the query string:

```bash
TRAGGO_URL=http://localhost:3030
TOKEN=$(curl -s "$TRAGGO_URL/graphql" \
  -H 'Content-Type: application/json' \
  -d '{"query": "mutation Login($username: String!, $pass: String!) { login(username: $username, pass: $pass, deviceName: \"graphql-docs\", type: LongExpiry, cookie: false) { token } }", "variables": {"username": "admin", "pass": "admin"}}' \
  | jq -r '.data.login.token')
echo "$TOKEN"
```

The login mutation returns this response (trimmed):

```json
{
  "data": {
    "login": {
      "token": "4sN5m2Q8b7..."
    }
  }
}
```

Create a tag:

```bash
curl -s "$TRAGGO_URL/graphql" \
  -H 'Content-Type: application/json' \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"query": "mutation { createTag(key: \"project\", color: \"#ff0000\", description: \"Work projects\") { key color description usages } }"}' | jq .
```

`description` is optional when creating a tag. `color` must be a `#`-prefixed 3- or 6-digit hex value (case-insensitive, stored lowercase). On `updateTag`, leaving `description` out keeps the current value; pass `""` to clear it.

List tags:

```bash
curl -s "$TRAGGO_URL/graphql" \
  -H 'Content-Type: application/json' \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"query": "{ tags { key color description usages profileId } }"}' | jq .
```

Start a timer with the tag and capture its id:

```bash
ID=$(curl -s "$TRAGGO_URL/graphql" \
  -H 'Content-Type: application/json' \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"query": "mutation { createTimeSpan(start: \"2026-12-25T09:00:00Z\", tags: [{key: \"project\", value: \"traggo\"}], note: \"write docs\") { id start end tags { key value } note } }"}' \
  | jq -r '.data.createTimeSpan.id')
echo "$ID"
```

List running timers:

```bash
curl -s "$TRAGGO_URL/graphql" \
  -H 'Content-Type: application/json' \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"query": "{ timers { id start end tags { key value } note } }"}' | jq .
```

Stop the timer, passing the id as a GraphQL variable:

```bash
curl -s "$TRAGGO_URL/graphql" \
  -H 'Content-Type: application/json' \
  -H "Authorization: Bearer $TOKEN" \
  -d "$(jq -n --argjson id "$ID" '{query: "mutation Stop($id: Int!, $end: Time!) { stopTimeSpan(id: $id, end: $end) { id start end tags { key value } note } }", variables: {id: $id, end: "2026-12-25T09:30:00Z"}}')" | jq .
```

List time spans in a date range:

```bash
curl -s "$TRAGGO_URL/graphql" \
  -H 'Content-Type: application/json' \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"query": "query Spans($from: Time!, $to: Time!) { timeSpans(fromInclusive: $from, toInclusive: $to) { timeSpans { id start end tags { key value } note } cursor { offset startId pageSize } } }", "variables": {"from": "2026-12-25T00:00:00Z", "to": "2026-12-26T00:00:00Z"}}' | jq .
```

The range query returns this response (trimmed):

```json
{
  "data": {
    "timeSpans": {
      "timeSpans": [
        {
          "id": 1,
          "start": "2026-12-25T09:00:00Z",
          "end": "2026-12-25T09:30:00Z",
          "tags": [
            {
              "key": "project",
              "value": "traggo"
            }
          ],
          "note": "write docs"
        }
      ],
      "cursor": {
        "offset": 1,
        "startId": 1,
        "pageSize": 100
      }
    }
  }
}
```

The timestamps in these examples are fixed literals so the blocks run as written. Real scripts usually generate the current time, for example with `date -u +%Y-%m-%dT%H:%M:%SZ`.

Optionally, log out and revoke the token:

```bash
curl -s "$TRAGGO_URL/graphql" \
  -H 'Content-Type: application/json' \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"query": "mutation { logout }"}' | jq .
```

## Export time spans

`GET <base-url>/export/timespans` downloads the current user's time spans in a date range as CSV or JSON. It uses the same authentication as `/graphql` (see [Authentication](#authentication)): send `Authorization: Bearer <token>`, a browser session cookie, or `token` in the query string. Scripts should prefer the header because query strings end up in logs. Only the requesting user's data is ever exported; there is no user parameter.

```bash
curl -s -G "$TRAGGO_URL/export/timespans" \
  -H "Authorization: Bearer $TOKEN" \
  -d format=csv -d from=2026-12-01 -d to=2026-12-31
```

### Query parameters

| Parameter | Required | Values |
| --- | --- | --- |
| `format` | yes | `csv` or `json` |
| `from` | yes | RFC3339 (`2026-12-01T09:00:00-07:00`) or a date (`2026-12-01`) |
| `to` | yes | RFC3339 or a date (`2026-12-31`) |

A date `from` means `00:00:00` that day; a date `to` means the end of that day (`23:59:59.999999999`). When sending RFC3339 values with a `+` offset from a shell, URL-encode the `+` (`%2B`) or use `curl -G --data-urlencode`. The offset in the query arguments is ignored for range filtering; the comparison uses wall-clock time like the GraphQL `timeSpans` query.

The range is **inclusive** and selects spans that **overlap** it (`start <= to` and `end >= from`), returning each matching span whole rather than clipped. A running timer (`end` empty/`null`) is included when it started at or before `to`, even if it started before `from`. `from` after `to` returns `400`.

The profile scope follows the `X-Traggo-Profile` header: missing means the user's oldest profile, a profile id means that owned profile, and `all` means every profile. Running timers are filtered by that scope too, unlike the user-wide GraphQL `timers` query. Results are ordered oldest first (`start` ascending), the opposite of the GraphQL list, and each timestamp keeps the span's stored offset.

### Formats

CSV has a header row and columns `start,end,duration_seconds,tags,note`, RFC 4180 quoting (via Go's `encoding/csv`) with CRLF line endings and UTF-8 without a BOM. `duration_seconds` is whole seconds (truncated). Tags are one cell with `key:value` pairs joined by `;` in stored order, without escaping inside the cell; if a tag value contains `;` or `:` the CSV cell is ambiguous, so **JSON is the lossless format**. Notes are exported verbatim; values are not rewritten to guard against spreadsheet formula injection (for example leading `=`, `+`, `-`, `@`), so open untrusted exports with care. For non-ASCII data in Excel, use Data > From Text/CSV rather than double-clicking the file.

JSON is a top-level array of objects with fields `start`, `end`, `durationSeconds`, `tags` (an array of `{"key": ..., "value": ...}`), and `note`. An empty range returns `[]`. CSV still writes the header row.

Running timers are included in both formats with no end and no duration: CSV leaves the `end` and `duration_seconds` cells empty, and JSON writes `null` for both.

The response sets `Content-Type: text/csv; charset=utf-8` or `application/json; charset=utf-8`, `Content-Disposition: attachment; filename="traggo-timespans-<fromDate>_<toDate>.<ext>"` (dates in `YYYY-MM-DD`), and `Cache-Control: no-store`. Errors are `text/plain`: `400` for missing or invalid parameters, `401` `you need to login` when unauthenticated, `404` `profile not found` for an unowned profile header, and `500` for database errors. Other HTTP methods return `405`.

### Examples

Download December 2026 as CSV using dates:

```bash
curl -s -G "$TRAGGO_URL/export/timespans" \
  -H "Authorization: Bearer $TOKEN" \
  --data-urlencode 'format=csv' \
  --data-urlencode 'from=2026-12-01' \
  --data-urlencode 'to=2026-12-31' \
  -o traggo-timespans.csv
```

Download every profile as JSON using an RFC3339 range and the profile header:

```bash
curl -s -G "$TRAGGO_URL/export/timespans" \
  -H "Authorization: Bearer $TOKEN" \
  -H 'X-Traggo-Profile: all' \
  --data-urlencode 'format=json' \
  --data-urlencode 'from=2026-12-01T00:00:00+02:00' \
  --data-urlencode 'to=2026-12-31T23:59:59+02:00'
```

Example JSON record for a finished span and a running timer:

```json
[
  {
    "start": "2026-12-01T09:00:00-07:00",
    "end": "2026-12-01T10:30:00-07:00",
    "durationSeconds": 5400,
    "tags": [{"key": "project", "value": "traggo"}],
    "note": "write docs"
  },
  {
    "start": "2026-12-28T08:00:00-07:00",
    "end": null,
    "durationSeconds": null,
    "tags": [],
    "note": ""
  }
]
```

The UI exposes the same download on the Settings page (`#/user/settings`) under "Export time spans", with From/To dates, a CSV/JSON format selector, and a note that running timers have an empty end and duration.

## Things to know

- Time values are RFC3339 timestamps with an offset, for example `2026-12-25T09:00:00Z`.
- `note` is required on `createTimeSpan` and `updateTimeSpan`; pass `""` when you don't want one.
- Tags must exist before you can attach them to a time span. Keys are lowercase and cannot contain spaces; creating a duplicate key errors. A span can have several values for the same key (for example `pet:a` and `pet:b`), but the exact same `key:value` pair cannot be repeated. `replaceTimeSpanTags` works on exact `key:value` pairs: it preserves other values of the same key, creates no duplicate when the `to` pair already exists, is a no-op when `from` and `to` are equal, and the `override` mode no longer changes the result.
- `timers` returns running spans, and `timeSpans` returns only ended spans.
- A range is inclusive, returns spans that overlap it, and compares wall-clock time (the offset in the query arguments is ignored). Results come back newest first, and each span keeps its original offset.
- Pagination: `pageSize` defaults to 100 and is capped at 100. Pass back the returned `offset`, `startId`, and `pageSize` to get the next page. `hasMore` is `true` only when at least one more span exists after the returned page; stop when it is `false`.

## Errors and limits

Errors use the standard GraphQL shape, usually with HTTP 200:

```json
{"errors": [{"message": "you need to login", "extensions": {"code": "UNAUTHENTICATED"}}]}
```

Unauthenticated data queries return an error, while `currentUser` returns `null`. A request body larger than the limit is rejected with HTTP 413 and code `REQUEST_BODY_TOO_LARGE`. A query over the complexity limit returns an error with code `COMPLEXITY_LIMIT_EXCEEDED`. Both limits are configurable through `TRAGGO_GRAPHQL_MAX_BODY_BYTES` and `TRAGGO_GRAPHQL_COMPLEXITY_LIMIT`; see [Configuration](./configuration.md).

## Full reference

[`schema.graphql`](../schema.graphql) is the full API contract: every query, mutation, input type, and enum. It is a schema, not a query you can send.

For interactive exploration, open `/graphql` in a browser to use the built-in Playground, which provides introspection, autocomplete, and documentation. The Playground is only served when the browser's `Accept` header includes `text/html` and does not include `application/json`. To use it while logged in, sign in to the UI first so the cookie applies, or set the `Authorization: Bearer <token>` header in the Playground's headers panel.

---

_Traggo was created by [Jannis Mattheis](https://github.com/jmattheis) as [traggo/server](https://github.com/traggo/server). This page was written for the fork from the current code and is licensed under the [GPL-3.0](../LICENSE)._
