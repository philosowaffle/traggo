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

API clients send the token in the `Authorization` header with the `traggo` scheme, not `Bearer`:

```text
Authorization: traggo <token>
```

> `Authorization: Bearer <token>` does not work. Use `Authorization: traggo <token>`.

With `cookie: true`, `login` also sets an `HttpOnly` `traggo` cookie. That cookie is meant for browsers and is sent automatically by the UI. The `token` query parameter is also accepted, but is discouraged because URLs end up in proxy and browser logs.

### Device types and expiry

| Type | Expiry |
| --- | --- |
| `ShortExpiry` | 1 hour of inactivity |
| `LongExpiry` | 30 days of inactivity |
| `NoExpiry` | Never expires |

Use `LongExpiry` or `NoExpiry` for scripts. A device expires after its type's period of inactivity, so a script that runs regularly keeps the device active.

### Tokens without your password

To avoid putting your password in a script, create a device while logged in instead:

```graphql
mutation {
  createDevice(name: "sync-script", type: LongExpiry) {
    token
  }
}
```

You can also do the same in the UI on the Devices page at `/user/devices`, which shows the token once. This is the recommended way to set up a long-lived script token.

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
  -H "Authorization: traggo $TOKEN" \
  -d '{"query": "mutation { createTag(key: \"project\", color: \"#ff0000\", description: \"Work projects\") { key color description usages } }"}' | jq .
```

`description` is optional when creating a tag. On `updateTag`, leaving `description` out keeps the current value; pass `""` to clear it.

List tags:

```bash
curl -s "$TRAGGO_URL/graphql" \
  -H 'Content-Type: application/json' \
  -H "Authorization: traggo $TOKEN" \
  -d '{"query": "{ tags { key color description usages profileId } }"}' | jq .
```

Start a timer with the tag and capture its id:

```bash
ID=$(curl -s "$TRAGGO_URL/graphql" \
  -H 'Content-Type: application/json' \
  -H "Authorization: traggo $TOKEN" \
  -d '{"query": "mutation { createTimeSpan(start: \"2026-12-25T09:00:00Z\", tags: [{key: \"project\", value: \"traggo\"}], note: \"write docs\") { id start end tags { key value } note } }"}' \
  | jq -r '.data.createTimeSpan.id')
echo "$ID"
```

List running timers:

```bash
curl -s "$TRAGGO_URL/graphql" \
  -H 'Content-Type: application/json' \
  -H "Authorization: traggo $TOKEN" \
  -d '{"query": "{ timers { id start end tags { key value } note } }"}' | jq .
```

Stop the timer, passing the id as a GraphQL variable:

```bash
curl -s "$TRAGGO_URL/graphql" \
  -H 'Content-Type: application/json' \
  -H "Authorization: traggo $TOKEN" \
  -d "$(jq -n --argjson id "$ID" '{query: "mutation Stop($id: Int!, $end: Time!) { stopTimeSpan(id: $id, end: $end) { id start end tags { key value } note } }", variables: {id: $id, end: "2026-12-25T09:30:00Z"}}')" | jq .
```

List time spans in a date range:

```bash
curl -s "$TRAGGO_URL/graphql" \
  -H 'Content-Type: application/json' \
  -H "Authorization: traggo $TOKEN" \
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
  -H "Authorization: traggo $TOKEN" \
  -d '{"query": "mutation { logout }"}' | jq .
```

## Things to know

- Time values are RFC3339 timestamps with an offset, for example `2026-12-25T09:00:00Z`.
- `note` is required on `createTimeSpan` and `updateTimeSpan`; pass `""` when you don't want one.
- Tags must exist before you can attach them to a time span. Keys are lowercase and cannot contain spaces; creating a duplicate key errors. A span can have several values for the same key (for example `pet:a` and `pet:b`), but the exact same `key:value` pair cannot be repeated. `replaceTimeSpanTags` works on exact `key:value` pairs: it preserves other values of the same key, creates no duplicate when the `to` pair already exists, is a no-op when `from` and `to` are equal, and the `override` mode no longer changes the result.
- `timers` returns running spans, and `timeSpans` returns only ended spans.
- A range is inclusive, returns spans that overlap it, and compares wall-clock time (the offset in the query arguments is ignored). Results come back newest first, and each span keeps its original offset.
- Pagination: `pageSize` defaults to 100 and is capped at 100. Pass back the returned `offset`, `startId`, and `pageSize` to get the next page. `hasMore` is currently unreliable; stop when a page has fewer than `pageSize` items.

## Errors and limits

Errors use the standard GraphQL shape, usually with HTTP 200:

```json
{"errors": [{"message": "you need to login", "extensions": {"code": "UNAUTHENTICATED"}}]}
```

Unauthenticated data queries return an error, while `currentUser` returns `null`. A request body larger than the limit is rejected with HTTP 413 and code `REQUEST_BODY_TOO_LARGE`. A query over the complexity limit returns an error with code `COMPLEXITY_LIMIT_EXCEEDED`. Both limits are configurable through `TRAGGO_GRAPHQL_MAX_BODY_BYTES` and `TRAGGO_GRAPHQL_COMPLEXITY_LIMIT`; see [Configuration](./configuration.md).

## Full reference

[`schema.graphql`](../schema.graphql) is the full API contract: every query, mutation, input type, and enum. It is a schema, not a query you can send.

For interactive exploration, open `/graphql` in a browser to use the built-in Playground, which provides introspection, autocomplete, and documentation. The Playground is only served when the browser's `Accept` header includes `text/html` and does not include `application/json`. To use it while logged in, sign in to the UI first so the cookie applies, or set the `Authorization: traggo <token>` header in the Playground's headers panel.

---

_Traggo was created by [Jannis Mattheis](https://github.com/jmattheis) as [traggo/server](https://github.com/traggo/server). This page was written for the fork from the current code and is licensed under the [GPL-3.0](../LICENSE)._
