# Architecture

Traggo is a self-hosted, tag-based time tracker shipped as a single Go binary. One `gorilla/mux` HTTP router serves a GraphQL API (`schema.graphql`) and a React single-page app (`ui/`) embedded in the binary, backed by SQLite by default (Postgres and MySQL/MariaDB are also supported for startup and CRUD; see [Persistence](#persistence)).

Related docs: [design.md](./design.md) for product scope and domain concepts, [runbook.md](./runbook.md) for setup, build, configuration and operations, [process.md](./process.md) for contributor workflow, and [decisions/](./decisions/) for retroactive architecture decision records.

## Overview

```mermaid
flowchart LR
    Browser["Browser SPA (React, HashRouter)"]

    subgraph Binary["traggo Go binary (default port 3030)"]
        Router["gorilla/mux router"]
        Auth["auth.Middleware (token -> user/device context)"]
        GraphQL["/graphql handler (gqlgen + Playground)"]
        UI["ui.Register (embedded UI assets)"]
        Resolvers["Domain resolvers (user, tag, device, timespan, statistics, setting, dashboard)"]
        DB["database.New (GORM v1)"]
    end

    SQLite[("SQLite data/traggo.db")]

    Browser -->|HTTP| Router
    Router --> Auth
    Auth --> GraphQL
    Auth --> UI
    GraphQL --> Resolvers
    Resolvers --> DB
    DB --> SQLite
```

- The Go backend is the only process to deploy. The UI build (`ui/build`) is embedded at compile time and served from the same origin as `/graphql`.
- `schema.graphql` at the repository root is the single API contract. It drives Go code generation (gqlgen) and TypeScript client code generation (Apollo CLI).
- SQLite is the supported default database path. Postgres and MySQL/MariaDB fresh-database startup plus tag/timespan CRUD are smoke-tested in CI; statistics remain SQLite-only (see [Persistence](#persistence)).

## Components

### Go package map

| Package / path | Responsibility | Internal dependencies |
| --- | --- | --- |
| `main.go` (package `main`) | Wiring: dispatch `traggo healthcheck` before startup, otherwise load config, init logger, open DB, ensure default admin via `database.EnsureDefaultUser`, start device cleanup goroutine, build router (`/graphql` + embedded UI) wrapped with `health.Wrap`, start server with configured timeouts. Build metadata (`BuildMode`, `BuildCommit`, `BuildVersion`, `BuildDate`) is injected via ldflags. | `auth`, `config`, `config/mode`, `database`, `graphql`, `health`, `logger`, `model`, `server`, `ui` |
| `config`, `config/mode` | Loads config from env vars and layered `.env` / `.ini` files via `envconfig` + `godotenv`; decodes log level; holds dev/prod build mode. | `config/mode` |
| `model` | GORM entities (`User`, `Device`, `TagDefinition`, `TimeSpan`, `TimeSpanTag`, `UserSetting`, `Dashboard`, `DashboardEntry`, `DashboardTagFilter`, `DashboardRange`), the GraphQL `Time` scalar, `Version`, and the `All()` AutoMigrate list. Leaf package. | stdlib only |
| `database` | Opens the GORM connection, blank-imports sqlite3/mysql/postgres dialects, sets connection limits and SQLite pragma, creates the SQLite directory, runs `AutoMigrate(model.All()...)` (returning errors), ensures the default admin user, provides dialect-aware identifier quoting. | `logger`, `model`, `user/password` |
| `auth`, `auth/rand` | HTTP token middleware that sets user/device context values, `@hasRole` directive implementation, expired-device cleanup goroutine, crypto-random token generator. | `model`, `generated/gqlmodel` |
| `graphql` | Builds the gqlgen handler and Playground handler, embeds all per-domain resolver structs into one resolver root, registers the `hasRole` directive, enforces request limits. | all domain packages, `auth`, `logger`, `generated/*` |
| `user`, `user/password` | Admin user CRUD, `currentUser`, bcrypt password hashing/comparison. | `auth`, `model`, `generated/gqlmodel` |
| `device` | Login, device CRUD, `currentDevice`, session cookie creation callback. | `auth`, `auth/rand`, `model`, `user/password`, `generated/gqlmodel` |
| `tag` | Per-user tag definitions CRUD and suggestions; rename/remove cascades through time spans and dashboard entry keys in transactions. | `auth`, `database`, `model`, `generated/gqlmodel` |
| `timespan` | Time span CRUD, running timers, stop/copy, tag replacement, tag suggestions, UTC/user-wall-time conversion. | `auth`, `database`, `model`, `generated/gqlmodel` |
| `statistics` | `stats` / `stats2` aggregation; SQL group-by tag over ranges. | `auth`, `model`, `setting`, `time`, `generated/gqlmodel` |
| `setting` | Per-user UI settings with defaults. | `auth`, `model`, `generated/gqlmodel` |
| `dashboard`, `dashboard/convert`, `dashboard/dbrange`, `dashboard/entry`, `dashboard/util` | Dashboard, entry and named-range CRUD; model <-> GraphQL conversion (enums, intervals, tag filters, positions). | `auth`, `model`, `time`, `generated/gqlmodel`, internal subpackages |
| `time` | Parses relative/static date ranges via `go-timemath` and buckets ranges by interval. | `model`, `generated/gqlmodel` |
| `logger` | Zerolog setup, GORM SQL logger (redacts binary values), GraphQL query logger (redacts passwords, truncates long queries). | `gqlgen`, `zerolog` |
| `health` | Unauthenticated `/healthz` handler (`GET`/`HEAD` -> `200 ok\n`), `Wrap` to serve it in front of the auth router, and `Check` used by the `traggo healthcheck` CLI check. Leaf package (stdlib only). | stdlib only |
| `server` | Starts the HTTP server with configured read/write/idle/header timeouts and performs a graceful, bounded-timeout shutdown on SIGINT and SIGTERM (waits for requests to drain, force-closes on timeout). | `zerolog` |
| `ui` | Embeds `ui/build` with `//go:embed build` and registers fixed static routes. | `gorilla/mux`, `zerolog` |
| `test`, `test/fake` | Test-only helpers: in-memory SQLite via `test.InMemoryDB`, DB builders/assertions, captured logger, time helpers, fake auth contexts. | `database`, `model`, `auth`, `logger` |
| `test/integration` | Env-gated Postgres/MySQL smoke test (skipped when `TRAGGO_TEST_POSTGRES_DSN` / `TRAGGO_TEST_MYSQL_DSN` are unset): empty-DB migration, default admin login, tag/timespan CRUD with tags, dashboard tag references. | `database`, `device`, `tag`, `timespan`, `model`, `generated/gqlmodel`, `test/fake` |
| `hack/datagen` | Standalone SQLite sample-data seeder (writes `data.db` in the current directory). | `database`, `logger`, `model`, `time`, `user/password` |
| `generated/gqlschema`, `generated/gqlmodel` | Generated by gqlgen from `schema.graphql`. Not committed: `generated` is gitignored and created by `make generate-go`. | — |

Dependency direction is layered and acyclic: `main` -> `graphql`, `auth`, `database`, `server`, `ui`, `logger`, `config` -> domain packages -> `model` (leaf). `generated/gqlmodel` and `generated/gqlschema` are imported almost everywhere and must exist before the module compiles. There is no service layer between resolvers and GORM: domain packages own their database access directly.

### HTTP routes

Auth middleware (`auth.Middleware(db)`) runs on every router path inside the authenticated router (`main.go`, `initRouter`). `health.Wrap` handles `/healthz` in front of that router, so `/healthz` never reaches auth and does not touch the session/user layer.

| Route | Handler | Notes |
| --- | --- | --- |
| `/healthz` | `health.Handler` (via `health.Wrap`) | Unauthenticated liveness check; `GET`/`HEAD` return `200` with `text/plain` body `ok\n`, other methods `405` with `Allow: GET, HEAD`. No DB check. |
| `/graphql` | `graphql.Handler` | GET/POST GraphQL. An `Accept` header containing `text/html` without `application/json` serves the gqlgen Playground (`graphql/handler.go`). |
| `/`, `/index.html` | `ui.Register` | Embedded SPA `index.html`. |
| `/manifest.json`, `/service-worker.js`, `/asset-manifest.json` | `ui.Register` | Fixed embedded files, read at startup. |
| `/static/{type}/{resource}` | `ui.Register` | Serves embedded `ui/build/static/...` with a one-year immutable `Cache-Control` header. |
| `/favicon.ico`, `/favicon-16x16.png`, `/favicon-32x32.png`, `/favicon-192x192.png`, `/favicon-256x256.png` | `ui.Register` | Fixed embedded files. |

There are no REST, metrics or gRPC endpoints beyond the health endpoint.

## Data Flow

### Startup

1. `main` sets `mode.Set(BuildMode)`. If the first argument is `healthcheck`, it runs `runHealthcheck` instead of starting the server: it loads `config.Get()` and calls `health.Check` against `http://127.0.0.1:<port>/healthz` with a 3-second timeout, exiting 0 on `200` and 1 with a stderr message otherwise. Normal startup continues with `config.Get()`. Config errors are collected as `FutureLog` entries (`config/error.go`), logged after `logger.Init`, and fatal/panic-level errors exit with code 1.
2. `initDatabase` calls `database.New(conf.DatabaseDialect, conf.DatabaseConnection)`. A missing SQLite directory is created; `AutoMigrate` runs on every startup and a migration error stops startup. `database.EnsureDefaultUser` creates a default admin from `TRAGGO_DEFAULT_USER_NAME` / `TRAGGO_DEFAULT_USER_PASS` with bcrypt cost `TRAGGO_PASS_STRENGTH` when the users table is empty.
3. `initCleanUp` starts `auth.CleanUp` in a goroutine; every 10 minutes it deletes expired `ShortExpiry` and `LongExpiry` devices.
4. `initRouter` builds the `/graphql` handler, registers UI routes, applies `auth.Middleware(db)` to those routes, and wraps the router with `health.Wrap` so `/healthz` is served unauthenticated before auth middleware.
5. `server.Start` listens on `:TRAGGO_PORT` with the configured `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout` and `IdleTimeout` values. SIGINT and SIGTERM both trigger a graceful shutdown with a bounded `TRAGGO_SHUTDOWN_TIMEOUT` (5s default): in-flight requests drain, remaining connections are force-closed on timeout, and the process exits 0.

### GraphQL request

1. **Auth middleware** (`auth/middleware.go`, `Middleware` + `reqisterUser`) runs for every request:
   - Token sources, in order: `Authorization: traggo <token>` header, `traggo` cookie, `token` query/form value (`getToken`).
   - Looks up a `model.Device` by token, then its `model.User`. It panics if the device references a missing user.
   - For admin devices, `X-Traggo-Impersonate: <userID>` replaces the context user with that user while keeping the admin device.
   - If `device.ActiveAt` is older than 5 minutes it refreshes `ActiveAt` and re-sets the session cookie for cookie-based requests.
   - Stores user, device, and create/destroy session callbacks in the request context.
2. **Handler** (`graphql/handler.go`, `Handler`):
   - `Accept: text/html` without `application/json` serves the Playground.
   - Requests whose `Content-Length` exceeds `TRAGGO_GRAPHQL_MAX_BODY_BYTES` get HTTP 413 with `{"errors":[{"message":"request body too large","extensions":{"code":"REQUEST_BODY_TOO_LARGE"}}]}`; the body is also wrapped in `http.MaxBytesReader`.
   - gqlgen is configured with `Options`, `GET`, and `POST` transports, an LRU query cache of 1000 entries, a parser token limit of 10000, introspection, and a fixed complexity limit when `TRAGGO_GRAPHQL_COMPLEXITY_LIMIT` > 0. `logger.GQLLog()` wraps responses.
3. **Authorization**: the `@hasRole(role: Role!)` directive calls `auth.HasRole()` (`auth/hasrole.go`). `USER` requires any logged-in user; `ADMIN` also requires `user.Admin`. Fields without the directive (`login`, `currentUser`, `currentDevice`, `version`, `userSettings`) accept anonymous requests.
4. **Resolvers**: the root resolver (`graphql/resolver.go`, `NewResolver`) embeds one resolver struct per domain package plus `version`; `RootQuery()` and `RootMutation()` return that root. Each resolver method performs validation, user-scoped GORM queries (`auth.GetUser(ctx).ID`), explicit transactions for multi-step writes, and `model` <-> `gqlmodel` conversion (`jinzhu/copier.Copy` or explicit converters such as `timespan/convert.go` and `dashboard/convert/`).
5. **Response logging**: `logger.GQLLog()` logs the query on one line at debug level (or errors at error level), redacts `pass` values, and truncates queries at 2048 bytes.

### UI request

The browser loads static assets from `ui.Register`. Routing is client-side through `HashRouter`, so routes live in the URL fragment and only `/` and asset files are requested from Go. The SPA calls `./graphql`, which resolves to `/graphql` on the same origin. In development, the CRA dev server on port 3000 proxies `/graphql` to `http://localhost:3030` (`ui/package.json` `proxy`).

## GraphQL API and codegen

- **Schema**: `schema.graphql` at the repository root defines `RootQuery`, `RootMutation`, a custom `Time` scalar, `Role` enum, `@hasRole(role: Role!)` directive, and all input/output types. `login`, `currentUser`, `currentDevice`, `version`, and `userSettings` have no role directive; all other fields carry `@hasRole`.
- **gqlgen config (`gqlgen.yml`)**: input `schema.graphql`; executable schema to `generated/gqlschema/generated.go` (package `gqlschema`); models to `generated/gqlmodel/generated.go` (package `gqlmodel`); `Time` mapped to `github.com/traggo/server/model.Time`; JSON struct tags. Both generated directories are gitignored (`generated` in `.gitignore`).
- **Resolver layout**:
  - `graphql/resolver.go` (`NewResolver`) embeds `user.ResolverForUser`, `tag.ResolverForTag`, `device.ResolverForDevice`, `timespan.ResolverForTimeSpan`, `statistics.ResolverForStatistics`, `setting.ResolverForSettings`, `dashboard.ResolverForDashboard`, and `version`.
  - Resolver structs live beside their domain package (for example `device/deviceresolver.go`, `tag/tagresolver.go`, `timespan/timespanresolver.go`, `setting/settingresolver.go`). Methods are named after schema fields; method arguments follow schema arguments (GraphQL scalar/enum inputs arrive as `model.Time`, `gqlmodel.DeviceType`, and similar generated types).
  - `graphql/directive.go` (`NewDirective`) wires `HasRole: auth.HasRole()`. `graphql/handler.go` builds the HTTP handler and Playground.
- **Codegen commands**:
  - `make download-tools` installs `goimports@v0.1.10` into GOPATH's `bin` directory and runs `go mod download`. gqlgen v0.17.98 is pinned through the `tool` directive in `go.mod`.
  - `make generate-go` runs `go tool gqlgen --verbose` to regenerate `generated/gqlschema/generated.go` and `generated/gqlmodel/generated.go`. The `generated` directory is gitignored and must be created before `go build` or `go test` compiles.
  - `make generate-js` runs `(cd ui && yarn generate)`, which invokes Apollo CLI (`apollo client:codegen --target typescript --localSchemaFile ../schema.graphql --excludes **/*local.ts --globalTypesFile src/gql/__generated__/globalTypes.ts`) and writes per-operation types plus `ui/src/gql/__generated__/globalTypes.ts` into `ui/src/gql/__generated__/`. `__generated__` is gitignored.
  - `make generate` runs both `generate-go` and `generate-js`. Neither generated output should be hand-edited.

### Adding a field end to end

The example below adds a `note: String` field to `Device` (schema -> model -> resolver -> UI). The same steps apply to new root queries and mutations.

1. **Schema** — edit `schema.graphql`:
   - Add the field to the type, e.g. `note: String` inside `type Device { ... }`. For a new operation add it under `RootQuery` or `RootMutation` with `@hasRole(role: USER)` (or `ADMIN`) unless it must be anonymous. New arguments or inputs follow the existing `Input*` naming (for example `InputDashboardEntryPos`).
2. **Model** — if the field is stored in the database, add it to the matching struct in `model/` (here `Device.Note string` in `model/device.go`). All persisted models are listed in `model.All()` (`model/all.go`), and startup `AutoMigrate` adds missing columns to existing databases. For SQLite-only changes keep the gorm tags consistent with the other models.
3. **Generate Go** — run `make generate-go`. It regenerates `generated/gqlmodel` and `generated/gqlschema` from the schema, and the generated `gqlmodel.Device` struct now has a `Note` field. Do not edit `generated/` by hand; rerun this after every `schema.graphql` change.
4. **Resolver** — for an existing object type, resolvers build `gqlmodel` values from `model` values:
   - Same-named fields are filled by `copier.Copy` (for example `device/get.go` `Devices`, `device/current.go` `CurrentDevice`, `device/create.go`, `device/update.go`). If a type uses an explicit converter (for example `dashboard/convert/*.go`, `timespan/convert.go`, `setting/usersettings.go`), add the mapping there.
   - For computed fields or a new root query/mutation, implement a method on the owning resolver struct in its domain package. The method name is the schema field name (camel-cased on the Go side); arguments match the schema fields; return `(*gqlmodel.Result, error)`. For example, for a new `RootQuery` field `deviceNotes: [String!]` you add:
     ```go
     func (r *ResolverForDevice) DeviceNotes(ctx context.Context) ([]string, error) { ... }
     ```
     Scope every query by `auth.GetUser(ctx).ID`, check every DB error, and wrap multi-step writes in `Begin` / `Commit` / `Rollback`. If you add a new domain package or resolver struct, embed it in `graphql/resolver.go` (`NewResolver` and `resolver`).
5. **Generate UI types** — add the field to the operation selection set in the matching `ui/src/gql/*.ts` file (for devices, `ui/src/gql/device.ts`, e.g. the `Devices` query), then run `make generate-js` (or `cd ui && yarn generate`). This writes `ui/src/gql/__generated__/Devices.ts` from `../schema.graphql`. Never edit `ui/src/gql/__generated__/` by hand.
6. **UI** — use the generated type in the component. For example `ui/src/devices/DevicesPage.tsx` imports `Devices` from `../gql/__generated__/Devices`; the new field is available on `data.devices`. Add calls through `useQuery` / `useMutation` from `@apollo/react-hooks`, and update manual Apollo cache handling in `ui/src/gql/utils.ts` (and components that use `readQuery` / `writeQuery`) if the query's shape changes.
7. **Tests** — add or extend `*_test.go` beside the Go package using `test.InMemoryDB` and `test/fake` contexts; UI changes can add Jest tests run by `make test-js`. See [Testing](#testing).

## Domain model

```mermaid
erDiagram
    USER ||--o{ DEVICE : owns
    USER ||--o{ TAG_DEFINITION : defines
    USER ||--o{ TIME_SPAN : tracks
    USER ||--o{ DASHBOARD : owns
    USER ||--o| USER_SETTING : configures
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
    }
    DEVICE {
        int ID PK
        string Token UK
        int UserID FK
        string Name
        string Type
        time CreatedAt
        time ActiveAt
    }
    TAG_DEFINITION {
        string Key
        int UserID FK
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
```

- Entities are defined in `model/user.go`, `model/device.go`, `model/tagdefinition.go`, `model/timespan.go`, `model/setting.go`, and `model/dashboard.go`; `model.All()` is the AutoMigrate list.
- User-owned rows carry `UserID` with `REFERENCES users(id) ON DELETE CASCADE`; resolvers scope queries by `auth.GetUser(ctx).ID`. SQLite also enforces foreign keys via `PRAGMA foreign_keys = ON` (`database/database.go`).
- `TimeSpanTag` has no primary key and no foreign key to `TagDefinition`; tags are key/value strings bound by `Key`. `tagsExist` (`timespan/tagcheck.go`) rejects unknown tag keys and duplicate keys in application code. `TagDefinition.Usages` is computed (`gorm:"-"`), not a database column.
- Time spans store both UTC instants and user wall-clock values plus `OffsetUTC` so local-day boundaries and the original zone can be reconstructed (`timespan/convert.go`). Running timers are rows with `EndUTC` / `EndUserTime` NULL. `oldStart` on the GraphQL type is computed for updates, not stored.
- Dashboards denormalize entry configuration: `Keys` is a comma-separated tag-key list, `RangeID` references `DashboardRange` or is `-1` (`model.NoRangeIDDefined`) with `RangeFrom` / `RangeTo` strings, positions are JSON strings (`dashboard/convert/position.go`), and tag filters are include/exclude rows (`DashboardTagFilter.Include`). Tag rename cascades through `tag/update.go`; tag and range removal are blocked when referenced by dashboard entries (`tag/remove.go`, `dashboard/dbrange/remove.go`).
- User setting defaults when no row exists (`setting/get.go`): theme `GruvboxDark`, locale `American`, first day `Monday`, datetime input `Fancy`. Allowed values are schema enums in `schema.graphql` and constants in `model/setting.go`.

## Persistence

- **ORM**: `github.com/jinzhu/gorm v1.9.2` (`go.mod`), the legacy GORM v1 line. Active development moved to `gorm.io/gorm` v2; see [Known gaps](#known-gaps).
- **Supported database**: SQLite 3 is the supported default (`TRAGGO_DATABASE_DIALECT=sqlite3`, default connection `data/traggo.db`). `database.New` blank-imports the sqlite3, mysql, and postgres dialects. Fresh-database startup, admin login, and tag/timespan CRUD for Postgres and MySQL/MariaDB are smoke-tested in CI (`db-smoke` job, `test/integration/smoke_test.go`, MariaDB 11.4), but:
  - `statistics/summary.go` uses SQLite-specific SQL: `julianday(...)`, a `WITH dates(query_start, query_end) AS (VALUES ...)` CTE, and `round(..., 0)`. Statistics are therefore still SQLite-only.
  - SQLite-only pragma/connection settings (`PRAGMA foreign_keys = ON`, `SetMaxOpenConns(1)`) live in `database/database.go`.
  - Unit tests run on SQLite via `test.InMemoryDB`; only the env-gated smoke test runs against Postgres/MySQL. `.env.sample` documents `sqlite3` as the default dialect.
  - If MySQL is used, the driver (`go-sql-driver/mysql v1.11+`) requires MySQL ≥ 8.0 or MariaDB ≥ 10.11.
- **Connection handling**: max 10 open connections globally; SQLite is forced to 1 to avoid concurrent-write errors. Missing SQLite data directories are created with mode `0777`.
- **Migrations**: there are no versioned migration files. `database.New` calls `db.AutoMigrate(model.All()...)` on every startup and returns the error; `model.All()` is dependency-ordered so referenced tables exist first. GORM v1 AutoMigrate adds missing tables/columns/indexes; it does not provide rollback or version tracking, so back up the SQLite file before upgrading.
- **Seeding and sample data**: `database.EnsureDefaultUser` (called from `main.go`) creates the configured admin user only when the users table is empty. `go run ./hack/datagen` writes a standalone SQLite `data.db` in the current directory with an admin user, tag definitions, and random time spans (`-from`, `-to` flags default to `now/y`, `now`).
- **Logging**: `db.LogMode(true)` is always set. Queries go to `logger.DatabaseLogger` at debug level; database errors are logged at error level; `[]byte` values are redacted as `<binary>` (`logger/database.go`).

## Auth and sessions

- **Login and devices**: the public `login(username, pass, deviceName, type, cookie)` mutation looks up the user by name, verifies the bcrypt hash (`user/password/password.go`), validates the device type, and creates a `model.Device` with a unique 20-character token from `crypto/rand` (`auth/rand/random.go`, `device/create.go`). It returns `{token, user, device}`. Device types (`model/device.go`): `ShortExpiry` (1 hour), `LongExpiry` (30 days), `NoExpiry` (1 year); `DeviceType.Seconds()` drives cookie `MaxAge`. With `cookie: true` the login sets the `traggo` session cookie through a context callback.
- **Tokens accepted** (`auth/middleware.go`, `getToken`), in order: `Authorization: traggo <token>` header, `traggo` cookie, then `token` query/form value. The middleware runs on every request (`router.Use(auth.Middleware(db))`).
- **Session cookie** (`sessionCookie`): `Path=/`, `HttpOnly`, `SameSite=Lax`, and `Secure` when the request is TLS or has `X-Forwarded-Proto: https`. The expiry callback calls `http.SetCookie` with `MaxAge` from the device type; the destroy callback sets the cookie with `MaxAge: -1`. `Middleware` refreshes `ActiveAt` and re-sets the cookie when a device has been inactive for 5 minutes.
- **Admin impersonation**: admin devices may send `X-Traggo-Impersonate: <userID>`; the middleware swaps the context user for that user while keeping the admin device.
- **Authorization**: there is no roles table; `model.User.Admin` is the only role flag. `@hasRole(role: USER)` requires a logged-in user, and `@hasRole(role: ADMIN)` additionally requires `user.Admin` (`auth/hasrole.go`). `currentUser` / `currentDevice` return null anonymously; `version` and `userSettings` need no login. Admin user CRUD is admin-only.
- **Expiry cleanup**: `auth.CleanUp` (`auth/cleanup.go`) runs in a goroutine and every 10 minutes deletes `ShortExpiry` / `LongExpiry` devices whose `active_at` is older than their expiry; `NoExpiry` devices are never deleted. Device expiry is enforced by this sweep, not per request.
- **Logout**: there is no dedicated logout mutation. The UI's `Logout` operation calls `removeCurrentDevice`, which deletes the current device row (`ui/src/gql/user.ts`, `device/remove_current.go`); `destroySession` exists in the request context but no resolver currently calls it.
- **Passwords**: bcrypt cost from `TRAGGO_PASS_STRENGTH` (default 10). Tokens are stored as plaintext `devices.token` values.

## Frontend

- **Stack** (`ui/package.json`, `ui/tsconfig.json`): React 16.12.0, TypeScript 3.7.2 with strict settings and `allowJs: false`, Create React App via `react-scripts` 3.2.0, Material-UI v4 (`@material-ui/core` 4.6.1, `@material-ui/icons`, `@material-ui/pickers`), Apollo Boost 0.4.4 with `react-apollo` / `@apollo/react-hooks` 3.1.3, `react-router-dom` 5.1.2 (`HashRouter`), `recharts`, `@fullcalendar/*` 4.x, `react-grid-layout`, `notistack`, `moment` / `moment-timezone`. Package manager is Yarn 1 (`ui/yarn.lock`); CI uses Node 20 and sets `NODE_OPTIONS=--openssl-legacy-provider` for `make build-js`. There is no `engines` or `.nvmrc` pin.
- **Entry and routing**: `ui/src/Root.tsx` nests `ApolloProvider` -> `BootUserSettings` -> `ThemeProvider` -> `MuiPickersUtilsProvider` -> `SnackbarProvider` -> `HashRouter` -> `Router`. `ui/src/Router.tsx` queries `CurrentUser`, redirects unauthenticated users to `/user/login`, and exposes `/admin/users` only when `user.admin` is true.

| Route | Main modules under `ui/src/` | GraphQL module | Backend features |
| --- | --- | --- | --- |
| `/user/login` | `login/LoginPage.tsx`, `login/LoginForm.tsx` | `gql/user.ts` (`Login`, `Logout`, `CurrentUser`) | Login, device type, session cookie (`cookie: true`, `deviceName: "web ui"`) |
| `/timesheet/list` | `timespan/DailyPage.tsx`, `timespan/Tracker.tsx`, `timespan/ActiveTrackers.tsx`, `timespan/DoneTrackers.tsx`, `timespan/TimeSpan.tsx`, `timespan/RefreshTimespans.tsx` | `gql/timeSpan.ts`, `gql/tags.ts` | Active timers, paged time spans, create/stop/update/remove |
| `/timesheet/calendar` | `timespan/calendar/CalendarPage.tsx`, `timespan/calendar/FullCalendarStyling.tsx` | `gql/timeSpan.ts`, `gql/tags.ts` | Range query `timeSpans(fromInclusive, toInclusive)` and create/edit/delete/start/stop; exposes `window.__TRAGGO_CALENDAR` debug handle |
| `/dashboards`, `/dashboard/:id` | `dashboard/DashboardsPage.tsx`, `dashboard/DashboardPage.tsx`, `dashboard/DateRanges.tsx`, `dashboard/AddDashboardDialog.tsx`, `dashboard/Entry/*` | `gql/dashboard.ts`, `gql/statistics.ts`, `gql/tags.ts` | Dashboards, named ranges, entries, `stats`/`stats2`, layout updates |
| `/user/tags` | `tag/TagPage.tsx`, `tag/AddTagDialog.tsx`, `tag/TagSelector.tsx`, `tag/FormTagSelector.tsx`, `tag/suggest.ts` | `gql/tags.ts`, `gql/dashboard.ts` | Tag CRUD, tag suggestions; dashboard refetch after tag changes |
| `/user/devices` | `devices/DevicesPage.tsx`, `devices/AddDeviceDialog.tsx`, `devices/typeutils.ts` | `gql/device.ts`, `gql/user.ts` | Device list/current device, create (returns token), update, remove |
| `/user/settings` | `setting/SettingsPage.tsx`, `provider/ThemeProvider.tsx`, `provider/UserSettingsProvider.tsx` | `gql/settings.ts` | User settings: theme, date locale, first day of week, datetime input style |
| `/admin/users` (admin only) | `user/UsersPage.tsx`, `user/AddUserDialog.tsx` | `gql/user.ts` | Admin user CRUD |
| all pages | `common/Page.tsx` | `gql/user.ts`, `gql/dashboard.ts`, `gql/version.ts` | App shell/nav, dashboard list, logout, version display |

- **Shared code**: `common/` has the page shell and reusable MUI controls (`Page`, `DateTimeSelector`, `RelativeDateTimeSelector`, `TagChip`, `ConfirmDialog`, and others); `provider/` holds Apollo, MUI theme, notistack snackbar, and boot-time user settings; `utils/` holds time/range helpers and `utils/strip.ts` (removes Apollo `__typename` before mutation inputs). `gql/` contains all GraphQL operations as `gql` template literals; there are no `.graphql` operation files.
- **Apollo cache**: the client is default normalized cache with manual patching through `cache.readQuery` / `cache.writeQuery` (`ui/src/gql/utils.ts`, `ui/src/timespan/TimeSpan.tsx`, `ui/src/login/LoginForm.tsx`). `TimeSpans` uses `@connection(key: "AllTimeSpans")` (`ui/src/gql/timeSpan.ts`). Keep these patches in sync when query shapes change.
- **Build and embedding**: `make build-js` runs `(cd ui && yarn build)` (`react-scripts build`) and produces `ui/build/` (`postbuild` removes source maps with `rimraf build/**/*.map`). `homepage: "."` makes asset URLs relative. `ui/serve.go` embeds the directory with `//go:embed build` and `fs.Sub(uiDir, "build")`; `ui/build` is gitignored (`build` in `.gitignore`), so it must exist before any Go compile. `make build-bin-local` runs `pre-build` (which depends on `build-js`) before `CGO_ENABLED=1 go build -tags 'netgo osusergo sqlite_omit_load_extension' ... -o ./build/traggo-server`.
- **Serving constraints**: `ui.Register` registers a fixed route list; `serveFile` opens and reads files at startup and panics if a required file is missing. There is no catch-all / SPA history fallback; `HashRouter` keeps routes in the URL fragment. Moving to `BrowserRouter` would require adding a server fallback route.
- **Development**: run the Go server on port 3030 (`.env.development` sets debug logging and in-memory SQLite) and the CRA dev server separately with `cd ui && yarn start` (port 3000, proxies `/graphql` to `http://localhost:3030`). Generated GraphQL types must exist before `yarn start`, `yarn build`, or type-checking: run `make generate` (or `cd ui && yarn generate`).
- **Lint, format and tests**: `make lint-js` runs `yarn format:check` then `yarn lint:check`; `make format-js` runs prettier (`cd ui && yarn format`); `make test-js` runs `cd ui && CI=true yarn test`. TSLint 5.20.1 + `tslint-sonarts` is the linter (deprecated) and Prettier 1.19.1 is the formatter (`ui/.prettierrc`: print width 130, 4 spaces, single quotes). `ui/src/utils/time.test.ts` is the only UI test file.

## Configuration

User-facing configuration reference lives in [configuration.md](./configuration.md); operational notes live in [runbook.md](./runbook.md). The configuration surface is `config.Config` (`config/config.go`), loaded from `TRAGGO_*` environment variables and layered files:

| Variable | Default | Meaning |
| --- | --- | --- |
| `TRAGGO_PORT` | `3030` | HTTP listen port |
| `TRAGGO_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error`, `fatal`, or `panic` |
| `TRAGGO_DEFAULT_USER_NAME` | `admin` | Admin username created on an empty database |
| `TRAGGO_DEFAULT_USER_PASS` | `admin` | Admin password (bcrypt-hashed) created on an empty database |
| `TRAGGO_PASS_STRENGTH` | `10` | bcrypt cost |
| `TRAGGO_DATABASE_DIALECT` | `sqlite3` | Database dialect: `sqlite3` (supported default), `postgres`, or `mysql` (startup/CRUD smoke-tested; statistics SQLite-only) |
| `TRAGGO_DATABASE_CONNECTION` | `data/traggo.db` | SQLite file path or Postgres/MySQL DSN; SQLite directory is created if missing |
| `TRAGGO_GRAPHQL_MAX_BODY_BYTES` | `262144` | Max GraphQL request body in bytes; larger requests get HTTP 413; must be > 0 |
| `TRAGGO_GRAPHQL_COMPLEXITY_LIMIT` | `500` | Fixed GraphQL query complexity limit; `0` disables it; must be >= 0 |
| `TRAGGO_COOKIE_FORCE_SECURE` | `false` | Force the `Secure` flag on the session cookie even when the request is not HTTPS |
| `TRAGGO_LOGIN_MAX_ATTEMPTS` | `10` | Max failed login attempts per username within the throttle window; `0` disables throttling; must be >= 0 |
| `TRAGGO_LOGIN_ATTEMPT_WINDOW` | `15m` | Window for failed login throttling; must be > 0 |
| `TRAGGO_READ_HEADER_TIMEOUT` | `5s` | HTTP server header read timeout; must be > 0 |
| `TRAGGO_READ_TIMEOUT` | `30s` | HTTP server full-request read timeout; must be > 0 |
| `TRAGGO_WRITE_TIMEOUT` | `60s` | HTTP server response write timeout; must be > 0 |
| `TRAGGO_IDLE_TIMEOUT` | `120s` | HTTP keep-alive idle timeout; must be > 0 |
| `TRAGGO_SHUTDOWN_TIMEOUT` | `5s` | Graceful shutdown drain timeout on SIGINT/SIGTERM; must be > 0 and stay below the container stop grace period (10s default) |

Loading order (`config/config.go`): `godotenv` loads, in order, `.env.development.local`, `.env.development`, `.env.local`, and `.env` from the working directory in dev mode (or the executable directory in prod mode), then `~/.config/traggo/server.ini` and `/etc/traggo/server.ini`. Existing process environment variables win over file values. `.env.sample` documents the variables; `.env.development` (tracked) enables debug logging and in-memory SQLite for development. `mode.Set(BuildMode)` defaults to `dev`; Makefile ldflags set `prod`.

## Cross-cutting patterns

- **Logging**: `logger.Init` configures a global zerolog `ConsoleWriter` to stdout with RFC3339 timestamps and the configured level. SQL logging is always enabled through `logger.DatabaseLogger` (debug queries, error rows, binary redaction). GraphQL requests go through `logger.GQLLog()` (debug for successful queries, error for errors, one line, `pass` redacted, 2048-byte truncation). Startup logs version, commit, build date, and mode.
- **Error handling**: resolvers return `(value, error)` with plain `errors.New` / `fmt.Errorf` messages; gqlgen maps them to GraphQL errors. There are no error codes or error types. Validation happens inside resolver functions (for example start-before-end checks in `timespan/convert.go`, tag key checks in `tag/create.go`). New code should check every returned `.Error`; some existing writes ignore errors (see [Known gaps](#known-gaps)).
- **Multi-tenancy**: almost every query and mutation scopes records by `auth.GetUser(ctx).ID`; dashboard and tag operations also verify ownership. There is no central tenant-enforcement layer, so a new resolver must copy the `auth.GetUser(ctx).ID` scoping pattern.
- **Transactions**: multi-step writes use explicit `Begin` / `Commit` / `Rollback` (for example `tag/update.go`, `tag/remove.go`, `timespan/replace_tags.go`, `dashboard/entry/update.go`).
- **Time handling**: time spans persist both UTC and user-local wall time plus offset (`model/timespan.go`, `timespan/convert.go`); the GraphQL `Time` scalar serializes RFC3339 and parses RFC3339 (`model/time.go`). Range bucketing and relative date parsing live in `time/parse.go` and `time/range.go`.
- **Build metadata**: `main.go` defines `BuildMode`, `BuildCommit`, `BuildVersion`, and `BuildDate`, populated by Makefile `LD_FLAGS`; they are exposed through the `version` query (`graphql/resolver.go`).
- **Testability seams**: package-level vars replace `time.Now`, token randomness, password comparison, executable path, signal notification, and server shutdown in tests (for example `device/create.go`, `auth/cleanup.go`, `config/config.go`, `server/server.go`).

## Testing

- **Layout**: standard Go `*_test.go` files beside each package; env-gated Postgres/MySQL smoke tests live in `test/integration/`. `ui/` tests run through Jest via CRA.
- **Helpers** (`test/`):
  - `test.InMemoryDB(t)` opens SQLite at `file::memory:?mode=memory&cache=shared` and calls `database.New`, so `AutoMigrate` runs (`test/db.go`).
  - `test.Database` / `test.UserWithDatabase` provide builders and assertions for users, devices, tag definitions, time spans, dashboards, ranges, and entries (`test/db.go`).
  - `test/fake` builds contexts with fake `User` / `UserWithPerm` and `Device` values (`test/fake/user.go`, `test/fake/device.go`).
  - `test.NewLogger(t)` captures zerolog entries; `test.LogDebug()` enables debug logging; `test/init.go` sets the level to warn for tests; `test/time.go` parses RFC3339/model times and timezone helpers.
- **Commands**: `make test-go` runs `go test --race -coverprofile=coverage.txt -covermode=atomic ./...`; `make test-js` runs `cd ui && CI=true yarn test`; `make test` runs both. On a clean clone, run `make download-tools install generate build-js` first: `generated/` and `ui/build` are gitignored and both `go build` and `go test ./...` need them to compile.
- **Coverage picture**: package coverage is high for most packages (`auth` 98.8%, `config` 97.5%, `database` 100%, `device` 96.6%, `graphql` 100%, `time` 100%, `user` 100%, `logger` 62.2%, and `model` 62.8%; `dashboard/convert` and `dashboard/util` report 0% on their own because they are exercised through parent package tests). Postgres/MariaDB fresh-DB startup and CRUD are smoke-tested in CI (`db-smoke` job), while migration-upgrade and embedded-UI-serving tests are still absent; one UI test file exists (`ui/src/utils/time.test.ts`).
- **Lint and format**: `make lint-go` runs `go vet ./...` and `goimports -l` over `*.go`; `make lint-js` runs prettier check and tslint check; `make format-go` / `make format-js` write formatting changes.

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
| React 16.12, TypeScript 3.7, `react-scripts` 3.2, Material-UI v4, `apollo-boost` 0.4, `react-router-dom` 5.1, `recharts` 1.8, `@fullcalendar/*` 4.x | UI stack in `ui/` |

## Known gaps

Dependency-health snapshot (`go list -m -u` and `govulncheck` re-run against current `master` on 2026-12-24; UI `yarn audit` from the 2026-12-24 research), summarized here; related operational gaps are also listed in [runbook.md](./runbook.md) and process targets in [process.md](./process.md).

**Go dependency health**

- `govulncheck ./...` reports **No vulnerabilities found** (0 reachable, 0 module-level) after the 2026-12-24 dependency sweep.
- `jinzhu/gorm v1.9.2` is **held back on purpose** (legacy GORM v1; v1.9.16 is the latest v1 patch and `gorm.io/gorm` is V2, both out of scope for the sweep). `kelseyhightower/envconfig v1.4.0` is the latest release (2019). All other direct Go dependencies are current as of 2026-12-24 (`lib/pq v1.12.3`, `go-sql-driver/mysql v1.11.0`, `mattn/go-sqlite3 v1.14.55` with SQLite 3.55.0, `golang.org/x/crypto v0.62.0`, `golang.org/x/sys v0.51.0`, `golang.org/x/text v0.45.0`, `golang.org/x/tools v0.54.0`, `golang.org/x/mod v0.44.0`, `vektah/gqlparser/v2 v2.5.67`, `zerolog v1.35.1`, `magiconair/properties v1.19.0`). Deprecated `google.golang.org/appengine` and `cloud.google.com/go` are no longer in `go.mod`; `jinzhu/inflection v1.0.0` and `jinzhu/now v1.0.1` were refreshed.
- Toolchain mismatch: `go.mod` declares `go 1.26.0`, CI uses Go 1.27.x, and `docker/Dockerfile.dev` still uses `golang:1.18.1`; `docker/Dockerfile.build` pins goreleaser-cross v1.27.0.

**UI dependency health**

- `yarn audit`: **315 unique advisories** (34 low, 87 moderate, 163 high, 31 critical) across 1,932 packages (1,755 instances). By root, `react-scripts` accounts for 292 unique advisories, Apollo CLI 48, `tslint` 22, and `tslint-sonarts` 3. Classifying by dependency type: 301 unique advisories are dev-only, 7 prod-only, and 7 reachable through both. Most sit in the old CRA/TSLint/Apollo CLI toolchain.
- Production-facing advisories (reachability not assessed): `moment 2.30.1` (path traversal GHSA-4p3w-j4w9-5jqw, fixed in 2.31.0); `lodash` via `recharts`/`react-color` (including critical GHSA-jf85-cpcp-j695, fixed in 4.17.12, plus high/moderate); `d3-color` via `recharts`; `path-to-regexp` via `react-router`; `ua-parser-js` via `react-infinite`/`enzyme-adapter-react-16`; `@babel/runtime`. `apollo` CLI also pulls `node-fetch` high advisory (dev tool).
- Key outdated/deprecated packages: React 16.12 (latest 19.3.1); `react-router-dom` 5.1.2 (latest 7.18.8); MUI v4 4.6.1 (v4 no active development since Sep 2021; `@mui/material` 9.6.0); `react-scripts` 3.2.0 (latest 5.0.1); TypeScript 3.7.2 (latest 7.1.2); `tslint` 5.20.1 and `tslint-sonarts` 1.9.0 are deprecated in favor of ESLint; Prettier 1.19.1 (latest 3.10.3); Apollo CLI 2.21.0 deprecated; `apollo-boost` / `react-apollo` / `@apollo/react-hooks` superseded by `@apollo/client`; `graphql` 14.5.8 (latest 17.1.0); `recharts` 1.8.5 (latest 3.11.3); FullCalendar 4.3.x (latest 7.2.0); `react-grid-layout` 0.16.6 (latest 3.1.0); `notistack` 0.6.1 (latest 3.0.2); `downshift` 3.2.10 is declared but unused; `react-color` is pinned to `3.0.0-beta.3`; `react-infinite` 0.13.0 has no newer release. Yarn 1 lockfile, no `.nvmrc`/`engines` pin, no Node version pinned in `docker/Dockerfile.dev`.

**Build, dev and operations**

- A clean clone cannot compile Go until `generated/` and `ui/build` exist. Run `make download-tools install generate build-js` before `go build` or `go test`; both directories are gitignored, and `ui/serve.go` embeds `build`.
- `make build` is a no-op: `Makefile` ends with a dangling `.PHONY: build` and no recipe. Use `make build-js` and `make build-bin-local`; there is no `make ci` target.
- SQLite is the supported default database. Postgres and MySQL/MariaDB fresh-database startup, admin login, and tag/timespan CRUD are smoke-tested in CI (MariaDB 11.4; MySQL ≥ 8.0 or MariaDB ≥ 10.11 required), but statistics SQL is still SQLite-specific and unit tests use SQLite; `.env.sample` documents `sqlite3` as the default.
- No versioned migrations; startup `AutoMigrate` only adds tables/columns/indexes and cannot roll back. Back up SQLite before upgrading.
- The Docker dev image (`docker/Dockerfile.dev`) is stale and unverified: Go 1.18.1 versus `go.mod` 1.26.0, unpinned distro Node/npm and global Yarn, and no `NODE_OPTIONS=--openssl-legacy-provider` for `make build-js`. The release path (`make release` via goreleaser-cross v1.27.0 in Docker) has not been exercised on the fork; CI (`build.yml`) runs on fork pushes/PRs and is wired to publish `ghcr.io/philosowaffle/traggo` images and GitHub Releases under `philosowaffle/traggo` for `v*` tags, but no fork release has been cut yet.
- Fork identity is partial: the Go module path is still `github.com/traggo/server` and all imports/module references use it, while README badges, Docker image namespace, `.goreleaser.yml` image templates, `docker/Dockerfile` source label, and release owner now point at `philosowaffle/traggo`.

**API, data and security**

- Auth tokens are stored as plaintext `devices.token` values; there is no login rate limiting; device expiry relies on the 10-minute cleanup sweep rather than a per-request check; there is no explicit logout mutation (the UI's `Logout` calls `removeCurrentDevice`). Cookie hardening (Path, HttpOnly, SameSite, Secure) is in place.
- Some write paths ignore database errors (for example `r.DB.Create(&timeSpan)` in `timespan/create.go`, and similar patterns in `timespan/update.go` and `timespan/stop.go`), and converters panic on unknown enum/interval values (`time/interval.go`, `dashboard/convert/entrytype.go`); auth middleware panics if a device references a missing user.
- `.gitignore` does not cover `.traggodata/`, `data/`, or `*.db`; there is no `golangci-lint` config (lint is `go vet` + non-gating `goimports -l`); no changelog or PR template; TSLint is deprecated.
- Upstream `traggo/server` was archived on 2026-11-29 (last release v0.8.3); its open modernization PR series #254-#267 is available as reference but not adopted, and user-facing documentation now lives in [docs/](./README.md).
