# Changelog
## [0.28.0] - 2027-01-01

### Features
- **calendar:** color calendar entries by first tag (FOUND-166) (#86)
- **api:** personal API tokens with absolute expiry and Bearer auth (FOUND-136) (#89)


### Bug Fixes
- **server:** handle ignored database errors (FOUND-156) (#88)


## [0.27.0] - 2026-12-31

### Features
- **ui:** sortable columns in dashboard tables (FOUND-170) (#87)


### Bug Fixes
- **api:** make timeSpans cursor.hasMore report whether another page exists (#85)


## [0.26.0] - 2026-12-31

### Features
- **settings:** add ISO 8601 date locale (#80)


## [0.25.1] - 2026-12-31

### Bug Fixes
- **ui:** bump minimatch to >=11.0.25 (GHSA-p9q2-3w37-w9wr) (#84)


## [0.25.0] - 2026-12-30

### Features
- **ui:** preselect a random palette color for new tags (#81)
- **profiles:** copy tags between profiles and pinned quick starts (FOUND-203) (#83)


### Bug Fixes
- **timespan:** enforce single start offset for user-time columns (FOUND-172) (#82)


## [0.24.0] - 2026-12-29

### Features
- **profiles:** global tags and global dashboards (FOUND-202) (#79)


## [0.23.0] - 2026-12-29

### Features
- **timer:** show active timer in tab title and page header (FOUND-160) (#77)
- **tags:** allow exact hex colors on tag create and edit (FOUND-167) (#76)
- **merge:** restrict account merge to admins (FOUND-208) (#74)
- **ui:** make Traggo installable as an app (FOUND-161) (#78)


## [0.22.1] - 2026-12-29

### Bug Fixes
- **ui:** keep merge account select labels readable when empty (FOUND-209) (#75)


## [0.22.0] - 2026-12-28

### Features
- **export:** export time spans as CSV and JSON (FOUND-109) (#73)
- **tags:** allow multiple values for one tag key on a span (FOUND-150) (#72)


### Bug Fixes
- **tags:** use outlined form fields and portal tag suggestions (#69)


## [0.21.0] - 2026-12-28

### Features
- **profiles:** merge an existing account into a profile (FOUND-201) (#71)


## [0.20.1] - 2026-12-28

### Bug Fixes
- **ui:** improve dialog button affordance and theme contrast (#70)


## [0.20.0] - 2026-12-27

### Features
- **profiles:** add profiles, switching and migration (FOUND-191) (#68)


## [0.19.0] - 2026-12-27

### Features
- **quickadd:** custom quick-add tag sets (#65)


### Bug Fixes
- **ui:** improve MaterialDark contrast (#67)


### Documentation
- add manual end-user test suite and manual-testing skill (#63)


## [0.18.0] - 2026-12-27

### Features
- **tags:** delete tag from in-place value editor (#64)


## [0.17.0] - 2026-12-27

### Features
- **tags:** add optional description to tag definitions (#62)


## [0.16.3] - 2026-12-27

### Bug Fixes
- **docker:** run certs stage on build platform for multi-arch builds (#60)
- **release:** embed web UI in GoReleaser builds (#59) (#61)


## [0.16.2] - 2026-12-25

### Bug Fixes
- **ui:** upgrade to React Router v7 (react-router 7.18.x) for Dependabot #410–#413 (#57)
- **ui:** pin @graphql-tools/utils >= 12.0.2 (GHSA-7mx3-vvmw-hjmv, GHSA-c4qx-w738-7hr3) (#58)


## [0.16.1] - 2026-12-25

### Bug Fixes
- **ui:** remove rimraf and bump eslint tooling to clear glob/minimatch alerts (#56)


## [0.16.0] - 2026-12-25

### Features
- **ui:** edit tag values in place (#54)
- **ui:** add quick-add tag sets to the daily page (#55)


### Documentation
- document the GraphQL API (#53)


### Build
- **deps:** bump the npm_and_yarn group across 1 directory with 7 updates (#49)


## [0.15.0] - 2026-12-25

### Features
- **ui:** redirect to login on session expiry and refetch settings after re-login (#50)


## [0.14.0] - 2026-12-25

### Features
- optional OIDC login (port traggo/server#265) (#52)
- show daily and weekly totals in timesheet list (#51)


## [0.13.0] - 2026-12-25

### Features
- **ui:** one-click Continue on timesheet entries (#45)


## [0.12.0] - 2026-12-25

### Features
- add dashboard duration format setting (Hours/Days) (#44)


## [0.11.2] - 2026-12-25

### Bug Fixes
- **ui:** clear client data on logout so users can't see another user's data (#41)


### Documentation
- fix stale module-path references in architecture.md (#33)
- refresh architecture and ADRs to current master (#34)


### Build
- **deps:** bump the npm_and_yarn group across 1 directory with 3 updates (#36)


## [0.11.1] - 2026-12-24

### Bug Fixes
- FOUND-87 — port upstream #210, fix dashboard static range date entry
- FOUND-124 — fix fresh Postgres/MySQL startup and MySQL tag queries (#32)


### Documentation
- add CLAUDE.md, Claude settings, process docs and templates (#23)
- add operational runbook (#19)


### Build
- fix clean-clone build, make build/ci, dev image and gitignore (#25)


## [0.11.0] - 2026-12-24

### Features
- add /healthz, SIGTERM graceful shutdown and HTTP server timeouts (#17)


### Documentation
- update dependency inventory and MySQL server floor


### Deps
- bump Go dependencies (gorm v1 held)


## [0.10.0] - 2026-12-24

### Features
- logout mutation that revokes device and clears cookie
- throttle failed logins per username


### Documentation
- remove model names from AI disclosure (#27)
- move user and dev docs from traggo.net into the repo (#28)


### Testing
- **model:** cover string/[]byte input for custom Scan types


### Auth
- option to force Secure session cookie
- reject expired devices at authentication time
- store device tokens as SHA-256 hashes


### Docker
- bump Dockerfile.dev Go base to 1.27 to match go.mod/CI


### Ui
- ignore engines on install (apollo CLI's @apollo/federation pins node <17)
- use default moment import in DateTimeSelector for Vite ESM interop
- fix native DateTimeSelector moment call


## [0.9.0] - 2026-12-24

### Features
- fix stacked bar chart tag sorting


