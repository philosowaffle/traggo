# Changelog
## [Unreleased]

### Features
- add /healthz, SIGTERM graceful shutdown and HTTP server timeouts (#17)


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


