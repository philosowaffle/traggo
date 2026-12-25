# Changelog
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


