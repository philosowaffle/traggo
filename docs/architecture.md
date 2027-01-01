# Architecture

Traggo is a self-hosted, tag-based time tracker shipped as a single Go binary (`module github.com/philosowaffle/traggo`). One `gorilla/mux` HTTP router serves a GraphQL API (`schema.graphql`) and a React single-page app (`ui/`) embedded in the binary when built with the `ui` build tag (plain `go build ./...` embeds a small placeholder page), backed by SQLite by default. Postgres and MySQL/MariaDB startup and tag/timespan CRUD are smoke-tested in CI; statistics remain SQLite-only (see [Persistence](#persistence)).

Related docs: [design.md](./design.md) for product scope and domain concepts, [runbook.md](./runbook.md) for setup, build, configuration and operations, [process.md](./process.md) for contributor workflow, and [decisions/](./decisions/) for retroactive architecture decision records.

## Overview

```mermaid
flowchart LR
    Browser["Browser SPA (React, HashRouter)"]

    subgraph Binary["traggo Go binary (default port 3030)"]
        Health["health.Wrap (/healthz, unauthenticated)"]
        Router["gorilla/mux router"]
        Auth["auth.Middleware (token hash -> user/device)"]
        GraphQL["/graphql handler (gqlgen + Playground)"]
        UI["ui.Register (embedded UI or placeholder)"]
        Resolvers["Domain resolvers (user, tag, device, timespan, statistics, setting, dashboard, quickadd, profile, merge)"]
        DB["database.New (GORM v1)"]
    end

    SQLite[("SQLite data/traggo.db")]

    Browser -->|HTTP| Health
    Health --> Router
    Router --> Auth
    Auth --> GraphQL
    Auth --> UI
    GraphQL --> Resolvers
    Resolvers --> DB
    DB --> SQLite
```

- The Go backend is the only process to deploy. `make build` (and release builds) compile the UI build (`ui/build`) into the binary with `-tags ui`; plain `go build ./...` and `go test ./...` compile with the placeholder UI in `ui/placeholder` and need no `ui/build`. The UI is served from the same origin as `/graphql`.
- `schema.graphql` at the repository root is the single API contract. It drives Go code generation (gqlgen) and TypeScript client code generation (Apollo CLI).
- SQLite is the supported default database path. Postgres and MySQL/MariaDB fresh-database startup, admin login, and tag/timespan CRUD are smoke-tested in CI; statistics remain SQLite-only (see [Persistence](#persistence)).

## Components

### Go package map

| Package / path | Responsibility | Internal dependencies |
| --- | --- | --- |
| `main.go` (package `main`) | Wiring: dispatch `traggo healthcheck` before startup, otherwise load config, init logger, open DB, ensure default admin via `database.EnsureDefaultUser`, start device cleanup goroutine, build router (`/graphql`, `/export/timespans` + OIDC routes + embedded UI) wrapped with `health.Wrap`, start server with configured timeouts. Build metadata (`BuildMode`, `BuildCommit`, `BuildVersion`, `BuildDate`) is injected via ldflags. | `auth`, `config`, `config/mode`, `database`, `device`, `export`, `graphql`, `health`, `logger`, `model`, `oidc`, `server`, `ui` |
| `config`, `config/mode` | Loads config from `TRAGGO_*` env vars and layered `.env` / `.ini` files via `envconfig` + `godotenv`; decodes the zerolog level; validates numeric bounds and timeouts; holds dev/prod build mode. | `config/mode` |
| `model` | GORM entities (`User`, `Profile`, `Device`, `TagDefinition`, `TimeSpan`, `TimeSpanTag`, `UserSetting`, `Dashboard`, `DashboardEntry`, `DashboardTagFilter`, `DashboardRange`, `QuickAddTagSet`, `QuickAddTagSetTag`, `QuickStartPin`, `QuickStartPinTag`), the GraphQL `Time` scalar, `Version`, device expiry helpers, and the `All()` AutoMigrate list. Leaf package. | stdlib only |
| `database` | Opens the GORM connection, blank-imports sqlite3/mysql/postgres dialects, sets connection limits and SQLite pragma, creates the SQLite directory, runs `AutoMigrate(model.All()...)` (returning errors), invalidates legacy plaintext device tokens (`migrateDeviceTokens`), backfills profiles in one transactional startup step (`migrateProfiles`) and exposes `EnsureDefaultProfile`, ensures the default admin user, and provides dialect-aware identifier quoting (`QuoteIdent`). | `logger`, `model`, `user/password` |
| `auth`, `auth/rand`, `auth/token` | HTTP middleware that hashes tokens for lookup, rejects and deletes expired devices at auth time, sets user/device/profile-header context values and session callbacks, implements the `@hasRole` directive, runs the expired-device cleanup goroutine, generates crypto-random tokens, and hashes device tokens with SHA-256. | `model`, `generated/gqlmodel` |
| `profile` | Resolves `X-Traggo-Profile` into a single owned profile or all profiles (`Scope`/`Resolve`/`RequireSingle`), profile CRUD, delete/move-entry rules and `setLastProfile`; validates profile names. | `auth`, `database`, `model`, `generated/gqlmodel` |
| `merge` | Account merge runner and admin-only mutation (`mergeUsers`). `Accounts` moves profile-scoped rows in place inside the caller's transaction, applies tag-conflict and name-suffix rules, rolls back on dry run, and deletes the source account's devices, settings, profiles and user. | `auth`, `database`, `model`, `generated/gqlmodel` |
| `oidc` | Optional OpenID Connect login: authorization-code flow with PKCE, HMAC-signed flow cookie, lazy provider discovery, ID-token verification, claim-based user mapping with optional auto-register and admin-claim sync, and `GET /auth/oidc/info`, `/auth/oidc/login` plus the callback route. | `auth`, `config`, `device`, `model`, `user/password` |
| `graphql` | Builds the gqlgen handler and Playground handler, embeds all per-domain resolver structs into one resolver root plus `version`, registers the `hasRole` directive, enforces body-size and complexity limits. | all domain packages, `auth`, `logger`, `generated/*` |
| `user`, `user/password` | Admin user CRUD, `currentUser`, bcrypt password hashing/comparison. | `auth`, `database`, `model`, `generated/gqlmodel` |
| `device` | Login (with per-username failed-login throttling), `logout`, device CRUD, `currentDevice`, session cookie creation callback, token generation/hashing. | `auth`, `auth/rand`, `auth/token`, `model`, `user/password`, `generated/gqlmodel` |
| `tag` | Profile-scoped tag definitions CRUD and suggestions; copies selected tags between profiles; rename/remove cascades through that profile's time spans, quick-add items and dashboard entry keys in transactions; profile-scoped dashboard-reference checks. | `auth`, `database`, `model`, `profile`, `generated/gqlmodel` |
| `timespan` | Profile-scoped time span CRUD, running timers (returned across profiles), stop/copy in the span's profile, tag replacement, tag suggestions, UTC/user-wall-time conversion, profile-scoped tag existence checks. | `auth`, `database`, `model`, `profile`, `generated/gqlmodel` |
| `statistics` | `stats` / `stats2` aggregation scoped to the active profile(s); SQL group-by tag over ranges (SQLite-specific SQL). | `auth`, `model`, `profile`, `setting`, `time`, `generated/gqlmodel` |
| `setting` | Per-user UI settings with defaults. | `auth`, `model`, `generated/gqlmodel` |
| `quickadd` | Profile-scoped custom quick-add items (friendly name + ordered tags) CRUD and pinned quick starts (profile or global); validates per-profile names and tag values, reuses `timespan.TagsExist` for tag-key checks. | `auth`, `model`, `profile`, `timespan`, `generated/gqlmodel` |
| `dashboard`, `dashboard/convert`, `dashboard/dbrange`, `dashboard/entry`, `dashboard/util` | Profile-scoped dashboard, entry and named-range CRUD; model <-> GraphQL conversion (enums, intervals, tag filters, positions). | `auth`, `model`, `profile`, `time`, `generated/gqlmodel`, internal subpackages |
| `export` | Authenticated REST export (`GET /export/timespans?format=csv\|json&from=…&to=…`): user- and profile-scoped overlap query, chunked tag loading, CSV (RFC 4180, `;`-joined `key:value` tags) and JSON array writers. | `auth`, `profile`, `model` |
| `time` | Parses relative/static date ranges via `go-timemath` and buckets ranges by interval. | `model`, `generated/gqlmodel` |
| `logger` | Zerolog setup, GORM SQL logger (redacts binary values), GraphQL query logger (redacts passwords, truncates long queries). | `gqlgen`, `zerolog` |
| `health` | Unauthenticated `/healthz` handler (`GET`/`HEAD` -> `200 ok\n`), `Wrap` to serve it in front of the auth router, and `Check` used by the `traggo healthcheck` CLI check. Leaf package (stdlib only). | stdlib only |
| `server` | Starts the HTTP server with configured read/write/idle/header timeouts and performs a graceful, bounded-timeout shutdown on SIGINT and SIGTERM (waits for requests to drain, force-closes on timeout). | `zerolog` |
| `ui` | `ui/embed_ui.go` (`//go:build ui`) embeds `ui/build`; `ui/embed_placeholder.go` (default) embeds `ui/placeholder`. `ui.Register` serves a fixed route list; missing fixed assets panic when the real UI is embedded and return 404 with the placeholder. | `gorilla/mux`, `zerolog` |
| `test`, `test/fake` | Test-only helpers: in-memory SQLite via `test.InMemoryDB`, DB builders/assertions, captured logger, time helpers, fake auth contexts. | `database`, `model`, `auth`, `logger` |
| `test/integration` | Env-gated Postgres/MySQL smoke test (skipped when `TRAGGO_TEST_POSTGRES_DSN` / `TRAGGO_TEST_MYSQL_DSN` are unset): empty-DB migration, default admin login, tag/timespan CRUD with tags, dashboard tag references. | `database`, `device`, `tag`, `timespan`, `model`, `generated/gqlmodel`, `test/fake` |
| `hack/datagen` | Standalone SQLite sample-data seeder (writes `data.db` in the current directory). | `database`, `logger`, `model`, `time`, `user/password` |
| `generated/gqlschema`, `generated/gqlmodel` | Generated by gqlgen from `schema.graphql` and committed to the repository (`.gitattributes` marks `generated/**` as generated). Regenerate with `make generate-go`; `make verify-generated` fails if regenerating changes them. | — |

Dependency direction is layered and acyclic: `main` -> `graphql`, `auth`, `database`, `server`, `ui`, `logger`, `config`, `oidc` -> domain packages -> `model` (leaf). `generated/gqlmodel` and `generated/gqlschema` are committed and imported almost everywhere. There is no service layer between resolvers and GORM: domain packages own their database access directly.

### HTTP routes

Auth middleware (`auth.Middleware(db, auth.Options{ForceSecureCookie: ...})`) runs on every router path inside the authenticated router (`main.go`, `initRouter`). `health.Wrap` handles `/healthz` in front of that router, so `/healthz` never reaches auth and does not touch the session/user layer.

| Route | Handler | Notes |
| --- | --- | --- |
| `/healthz` | `health.Handler` (via `health.Wrap`) | Unauthenticated liveness check; `GET`/`HEAD` return `200` with `text/plain` body `ok\n` (`HEAD` has no body), other methods `405` with `Allow: GET, HEAD`. No DB check. |
| `/graphql` | `graphql.Handler` | GET/POST GraphQL (plus OPTIONS transport). An `Accept` header containing `text/html` without `application/json` serves the gqlgen Playground (`graphql/handler.go`). |
| `/export/timespans` | `export.Handler` | `GET` only. Authenticated CSV/JSON download for the user's spans in a date range (see [api.md](./api.md#export-time-spans)); `401`/`400`/`404`/`500` plain-text errors, `Content-Disposition: attachment`, `Cache-Control: no-store`. |
| `/auth/oidc/info` | `oidc.Handler.Info` (`oidc.Register`) | `GET` only; always registered (also when OIDC is unset). Returns `{"enabled":...,"passwordLogin":...,"loginUrl":...}` with `Cache-Control: no-store`; the login page uses it to decide whether to show the SSO button and/or the password form. |
| `/auth/oidc/login` | `oidc.Handler.Login` (`oidc.Register`) | `GET` only; registered only when `TRAGGO_OIDC_ISSUER` is set. Redirects (302) to the provider authorization endpoint and sets the short-lived HMAC-signed `traggo_oidc` flow cookie; returns 502 when provider discovery fails. |
| `/auth/oidc/callback` (path of `TRAGGO_OIDC_REDIRECT_URL`) | `oidc.Handler.Callback` (`oidc.Register`) | `GET` only; registered only when OIDC is enabled. Checks state, exchanges the code with PKCE, verifies the ID token and nonce, maps/creates the user, creates an `OIDC login` `LongExpiry` device, sets the session cookie, and redirects to `/`. |
| `/`, `/index.html` | `ui.Register` | Serves `index.html` (the Vite entry at `ui/index.html`). |
| `/manifest.json` | `ui.Register` | Fixed embedded file from `ui/public/` (or `ui/build` after the Vite build), read at startup. |
| `/assets/{resource}` | `ui.Register` | Serves embedded `ui/build/assets/{resource}` with a one-year immutable `Cache-Control` header. |
| `/favicon.ico`, `/favicon-16x16.png`, `/favicon-32x32.png`, `/favicon-192x192.png`, `/favicon-256x256.png`, `/favicon-512x512.png`, `/maskable-icon-512x512.png`, `/apple-touch-icon.png` | `ui.Register` | Fixed embedded files from `ui/public/`, registered from the `staticFiles` slice in `ui/serve.go`. |

There is no `/service-worker.js`, `/asset-manifest.json`, `/static/...` route, catch-all or SPA history fallback. With the placeholder build only `/` and `/index.html` exist; the other registered files return 404. There are no other REST, metrics or gRPC endpoints beyond `/export/timespans` and the health endpoint.

## Data Flow

### Startup

1. `main` sets `mode.Set(BuildMode)`. If the first argument is `healthcheck`, it runs `runHealthcheck` instead of starting the server: it loads `config.Get()` and calls `health.Check` against `http://127.0.0.1:<port>/healthz` with a 3-second timeout, exiting 0 on `200` and 1 with a stderr message otherwise. Normal startup continues with `config.Get()`. Config errors are collected as `FutureLog` entries (`config/error.go`), logged after `logger.Init`, and fatal/panic-level errors exit with code 1.
2. `initDatabase` calls `database.New(conf.DatabaseDialect, conf.DatabaseConnection)`. A missing SQLite directory is created; `AutoMigrate` runs on every startup and a migration error stops startup. `migrateDeviceTokens` deletes any `devices` row whose token length is not 64 and logs a warning (legacy plaintext tokens). `migrateProfiles` runs in one transaction, creates a `Default` profile for every user without one and assigns NULL/0 `profile_id` rows to that user's oldest profile; its error stops startup. `database.EnsureDefaultUser` creates a default admin from `TRAGGO_DEFAULT_USER_NAME` / `TRAGGO_DEFAULT_USER_PASS` with bcrypt cost `TRAGGO_PASS_STRENGTH` when the users table is empty; an error stops startup.
3. `initCleanUp` starts `auth.CleanUp` in a goroutine; every 10 minutes it deletes expired `ShortExpiry` and `LongExpiry` devices.
4. `initRouter` builds the `/graphql` handler (including `device.NewLoginLimiter(conf.LoginMaxAttempts, conf.LoginAttemptWindow)` and `WithPasswordLoginDisabled()` when `conf.OIDC.DisablePasswordLogin` is set), registers `GET /export/timespans` (`export.Handler`), calls `oidc.Register(router, db, conf.OIDC, conf.PassStrength)` (always serves `/auth/oidc/info`; adds login/callback when OIDC is enabled; its error stops startup), registers UI routes, applies `auth.Middleware(db, auth.Options{ForceSecureCookie: conf.CookieForceSecure})` to those routes, and wraps the router with `health.Wrap` so `/healthz` is served unauthenticated before auth middleware.
5. `server.Start` listens on `:TRAGGO_PORT` with the configured `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout` and `IdleTimeout` values. SIGINT and SIGTERM both trigger a graceful shutdown with a bounded `TRAGGO_SHUTDOWN_TIMEOUT` (5s default): in-flight requests drain, remaining connections are force-closed on timeout, and the process exits 0.

### GraphQL request

1. **Auth middleware** (`auth/middleware.go`, `Middleware` + `reqisterUser`) runs for every request:
   - Token sources, in order: `Authorization: Bearer <token>` or legacy `Authorization: traggo <token>` header (scheme case-insensitive), `traggo` cookie, `token` query/form value (`getToken`).
   - Looks up a `model.Device` by `token.Hash(rawToken)` (SHA-256 hex), then its `model.User`. It panics if the device references a missing user.
   - If the device has expired (`Device.Expired`), it deletes the device, clears the `traggo` cookie when it matches the raw token, and leaves the request anonymous. `NoExpiry` devices never expire by inactivity, but any device also expires once its optional absolute `ExpiresAt` has passed.
   - For admin devices, `X-Traggo-Impersonate: <userID>` replaces the context user with that user while keeping the admin device.
   - If `device.ActiveAt` is older than 5 minutes it refreshes `ActiveAt` and re-sets the session cookie for cookie-based requests.
   - Stores user, device, and create/destroy session callbacks in the request context.
2. **Handler** (`graphql/handler.go`, `Handler`):
   - `Accept: text/html` without `application/json` serves the Playground.
   - Requests whose `Content-Length` exceeds `TRAGGO_GRAPHQL_MAX_BODY_BYTES` get HTTP 413 with `{"errors":[{"message":"request body too large","extensions":{"code":"REQUEST_BODY_TOO_LARGE"}}]}`; the body is also wrapped in `http.MaxBytesReader`.
   - gqlgen is configured with `Options`, `GET`, and `POST` transports, an LRU query cache of 1000 entries, a parser token limit of 10000, introspection, and a fixed complexity limit when `TRAGGO_GRAPHQL_COMPLEXITY_LIMIT` > 0. `logger.GQLLog()` wraps responses.
3. **Authorization**: the `@hasRole(role: Role!)` directive calls `auth.HasRole()` (`auth/hasrole.go`). `USER` requires any logged-in user; `ADMIN` also requires `user.Admin`. Fields without the directive (`login`, `logout`, `currentUser`, `currentDevice`, `version`, `userSettings`) accept anonymous requests.
4. **Resolvers**: the root resolver (`graphql/resolver.go`, `NewResolver`) embeds one resolver struct per domain package plus `version`; `RootQuery()` and `RootMutation()` return that root. Each resolver method performs validation, user-scoped GORM queries (`auth.GetUser(ctx).ID`), explicit transactions for multi-step writes, and `model` <-> `gqlmodel` conversion (`jinzhu/copier.Copy` or explicit converters such as `timespan/convert.go` and `dashboard/convert/`). `device.Login` additionally reserves/resets failed-login attempts in the limiter.
5. **Response logging**: `logger.GQLLog()` logs the query on one line at debug level (or errors at error level), redacts `pass` values, and truncates queries at 2048 bytes.

### UI request

The browser loads static assets from `ui.Register`. Routing is client-side through `HashRouter`, so routes live in the URL fragment and only `/` and asset files are requested from Go. The SPA calls `./graphql`, which resolves to `/graphql` on the same origin (`ui/src/provider/ApolloProvider.tsx`). In development, the Vite dev server serves the UI on port 5173 and proxies `/graphql`, `/auth` and `/export` to `http://localhost:3030` (`ui/vite.config.ts`); its entry HTML is `ui/index.html`.

## GraphQL API and codegen

- **Schema**: `schema.graphql` at the repository root defines `RootQuery`, `RootMutation`, a custom `Time` scalar, `Role` enum, `@hasRole(role: Role!)` directive, and all input/output types. `login`, `logout`, `currentUser`, `currentDevice`, `version`, and `userSettings` have no role directive; all other fields carry `@hasRole`.
- **gqlgen config (`gqlgen.yml`)**: input `schema.graphql`; executable schema to `generated/gqlschema/generated.go` (package `gqlschema`); models to `generated/gqlmodel/generated.go` (package `gqlmodel`); `Time` mapped to `github.com/philosowaffle/traggo/model.Time`; JSON struct tags. Both generated Go files are committed. `ui/src/gql/__generated__/` is gitignored (`__generated__` in `.gitignore`).
- **Resolver layout**:
  - `graphql/resolver.go` (`NewResolver`) embeds `user.ResolverForUser`, `profile.ResolverForProfile`, `tag.ResolverForTag`, `device.ResolverForDevice`, `timespan.ResolverForTimeSpan`, `statistics.ResolverForStatistics`, `setting.ResolverForSettings`, `dashboard.ResolverForDashboard`, `quickadd.ResolverForQuickAdd`, `merge.ResolverForMerge`, and `version`.
  - Resolver structs live beside their domain package (for example `device/deviceresolver.go`, `tag/tagresolver.go`, `timespan/timespanresolver.go`, `setting/settingresolver.go`). Methods are named after schema fields; method arguments follow schema arguments (GraphQL scalar/enum inputs arrive as `model.Time`, `gqlmodel.DeviceType`, and similar generated types).
  - `graphql/directive.go` (`NewDirective`) wires `HasRole: auth.HasRole()`. `graphql/handler.go` builds the HTTP handler and Playground.
- **Codegen commands**:
  - `make download-tools` runs `go mod download`. gqlgen v0.17.98 and `goimports` are pinned as Go tools in the `tool` block of `go.mod` and invoked with `go tool gqlgen` / `go tool goimports`; nothing is installed globally.
  - `make generate-go` runs `go tool gqlgen --verbose` to regenerate the committed `generated/gqlschema/generated.go` and `generated/gqlmodel/generated.go`. After changing `schema.graphql`, commit the regenerated files. `make verify-generated` reruns gqlgen and fails if `generated/` is dirty.
  - `make generate-js` runs `(cd ui && yarn generate)`, which invokes Apollo CLI (`apollo client:codegen --target typescript --localSchemaFile ../schema.graphql --excludes **/*local.ts --globalTypesFile src/gql/__generated__/globalTypes.ts`) and writes 42 files total (per-operation types plus `ui/src/gql/__generated__/globalTypes.ts`) into the gitignored `ui/src/gql/__generated__/`. Requires `make install` first for `ui/node_modules`.
  - `make generate` runs both `generate-go` and `generate-js`. Neither generated output should be hand-edited. `make setup` runs `download-tools`, `install` and `generate-js`; `make ci` runs `setup`, `verify-generated`, `lint`, `test` and `build`.

### Adding a field end to end

The example below adds a `note: String` field to `Device` (schema -> model -> resolver -> UI). The same steps apply to new root queries and mutations.

1. **Schema** — edit `schema.graphql`:
   - Add the field to the type, e.g. `note: String` inside `type Device { ... }`. For a new operation add it under `RootQuery` or `RootMutation` with `@hasRole(role: USER)` (or `ADMIN`) unless it must be anonymous. New arguments or inputs follow the existing `Input*` naming (for example `InputDashboardEntryPos`).
2. **Model** — if the field is stored in the database, add it to the matching struct in `model/` (here `Device.Note string` in `model/device.go`). All persisted models are listed in `model.All()` (`model/all.go`), and startup `AutoMigrate` adds missing columns to existing databases. Keep gorm tags consistent with the other models.
3. **Generate Go** — run `make generate-go`. It regenerates `generated/gqlmodel` and `generated/gqlschema` from the schema, and the generated `gqlmodel.Device` struct now has a `Note` field. Do not edit `generated/` by hand; rerun this after every `schema.graphql` change and commit the updated generated files (`make verify-generated` checks they are current).
4. **Resolver** — for an existing object type, resolvers build `gqlmodel` values from `model` values:
   - Same-named fields are filled by `copier.Copy` (for example `device/get.go` `Devices`, `device/current.go` `CurrentDevice`, `device/create.go`, `device/update.go`). If a type uses an explicit converter (for example `dashboard/convert/*.go`, `timespan/convert.go`, `setting/usersettings.go`), add the mapping there.
   - For computed fields or a new root query/mutation, implement a method on the owning resolver struct in its domain package. The method name is the schema field name (camel-cased on the Go side); arguments match the schema fields; return `(*gqlmodel.Result, error)`. For example, for a new `RootQuery` field `deviceNotes: [String!]` you add:
     ```go
     func (r *ResolverForDevice) DeviceNotes(ctx context.Context) ([]string, error) { ... }
     ```
     Scope every query by `auth.GetUser(ctx).ID`, check every DB error, and wrap multi-step writes in `Begin` / `Commit` / `Rollback`. If you add a new domain package or resolver struct, embed it in `graphql/resolver.go` (`NewResolver` and `resolver`).
5. **Generate UI types** — add the field to the operation selection set in the matching `ui/src/gql/*.ts` file (for devices, `ui/src/gql/device.ts`, e.g. the `Devices` query), then run `make generate-js` (or `cd ui && yarn generate`). This writes `ui/src/gql/__generated__/Devices.ts` from `../schema.graphql`. Never edit `ui/src/gql/__generated__/` by hand.
6. **UI** — use the generated type in the component. For example `ui/src/devices/DevicesPage.tsx` imports `Devices` from `../gql/__generated__/Devices`; the new field is available on `data.devices`. Add calls through `useQuery` / `useMutation` from `@apollo/react-hooks`, and update manual Apollo cache handling in `ui/src/gql/utils.ts` (and components that use `readQuery` / `writeQuery`) if the query's shape changes.
7. **Tests** — add or extend `*_test.go` beside the Go package using `test.InMemoryDB` and `test/fake` contexts; UI changes can add Vitest tests run by `make test-js`. See [Testing](#testing).

## Domain model

```mermaid
erDiagram
    USER ||--o{ DEVICE : owns
    USER ||--o{ PROFILE : has
    PROFILE ||--o{ TAG_DEFINITION : defines
    PROFILE ||--o{ TIME_SPAN : tracks
    PROFILE ||--o{ DASHBOARD : owns
    PROFILE ||--o{ QUICK_ADD_TAG_SET : owns
    USER ||--o{ QUICK_START_PIN : pins
    PROFILE ||--o{ QUICK_START_PIN : owns
    QUICK_START_PIN ||--o{ QUICK_START_PIN_TAG : has
    USER ||--o| USER_SETTING : configures
    QUICK_ADD_TAG_SET ||--o{ QUICK_ADD_TAG_SET_TAG : has
    TIME_SPAN ||--o{ TIME_SPAN_TAG : has
    TAG_DEFINITION ||--o{ TIME_SPAN_TAG : "matched by key (app-enforced)"
    DASHBOARD ||--o{ DASHBOARD_ENTRY : contains
    DASHBOARD ||--o{ DASHBOARD_RANGE : defines
    DASHBOARD_ENTRY ||--o{ DASHBOARD_TAG_FILTER : filters
    DASHBOARD_RANGE ||--o{ DASHBOARD_ENTRY : "referenced by range_id"

    USER {
        int ID PK
        string Name UK
        bytes Pass
        bool Admin
        int LastProfileID
    }
    PROFILE {
        int ID PK
        int UserID FK
        string Name
    }
    DEVICE {
        int ID PK
        string Token UK "SHA-256 hex hash"
        int UserID FK
        string Name
        string Type
        time CreatedAt
        time ActiveAt
    }
    TAG_DEFINITION {
        string Key
        int UserID FK
        int ProfileID FK
        string Color
    }
    TIME_SPAN {
        int ID PK
        time StartUTC
        time EndUTC
        time StartUserTime
        time EndUserTime
        int OffsetUTC
        int UserID FK
        int ProfileID FK
        string Note
    }
    TIME_SPAN_TAG {
        int TimeSpanID FK
        string Key
        string StringValue
    }
    USER_SETTING {
        int UserID PK
        string Theme
        string DateLocale
        string FirstDayOfTheWeek
        string DateTimeInputStyle
    }
    DASHBOARD {
        int ID PK
        int UserID FK
        int ProfileID FK
        string Name
    }
    DASHBOARD_RANGE {
        int ID PK
        int DashboardID FK
        string Name
        bool Editable
        string From
        string To
    }
    DASHBOARD_ENTRY {
        int ID PK
        int DashboardID FK
        string Title
        bool Total
        string Type
        string Keys
        string Interval
        int RangeID
        string RangeFrom
        string RangeTo
        string MobilePosition
        string DesktopPosition
    }
    DASHBOARD_TAG_FILTER {
        int DashboardEntryID FK
        string Key
        string StringValue
        bool Include
    }
    QUICK_ADD_TAG_SET {
        int ID PK
        int UserID FK
        int ProfileID FK
        string Name
    }
    QUICK_ADD_TAG_SET_TAG {
        int ID PK
        int QuickAddTagSetID FK
        string Key
        string StringValue
    }
    QUICK_START_PIN {
        int ID PK
        int UserID FK
        int ProfileID FK "NULL means global"
    }
    QUICK_START_PIN_TAG {
        int ID PK
        int QuickStartPinID FK
        string Key
        string StringValue
    }
```

- Entities are defined in `model/profile.go`, `model/user.go`, `model/device.go`, `model/tagdefinition.go`, `model/timespan.go`, `model/setting.go`, `model/dashboard.go`, `model/quickadd.go`, and `model/quickstartpin.go`; `model.All()` is the AutoMigrate list.
- Quick-start pins: `QuickStartPin` belongs to one user and optionally one profile (`profile_id IS NULL` means global, protected by `CreateGlobal`); `QuickStartPinTag` cascades from it and stores `key`/`value` with no FK on `Key`. `pinQuickStart`, `unpinQuickStart` and `quickStartPins` manage them; `copyTagsToProfile` copies selected profile tag definitions to another profile.
- User-owned rows carry `UserID` with `REFERENCES users(id) ON DELETE CASCADE`; profile-owned rows additionally carry `ProfileID` (`REFERENCES profiles(id) ON DELETE CASCADE`). Resolvers resolve a profile scope (`profile.Resolve` from `X-Traggo-Profile`, defaulting to the oldest profile) and filter with explicit `profile_id IN (?)` conditions; writes that need one profile use `RequireSingle()`. SQLite also enforces foreign keys via `PRAGMA foreign_keys = ON` (`database/database.go`).
- `TimeSpanTag` has no primary key and no foreign key to `TagDefinition`; tags are key/value strings bound by `Key`. `TagsExist` (`timespan/tagcheck.go`) rejects unknown tag keys and duplicate `key:value` pairs in application code. `TagDefinition.Usages` is computed (`gorm:"-"`), not a database column.
- Time spans store both UTC instants and user wall-clock values plus `OffsetUTC` so local-day boundaries and the original zone can be reconstructed (`timespan/convert.go`). Both user-time columns are wall-clock values in the span's single start-derived `OffsetUTC` (`model.TimeSpan.SetEnd` / `model.UserWallClock`); the user-time columns are not instants (ADR 005). Running timers are rows with `EndUTC` / `EndUserTime` NULL. `oldStart` on the GraphQL type is computed for updates, not stored.
- Custom quick-add items: `QuickAddTagSet` belongs to one user and one profile (`QuickAddTagSetTag` cascades from it) and stores ordered `key`/`value` rows in `QuickAddTagSetTag` with no FK on `Key`. A renamed tag updates the stored key in `tag/update.go`; deleting a tag leaves the rows in place so the item becomes stale and is hidden on the Daily page and flagged on `/user/quick-add`.
- Dashboards denormalize entry configuration: `Keys` is a comma-separated tag-key list, `RangeID` references `DashboardRange` or is `-1` (`model.NoRangeIDDefined`) with `RangeFrom` / `RangeTo` strings, positions are JSON strings (`dashboard/convert/position.go`), and tag filters are include/exclude rows (`DashboardTagFilter.Include`). Tag rename cascades through `tag/update.go`; tag and range removal are blocked when referenced by dashboard entries (`tag/remove.go`, `dashboard/dbrange/remove.go`).
- User setting defaults when no row exists (`setting/get.go`): theme `GruvboxDark`, locale `American`, first day `Monday`, datetime input `Fancy`. Allowed values are schema enums in `schema.graphql` and constants in `model/setting.go`.
- `Device.Token` stores the 64-character lowercase hex SHA-256 hash of the raw token (`auth/token`); the raw token is only returned at login or device creation. Devices have `Type` `ShortExpiry` (1 hour of inactivity), `LongExpiry` (30 days of inactivity), or `NoExpiry` (never expires; its browser cookie lasts one year).

## Persistence

- **ORM**: `github.com/jinzhu/gorm v1.9.2` (`go.mod`), the legacy GORM v1 line. Active development moved to `gorm.io/gorm` v2; see [Known gaps](#known-gaps).
- **Supported database**: SQLite 3 is the supported default (`TRAGGO_DATABASE_DIALECT=sqlite3`, default connection `data/traggo.db`). `database.New` blank-imports the sqlite3, mysql, and postgres dialects. Fresh-database startup, admin login, and tag/timespan CRUD for Postgres and MySQL/MariaDB are smoke-tested in CI (`db-smoke` job, `test/integration/smoke_test.go`, Postgres 16 and MariaDB 11.4), but:
  - `statistics/summary.go` uses SQLite-specific SQL: `julianday(...)`, a `WITH dates(query_start, query_end) AS (VALUES ...)` CTE, and `round(..., 0)`. Statistics are therefore still SQLite-only.
  - SQLite-only pragma/connection settings (`PRAGMA foreign_keys = ON`, `SetMaxOpenConns(1)`) live in `database/database.go`.
  - Unit tests run on SQLite via `test.InMemoryDB`; only the env-gated smoke test runs against Postgres/MySQL. `.env.sample` documents all three dialect values with DSN examples.
  - If MySQL is used, the driver (`go-sql-driver/mysql v1.11+`) requires MySQL ≥ 8.0 or MariaDB ≥ 10.11. Oracle MySQL 8 may still hit error 1093 in `replaceTimeSpanTags`; CI targets MariaDB 11.4.
  - `database.QuoteIdent` quotes reserved `key`/`keys` identifiers in raw SQL for the active dialect (`database/quote.go`).
- **Connection handling**: max 10 open connections globally; SQLite is forced to 1 to avoid concurrent-write errors. Missing SQLite data directories are created with mode `0777`.
- **Migrations**: there are no versioned migration files. `database.New` calls `db.AutoMigrate(model.All()...)` on every startup and returns the error; `model.All()` is dependency-ordered so referenced tables exist first (for example `User` before `TagDefinition`). GORM v1 AutoMigrate adds missing tables/columns/indexes; it does not provide rollback or version tracking, so back up the SQLite file before upgrading. `migrateDeviceTokens` also runs at startup and deletes any device row whose token is not 64 characters (legacy plaintext tokens), logging a warning; affected users must log in again. `migrateProfiles` runs in one startup transaction: it creates a `Default` profile for each user without one and assigns NULL/0 `profile_id` rows to that user's oldest profile; a failure stops startup (ADR 010). `migrateTimeSpanUserTimes` runs once per database in one startup transaction (schema marker `timespan-user-time-v1`) to repair legacy or cross-offset `end_user_time` / `offset_utc` values to the ADR 005 invariant; a failure stops startup.
- **Seeding and sample data**: `database.EnsureDefaultUser` (called from `main.go`) creates the configured admin user only when the users table is empty. `go run ./hack/datagen` writes a standalone SQLite `data.db` in the current directory with an admin user, tag definitions, and random time spans (`-from`, `-to` flags default to `now/y`, `now`); `*.db` is gitignored.
- **Logging**: `db.LogMode(true)` is always set. Queries go to `logger.DatabaseLogger` at debug level; database errors are logged at error level; `[]byte` values are redacted as `<binary>` (`logger/database.go`).

## Auth and sessions

- **Login and devices**: the public `login(username, pass, deviceName, type, cookie)` mutation first reserves a failed-login attempt for the username in an in-memory fixed-window limiter (`TRAGGO_LOGIN_MAX_ATTEMPTS` default 10 per `TRAGGO_LOGIN_ATTEMPT_WINDOW` default 15m; `0` disables throttling; a successful login resets the username's counter; over-limit requests get `too many failed login attempts, try again later`). It looks up the user by name, verifies the bcrypt hash (`user/password/password.go`), validates the device type, and creates a `model.Device` with a unique 20-character token from `crypto/rand` (`auth/rand/random.go`, `device/create.go`). The stored `devices.token` is the SHA-256 hex hash (`auth/token`); the raw token is only returned in `{token, user, device}`. Device types (`model/device.go`): `ShortExpiry` (1 hour of inactivity), `LongExpiry` (30 days of inactivity), `NoExpiry` (never expires by inactivity; cookie `MaxAge` 1 year); `DeviceType.Seconds()` drives cookie `MaxAge`. A device may also carry a nullable absolute `ExpiresAt` (`createDevice(..., expiresInDays)`); it expires when either that time passes or its inactivity expiry elapses. With `cookie: true` the login sets the `traggo` session cookie through a context callback.
- **Tokens accepted** (`auth/middleware.go`, `getToken`), in order: `Authorization: Bearer <token>` or legacy `Authorization: traggo <token>` header (scheme case-insensitive), `traggo` cookie, then `token` query/form value. The middleware runs on every request (`router.Use(auth.Middleware(...))`), except `/healthz` which is wrapped in front of the router. Tokens are looked up by `token.Hash(rawToken)`; expired devices are deleted and their matching cookie cleared during authentication. The `createDevice(name, type, expiresInDays)` mutation creates a device for the logged-in user (optionally with an absolute expiry) and returns its raw token without setting a cookie; `Device.expiresAt` is exposed in the API.
- **Session cookie** (`sessionCookie`): `Path=/`, `HttpOnly`, `SameSite=Lax`, and `Secure` when `TRAGGO_COOKIE_FORCE_SECURE=true`, the request is TLS, or it has `X-Forwarded-Proto: https`. The expiry callback calls `http.SetCookie` with `MaxAge` from the device type; the destroy callback sets the cookie with `MaxAge: -1`. `Middleware` refreshes `ActiveAt` and re-sets the cookie when a device has been inactive for 5 minutes.
- **Admin impersonation**: admin devices may send `X-Traggo-Impersonate: <userID>`; the middleware swaps the context user for that user while keeping the admin device.
- **Profiles**: `auth.Middleware` copies the raw `X-Traggo-Profile` header into the context; `profile.Resolve` maps it to a single owned profile id, `all`, or the user's oldest profile when the header is missing, and returns `profile not found` for ids not owned by the (impersonated) user. `setLastProfile` persists the UI's remembered concrete profile in `users.last_profile_id`; All profiles is not remembered.
- **Account merge** (ADR 011, amended by FOUND-208): `mergeUsers(sourceId, targetId, mappings, dryRun)` is admin-only (schema `@hasRole(role: ADMIN)` plus a resolver re-check), can merge into the signed-in admin's own account, and rejects the signed-in account as source. It runs `merge.Accounts` in one transaction; `dryRun` rolls back and returns the same summary as a real run, which deletes the source account's devices, settings, profiles and user after moving rows in place.
- **Authorization**: there is no roles table; `model.User.Admin` is the only role flag. `@hasRole(role: USER)` requires a logged-in user, and `@hasRole(role: ADMIN)` additionally requires `user.Admin` (`auth/hasrole.go`). `currentUser` / `currentDevice` return null anonymously; `version`, `userSettings`, `login`, and `logout` need no login. Admin user CRUD is admin-only.
- **Device expiry**: enforced per request by `Device.Expired` in the auth middleware (expired non-`NoExpiry` devices are deleted and the matching cookie cleared) and by the background `auth.CleanUp` goroutine (`auth/cleanup.go`), which runs every 10 minutes and deletes `ShortExpiry` / `LongExpiry` devices whose `active_at` is older than their expiry; `NoExpiry` devices are never deleted.
- **Logout**: the public `logout: Boolean!` mutation (`device/logout.go`) deletes the current device when authenticated and always calls the destroy-session callback to clear the cookie with `MaxAge: -1`. The UI's `Logout` operation calls it (`ui/src/gql/user.ts`, `ui/src/common/Page.tsx`). The `removeCurrentDevice` mutation still exists and deletes the current device row without clearing the cookie server-side.
- **Passwords**: bcrypt cost from `TRAGGO_PASS_STRENGTH` (default 10). Legacy plaintext device tokens (length != 64) are deleted at startup by `migrateDeviceTokens`, so users from those versions must log in again.

## Frontend

- **Stack** (resolved versions from `ui/yarn.lock`; declared ranges in `ui/package.json`; `ui/tsconfig.json`, `ui/vite.config.ts`): React 16.14.0 (declared `^16.12.0`), TypeScript 3.7.2 with strict settings and `allowJs: false`, Material-UI v4 (`@material-ui/core` 4.12.4, `@material-ui/icons` 4.11.3, `@material-ui/pickers` 3.3.11), Apollo Boost 0.4.9 with `react-apollo` / `@apollo/react-hooks` 3.1.5, `react-router-dom` 5.3.4 (`HashRouter`), `recharts` 1.8.6, `@fullcalendar/*` 4.4.2, `react-grid-layout` 0.16.6, `notistack` 0.6.1, `moment` 2.31.0 / `moment-timezone` 0.5.48. Build tooling is Vite 6.4.3 (`@vitejs/plugin-react` 4.7.0, classic JSX runtime for React 16, `base: './'`, output `ui/build`) and Vitest 3.2.7 (`jsdom`, globals, `src/**/*.test.{ts,tsx}`). Package manager is Yarn 1 (`ui/yarn.lock`, `ui/.yarnrc` ignores engines); CI uses Node 20. There is no `engines`, `.nvmrc` or `packageManager` pin. `NODE_OPTIONS=--openssl-legacy-provider` is no longer needed with Vite (`release.yml` still sets it harmlessly for `make build-js`).
- **Entry and routing**: `ui/index.html` is the Vite entry and loads `ui/src/index.tsx`; `ui/src/Root.tsx` nests `ApolloProvider` -> `BootUserSettings` -> `ThemeProvider` -> `MuiPickersUtilsProvider` -> `SnackbarProvider` -> `HashRouter` -> `Router`. `ui/src/Router.tsx` queries `CurrentUser`, redirects unauthenticated users to `/user/login`, and exposes `/admin/users` only when `user.admin` is true.

| Route | Main modules under `ui/src/` | GraphQL module | Backend features |
| --- | --- | --- | --- |
| `/user/login` | `login/LoginPage.tsx`, `login/LoginForm.tsx` | `gql/user.ts` (`Login`, `Logout`, `CurrentUser`) | Login, device type, session cookie (`cookie: true`, `deviceName: "web ui"`) |
| `/timesheet/list` | `timespan/DailyPage.tsx`, `timespan/Tracker.tsx`, `timespan/QuickAdd.tsx`, `timespan/ActiveTrackers.tsx`, `timespan/DoneTrackers.tsx`, `timespan/TimeSpan.tsx`, `timespan/RefreshTimespans.tsx` | `gql/timeSpan.ts`, `gql/tags.ts`, `gql/quickAdd.ts` | Active timers, paged time spans, create/stop/update/remove, quick-start pins and custom items |
| `/timesheet/calendar` | `timespan/calendar/CalendarPage.tsx`, `timespan/calendar/FullCalendarStyling.tsx` | `gql/timeSpan.ts`, `gql/tags.ts` | Range query `timeSpans(fromInclusive, toInclusive)` and create/edit/delete/start/stop; exposes `window.__TRAGGO_CALENDAR` debug handle |
| `/dashboards`, `/dashboard/:id` | `dashboard/DashboardsPage.tsx`, `dashboard/DashboardPage.tsx`, `dashboard/DateRanges.tsx`, `dashboard/AddDashboardDialog.tsx`, `dashboard/Entry/*` | `gql/dashboard.ts`, `gql/statistics.ts`, `gql/tags.ts` | Dashboards, named ranges, entries, `stats`/`stats2`, layout updates |
| `/user/profiles` | `profile/ProfilesPage.tsx` | `gql/profile.ts` | Profile list/counts, create, rename, delete (move or delete entries) |
| `/user/tags` | `tag/TagPage.tsx`, `tag/AddTagDialog.tsx`, `tag/CopyTagsDialog.tsx`, `tag/TagSelector.tsx`, `tag/FormTagSelector.tsx`, `tag/suggest.ts` | `gql/tags.ts`, `gql/dashboard.ts`, `gql/quickAdd.ts` | Tag CRUD, copy tags between profiles, tag suggestions; dashboard and pin refetch after tag changes |
| `/user/quick-add` | `quickadd/QuickAddSettingsPage.tsx`, `quickadd/QuickAddItemDialog.tsx`, `tag/FormTagSelector.tsx` | `gql/quickAdd.ts`, `gql/tags.ts` | Custom quick-add item CRUD, stale-tag flagging |
| `/user/devices` | `devices/DevicesPage.tsx`, `devices/AddDeviceDialog.tsx`, `devices/typeutils.ts` | `gql/device.ts`, `gql/user.ts` | Device list/current device, create (returns token), update, remove |
| `/user/settings` | `setting/SettingsPage.tsx`, `provider/ThemeProvider.tsx`, `provider/UserSettingsProvider.tsx` | `gql/settings.ts` | User settings: theme, date locale, first day of week, datetime input style |
| `/admin/users` (admin only) | `user/UsersPage.tsx`, `user/AddUserDialog.tsx`, `merge/MergeAccountDialog.tsx` | `gql/user.ts`, `gql/merge.ts` | Admin user CRUD; admin-only merge any two accounts, including into own account (source row action) |
| all pages | `common/Page.tsx`, `provider/profile.tsx`, `provider/profileHeader.ts` | `gql/user.ts`, `gql/dashboard.ts`, `gql/version.ts`, `gql/profile.ts` | App shell/nav, profile switcher (2+ profiles), dashboard list, logout, version display; `X-Traggo-Profile` link |

- **Shared code**: `common/` has the page shell and reusable MUI controls (`Page`, `DateTimeSelector`, `RelativeDateTimeSelector`, `TagChip`, `ConfirmDialog`, and others); `provider/` holds Apollo, MUI theme, notistack snackbar, and boot-time user settings; `utils/` holds time/range helpers and `utils/strip.ts` (removes Apollo `__typename` before mutation inputs). `gql/` contains all GraphQL operations as `gql` template literals; there are no `.graphql` operation files. The Apollo client uses `uri: './graphql'` (`provider/ApolloProvider.tsx`).
- **Apollo cache**: the client is default normalized cache with manual patching through `cache.readQuery` / `cache.writeQuery` (`ui/src/gql/utils.ts`, `ui/src/timespan/TimeSpan.tsx`, `ui/src/login/LoginForm.tsx`, `ui/src/provider/ApolloProvider.tsx`). `TimeSpans` uses `@connection(key: "AllTimeSpans")` (`ui/src/gql/timeSpan.ts`). Keep these patches in sync when query shapes change. The client is session-scoped: `Router` calls `useResetSession()` when the signed-in user changes, so code that ends a session should drive `CurrentUser` to `null` and must not clear the cache itself. An Apollo error link treats `UNAUTHENTICATED` GraphQL errors (or the legacy `you need to login` message) as session expiry: it writes `CurrentUser` to `null` (triggering the reset) and `LoginPage` shows a session-expired notice.
- **Build and embedding**: `make build-js` runs `(cd ui && yarn build)` (`vite build`) and produces `ui/build/` (`index.html`, `manifest.json`, favicons, hashed files under `ui/build/assets/`; `postbuild` removes source maps and Vite `sourcemap` is false). `ui/build` is gitignored (`build` in `.gitignore`). `ui/embed_ui.go` (`//go:build ui`) embeds `ui/build`; `ui/embed_placeholder.go` (default) embeds the single-page `ui/placeholder/index.html`. `ui/serve.go` serves the fixed routes listed above; `serveFile` opens and reads fixed files at startup, panics if a required file is missing when the real UI is embedded, and returns 404 for missing files in the placeholder build. `make build` runs `build-js` then `build-go`: `CGO_ENABLED=1 go build -a -ldflags '${LD_FLAGS}' -tags 'netgo osusergo sqlite_omit_load_extension ui' -o ./build/traggo-server`. `make build-bin-local` is an alias for `build`. `.goreleaser.yml` also builds with the `ui` tag.
- **Serving constraints**: `ui.Register` registers a fixed route list from the `staticFiles` slice in `ui/serve.go`; there is no catch-all / SPA history fallback; `HashRouter` keeps routes in the URL fragment. Moving to `BrowserRouter` would require adding a server fallback route. No service worker is registered and there is no `/service-worker.js` or `/asset-manifest.json` route.
- **Development**: run the Go server on port 3030 (`.env.development` sets debug logging and in-memory SQLite) and the Vite dev server separately with `cd ui && yarn start` (port 5173; proxies `/graphql`, `/auth` and `/export` to `http://localhost:3030`, `ui/vite.config.ts`). Generated GraphQL types must exist before `yarn start`, `yarn build`, or type-checking: run `make install` then `make generate-js`, or `make generate`. `go run .` in dev serves the placeholder UI unless built with `-tags ui`.
- **Lint, format and tests**: `make lint-js` runs `yarn format:check` then `yarn lint:check`; `make format-js` runs prettier (`cd ui && yarn format`); `make test-js` runs `cd ui && CI=true yarn test` (`vitest run`). TSLint 5.20.1 + `tslint-sonarts` 1.9.0 is the linter (deprecated, no `tslint.json` replacement yet) and Prettier 1.19.1 is the formatter (`ui/.prettierrc`: print width 130, 4 spaces, single quotes, no bracket spacing). UI tests live next to their sources (`src/**/*.test.{ts,tsx}`) and run under Vitest with jsdom (`vite.config.ts`).

## Configuration

User-facing configuration reference lives in [configuration.md](./configuration.md); operational notes live in [runbook.md](./runbook.md). The configuration surface is `config.Config` (`config/config.go`), loaded from `TRAGGO_*` environment variables and layered files:

| Variable | Default | Meaning |
| --- | --- | --- |
| `TRAGGO_PORT` | `3030` | HTTP listen port |
| `TRAGGO_LOG_LEVEL` | `info` | Zerolog level: `trace`, `debug`, `info`, `warn`, `error`, `fatal`, `panic`, `disabled`, or `nolevel` (numeric levels also accepted); invalid values fail startup. `.env.sample` documents the common `debug`–`panic` set |
| `TRAGGO_DEFAULT_USER_NAME` | `admin` | Admin username created on an empty database |
| `TRAGGO_DEFAULT_USER_PASS` | `admin` | Admin password (bcrypt-hashed) created on an empty database |
| `TRAGGO_PASS_STRENGTH` | `10` | bcrypt cost |
| `TRAGGO_DATABASE_DIALECT` | `sqlite3` | Database dialect: `sqlite3` (supported default), `postgres`, or `mysql` (startup/CRUD smoke-tested; statistics SQLite-only) |
| `TRAGGO_DATABASE_CONNECTION` | `data/traggo.db` | SQLite file path or Postgres/MySQL DSN; SQLite directory is created if missing |
| `TRAGGO_GRAPHQL_MAX_BODY_BYTES` | `262144` | Max GraphQL request body in bytes; larger requests get HTTP 413; must be > 0 |
| `TRAGGO_GRAPHQL_COMPLEXITY_LIMIT` | `500` | Fixed GraphQL query complexity limit; `0` disables it; must be >= 0 |
| `TRAGGO_COOKIE_FORCE_SECURE` | `false` | Force the `Secure` flag on the session cookie even when the request is not HTTPS |
| `TRAGGO_LOGIN_MAX_ATTEMPTS` | `10` | Max failed login attempts per username within `TRAGGO_LOGIN_ATTEMPT_WINDOW`; `0` disables throttling; must be >= 0 |
| `TRAGGO_LOGIN_ATTEMPT_WINDOW` | `15m` | Window for failed login throttling; must be > 0 |
| `TRAGGO_READ_HEADER_TIMEOUT` | `5s` | HTTP server header read timeout; must be > 0 |
| `TRAGGO_READ_TIMEOUT` | `30s` | HTTP server full-request read timeout; must be > 0 |
| `TRAGGO_WRITE_TIMEOUT` | `60s` | HTTP server response write timeout; must be > 0 |
| `TRAGGO_IDLE_TIMEOUT` | `120s` | HTTP keep-alive idle timeout; must be > 0 |
| `TRAGGO_SHUTDOWN_TIMEOUT` | `5s` | Graceful shutdown drain timeout on SIGINT/SIGTERM; must be > 0 and stay below the container stop grace period (10s default) |
| `TRAGGO_OIDC_ISSUER` | _(empty, disabled)_ | Optional OIDC issuer URL; enables OIDC when set; discovery is lazy so Traggo starts even if the provider is down (see [oidc.md](./oidc.md)) |
| `TRAGGO_OIDC_CLIENT_ID` | _(empty)_ | OIDC client id; required with issuer |
| `TRAGGO_OIDC_CLIENT_SECRET` | _(empty)_ | OIDC client secret; masked as `***` in debug config logs |
| `TRAGGO_OIDC_REDIRECT_URL` | _(empty)_ | Absolute http(s) callback URL; required with issuer; its path is registered as the callback route |
| `TRAGGO_OIDC_SCOPES` | `openid,profile,email` | Comma separated OIDC scopes |
| `TRAGGO_OIDC_USERNAME_CLAIM` | `preferred_username` | ID token claim matched against the Traggo user name |
| `TRAGGO_OIDC_ADMIN_CLAIM` | _(empty)_ | Admin claim; must be set together with `TRAGGO_OIDC_ADMIN_VALUE` |
| `TRAGGO_OIDC_ADMIN_VALUE` | _(empty)_ | Admin claim value |
| `TRAGGO_OIDC_AUTO_REGISTER` | `false` | Create missing users on OIDC login |
| `TRAGGO_OIDC_DISABLE_PASSWORD_LOGIN` | `false` | Reject password login and hide the form; requires issuer |

Loading order (`config/config.go`): `godotenv` loads, in order, `.env.development.local`, `.env.development`, `.env.local`, and `.env` from the working directory in dev mode (or the executable directory in prod mode), then `~/.config/traggo/server.ini` and `/etc/traggo/server.ini`. Existing process environment variables win over file values, and earlier files win over later ones. `.env.sample` documents all 27 variables; `.env.development` (tracked) enables debug logging and in-memory SQLite for development. `.env` and `.env.development.local` are gitignored; `.env.local` is not currently in `.gitignore`. `mode.Set(BuildMode)` defaults to `dev`; Makefile ldflags set `prod`. Validation rejects `TRAGGO_GRAPHQL_MAX_BODY_BYTES <= 0`, `TRAGGO_GRAPHQL_COMPLEXITY_LIMIT < 0`, `TRAGGO_LOGIN_MAX_ATTEMPTS < 0`, `TRAGGO_LOGIN_ATTEMPT_WINDOW <= 0`, any of the five server/shutdown timeouts `<= 0`, or an invalid OIDC configuration (`invalid oidc config: ...`) with fatal config errors (exit code 1).

## Cross-cutting patterns

- **Logging**: `logger.Init` configures a global zerolog `ConsoleWriter` to stdout with RFC3339 timestamps and the configured level. SQL logging is always enabled through `logger.DatabaseLogger` (debug queries, error rows, binary redaction). GraphQL requests go through `logger.GQLLog()` (debug for successful queries, error for errors, one line, `pass` redacted, 2048-byte truncation). Startup logs version, commit, build date, and mode.
- **Error handling**: resolvers return `(value, error)` with plain `errors.New` / `fmt.Errorf` messages; gqlgen maps them to GraphQL errors. The one error code is `extensions.code = "UNAUTHENTICATED"` on `auth.HasRole`'s `you need to login` error (`auth/hasrole.go`; message unchanged), and the UI matches that code with a fallback to the legacy `you need to login` message (`ui/src/provider/session.ts`). `permission denied` carries no code. Validation happens inside resolver functions (for example start-before-end checks in `timespan/convert.go`, tag key checks in `tag/create.go`). New code should check every returned `.Error`; some existing writes ignore errors (`timespan/create.go`, `timespan/update.go`, `timespan/stop.go`; see [Known gaps](#known-gaps)).
- **Multi-tenancy**: almost every query and mutation scopes records by `auth.GetUser(ctx).ID`; profile-scoped data also filters by `profile.Resolve(ctx, db)` and `profile_id IN (scope.IDs)`. Dashboard and tag operations also verify ownership. There is no central tenant-enforcement layer, so a new resolver must follow the same user + profile scoping pattern.
- **Transactions**: multi-step writes use explicit `Begin` / `Commit` / `Rollback` (for example `tag/update.go`, `tag/remove.go`, `timespan/replace_tags.go`, `dashboard/entry/update.go`).
- **Time handling**: time spans persist both UTC and user-local wall time plus offset (`model/timespan.go`, `timespan/convert.go`); the GraphQL `Time` scalar serializes RFC3339 and parses RFC3339 (`model/time.go`). Range bucketing and relative date parsing live in `time/parse.go` and `time/range.go`.
- **Build metadata**: `main.go` defines `BuildMode`, `BuildCommit`, `BuildVersion`, and `BuildDate`, populated by Makefile `LD_FLAGS`; they are exposed through the `version` query (`graphql/resolver.go`).
- **Testability seams**: package-level vars replace `time.Now`, token randomness, password comparison, executable path, signal notification, and server shutdown in tests (for example `device/create.go`, `device/limiter.go`, `auth/cleanup.go`, `config/config.go`, `server/server.go`).

## Testing

- **Layout**: standard Go `*_test.go` files beside each package; env-gated Postgres/MySQL smoke tests live in `test/integration/`. `ui/` tests run through Vitest (`vitest run` configured in `ui/vite.config.ts`).
- **Helpers** (`test/`):
  - `test.InMemoryDB(t)` opens SQLite at `file::memory:?mode=memory&cache=shared` and calls `database.New`, so `AutoMigrate` runs (`test/db.go`).
  - `test.Database` / `test.UserWithDatabase` provide builders and assertions for users, devices, tag definitions, time spans, dashboards, ranges, and entries (`test/db.go`).
  - `test/fake` builds contexts with fake `User` / `UserWithPerm` and `Device` values (`test/fake/user.go`, `test/fake/device.go`).
  - `test.NewLogger(t)` captures zerolog entries; `test.LogDebug()` enables debug logging; `test/init.go` sets the level to warn for tests; `test/time.go` parses RFC3339/model times and timezone helpers.
- **Commands**: `make test-go` runs `go test --race -coverprofile=coverage.txt -covermode=atomic ./...`; `make test-js` runs `cd ui && CI=true yarn test` (`vitest run`); `make test` runs both; `make ci` runs `setup` (`download-tools`, `install`, `generate-js`), `verify-generated`, `lint`, `test`, `build`. On a clean clone, plain `go test ./...` and `go build ./...` work because `generated/` is committed and the default build embeds the placeholder UI; `make test-js` needs `ui/node_modules` (`make install`) and the gitignored `ui/src/gql/__generated__/` (`make generate-js`). `make test-go` does not need `ui/build`; only a `-tags ui` build or the real UI embedding needs `make build-js`.
- **Coverage picture** (`go test -cover ./...` on `master` at `3af0046`, 2026-12-24): most packages are well covered — `auth` 98.9%, `auth/rand` 100%, `auth/token` 100%, `config` 98.0%, `config/mode` 100%, `dashboard` 85.4%, `dashboard/dbrange` 97.4%, `dashboard/entry` 78.2%, `database` 86.4%, `device` 95.7%, `graphql` 100%, `health` 95.8%, `logger` 94.5%, `model` 89.1%, `server` 95.8%, `setting` 93.0%, `statistics` 82.1%, `tag` 85.2%, `test` 98.9%, `time` 100%, `timespan` 94.3%, `user` 100%, `user/password` 100%. `dashboard/convert` and `dashboard/util` report 0% when measured on their own because they have no direct test files. Postgres/MariaDB fresh-DB startup and CRUD are smoke-tested in CI (`db-smoke` job), while migration-upgrade and embedded-UI-serving tests are still absent; one UI test file exists (`ui/src/utils/time.test.ts`, 23 tests).
- **Lint and format**: `make lint-go` runs `go vet ./...` and fails if `go tool goimports -l` over non-generated Go files prints any file (so `goimports` is gating, unlike the old global-binary check); `make lint-js` runs prettier check and tslint check; `make format-go` / `make format-js` write formatting changes.

## Key Dependencies

| Dependency (`go.mod` / `ui/package.json`) | Why |
| --- | --- |
| `github.com/99designs/gqlgen v0.17.98`, `github.com/vektah/gqlparser/v2 v2.5.67` | Schema-first GraphQL code generation and execution |
| `github.com/gorilla/mux v1.8.1` | HTTP router |
| `github.com/jinzhu/gorm v1.9.2` + `github.com/lib/pq v1.12.3`, `github.com/go-sql-driver/mysql v1.11.0`, `github.com/mattn/go-sqlite3 v1.14.55` | GORM v1 ORM and database drivers (gorm v1.9.2 held on purpose; see [Known gaps](#known-gaps)) |
| `github.com/jinzhu/copier v0.4.0` | Struct copying between GORM models and GraphQL models |
| `github.com/jmattheis/go-timemath v1.0.1` | Relative date parsing and range bucketing |
| `github.com/kelseyhightower/envconfig v1.4.0`, `github.com/joho/godotenv v1.5.1` | Environment and `.env` configuration loading |
| `github.com/rs/zerolog v1.35.1` | Structured logging |
| `github.com/stretchr/testify v1.12.1` | Test assertions |
| `golang.org/x/crypto v0.62.0` | bcrypt password hashing |
| `github.com/mattn/go-sqlite3 v1.14.55` (indirect) | CGO SQLite driver; bundles SQLite 3.55.0 |
| `github.com/magiconair/properties v1.19.0`, `github.com/phayes/freeport` | Test-only (properties assertions, free ports in server tests) |
| React 16.14, TypeScript 3.7.2, Vite 6.4.3, Vitest 3.2.7, Material-UI v4 4.12.4, `apollo-boost` 0.4.9, `react-router-dom` 5.3.4, `recharts` 1.8.6, `@fullcalendar/*` 4.4.2, `react-grid-layout` 0.16.6, `notistack` 0.6.1, `moment` 2.31.0 | UI stack in `ui/` (resolved versions from `ui/yarn.lock`) |

## Known gaps

Dependency-health snapshot (`go list -m -u`, `govulncheck ./...` and `yarn audit` run against current `master` at `3af0046` on 2026-12-24), summarized here; related operational gaps are also listed in [runbook.md](./runbook.md) and process targets in [process.md](./process.md).

**Go dependency health**

- `govulncheck ./...` reports **No vulnerabilities found** (0 reachable, 0 module-level) after the 2026-12-24 dependency sweep.
- `jinzhu/gorm v1.9.2` is **held back on purpose** (legacy GORM v1; v1.9.16 is the latest v1 patch and `gorm.io/gorm` is V2, both out of scope for the sweep). `kelseyhightower/envconfig v1.4.0` is the latest release (2019). All other direct Go dependencies are current as of 2026-12-24 (`lib/pq v1.12.3`, `go-sql-driver/mysql v1.11.0`, `mattn/go-sqlite3 v1.14.55` with SQLite 3.55.0, `golang.org/x/crypto v0.62.0`, `golang.org/x/sys v0.51.0`, `golang.org/x/text v0.45.0`, `golang.org/x/tools v0.54.0`, `golang.org/x/mod v0.44.0`, `vektah/gqlparser/v2 v2.5.67`, `zerolog v1.35.1`, `magiconair/properties v1.19.0`). Deprecated `google.golang.org/appengine` and `cloud.google.com/go` are no longer in `go.mod`; `jinzhu/inflection v1.0.0` and `jinzhu/now v1.0.1` were refreshed.
- Toolchain mismatch: `go.mod` declares `go 1.26.0`, CI uses Go 1.27.x, `docker/Dockerfile.dev` uses `golang:1.26-bookworm` (matches `go.mod`), and `docker/Dockerfile.build` pins goreleaser-cross v1.27.0.

**UI dependency health**

- `yarn audit`: **163 vulnerability instances** (8 low, 59 moderate, 88 high, 8 critical) / **105 unique advisories** (7 low, 44 moderate, 48 high, 6 critical) across 950 packages. By root, `apollo` accounts for 41 unique advisories, `jsdom` 24, `vitest` 14, `rimraf` 9, `vite` 6, `recharts` 3, `@vitejs/plugin-react` 3, `react-infinite` 2, `tslint-sonarts` 2, and `tslint` 1; most sit in the dev toolchain.
- Production-only audit (`yarn audit --groups dependencies`): **5 unique advisories** (3 high, 2 moderate) across 288 packages, reachability not assessed: `lodash` (high code injection via `_.template` imported key names; moderate prototype pollution via `_.unset`/`_.omit`/`_.pullAt`) through `recharts`; `d3-color` (high ReDoS) through `recharts`; `semver` (moderate ReDoS) through `react-infinite > enzyme-adapter-react-16`; `node-fetch` (high secure-header forwarding) through `react-infinite > enzyme-adapter-react-16`. The `moment` path-traversal advisory was addressed by bumping `moment` to 2.31.0.
- Key outdated/deprecated packages: React 16.14.0 (latest 19.3.1); `react-router-dom` 5.3.4 (latest 7.18.8); MUI v4 4.12.4 (v4 no active development since Sep 2021); TypeScript 3.7.2 (latest 7.1.2); Vite 6.4.3 (6.4.6 is within the declared `^6.4.3` range; latest 8.4.6); Vitest 3.2.7 (latest 5.1.2); `tslint` 5.20.1 and `tslint-sonarts` 1.9.0 are deprecated in favor of ESLint; Prettier 1.19.1 (latest 3.10.3); Apollo CLI 2.34.0 deprecated; `apollo-boost` / `react-apollo` / `@apollo/react-hooks` superseded by `@apollo/client`; `graphql` 15.11.0 (latest 17.1.0); `recharts` 1.8.6 (latest 3.11.3); FullCalendar 4.4.2 (latest 7.2.0); `react-grid-layout` 0.16.6 (latest 3.1.0); `notistack` 0.6.1 (latest 3.0.2); `react-color` is pinned to `3.0.0-beta.3`; `react-infinite` 0.13.0 has no newer release. Yarn 1 lockfile, no `.nvmrc`/`engines`/`packageManager` pin, and no pinned Node version in `docker/Dockerfile.dev`.

**Build, dev and operations**

- The clean-clone build is fixed: `generated/` is committed and the default (non-`ui`) build embeds the placeholder UI, so `go build ./...` and `go test ./...` work in a fresh clone. `make ci` runs `setup` (`download-tools`, `install`, `generate-js`), `verify-generated`, `lint`, `test` and `build`; `make build` builds the UI and the binary with the real UI embedded; `make build-bin-local` is an alias. Still open: Node/Yarn versions are unpinned (no `.nvmrc`, `engines` or `packageManager`); `.gitignore` omits `.env.local`; `make VERSION` reports the latest reachable tag (`0.11.1` today) rather than commit distance; `make build`'s static link flags (`-extldflags "-static"`) do not work on macOS (documented in README).
- `docker/Dockerfile.dev` now uses `golang:1.26-bookworm` with Node 20 and global Yarn and runs `make setup build`; local Docker builds/compose and `make release-snapshot` were not executed in the verification environment (no Docker daemon). `docker-compose.yml` still contains the obsolete top-level `version: "3.9"` key. `.goreleaser.yml` disables checksums; release tags `v0.9.0` through `v0.11.1` exist and `.github/workflows/release.yml` publishes GitHub Releases and `ghcr.io/philosowaffle/traggo` images on release-on-merge, tag push, or manual dispatch.
- Fork identity is complete: the Go module path (`github.com/philosowaffle/traggo`), UI links, README badges, GHCR namespace, `.goreleaser.yml` image templates, `docker/Dockerfile` source label, and release owner all point at `philosowaffle/traggo`. Remaining upstream references are the README logo URL (`raw.githubusercontent.com/traggo/logo`), README fork attribution/credits links to `traggo/server`, and the `traggo/server` origin credit in docs page footers.
- `/healthz` is a static 200 (no DB check; no `/readyz`), the scratch image has no shell but includes a CA certificate bundle for outgoing TLS (OIDC) and has no `VOLUME` or non-root `USER`, and there are no backup scripts or log rotation in the binary. There are no versioned migrations (startup AutoMigrate only; back up before upgrading; no rollback/downgrade; legacy plaintext device tokens are deleted on upgrade).
- Process gaps: squash-only merges with type labels and `Closes #N` are not enforced (no PR template or label check; only `.github/ISSUE_TEMPLATE/*` exists); `golangci-lint` and an ESLint replacement for deprecated TSLint are **(target)** conventions; there is no `.golangci.yml`; no CODEOWNERS or Dependabot config file.

**API, data and security**

- Authentication is hardened: device tokens are stored as SHA-256 hashes, expiry is enforced per request plus by the 10-minute cleanup sweep, failed logins are throttled per username in memory, `logout` revokes the current device and clears the cookie, and cookies support `TRAGGO_COOKIE_FORCE_SECURE`. Remaining limitations: the login throttle is per-process in memory (not shared across replicas and reset on restart); token/cookie security still relies on TLS termination and a sane password; legacy plaintext device tokens are deleted at startup (users must log in again).
- SQLite is the supported default database and the only backend for statistics. Postgres and MySQL/MariaDB fresh-database startup, admin login, and tag/timespan CRUD are smoke-tested in CI (`db-smoke`: Postgres 16 + MariaDB 11.4), while regular unit tests run on SQLite; the MySQL driver requires MySQL ≥ 8.0 or MariaDB ≥ 10.11, and Oracle MySQL 8 may still hit error 1093 in `replaceTimeSpanTags`. `.env.sample` documents all three dialect values.
- Some time span write paths ignore database errors (`timespan/create.go`, `timespan/update.go`, `timespan/stop.go`), and converters panic on unknown enum/interval values (`time/interval.go`, `dashboard/convert/entrytype.go`, `dashboard/convert/position.go`); auth middleware panics if a device references a missing user.
- Upstream `traggo/server` was archived on 2026-11-29 (last release v0.8.3); some of its open modernization PR series #254–#267 have been ported into the fork (Vite migration, auth hardening, health/timeouts, dependency bumps) while older UI core majors remain (React 16, MUI v4, TypeScript 3.7, legacy Apollo, TSLint). User-facing documentation now lives in [docs/](./README.md).
