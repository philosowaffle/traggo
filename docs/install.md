# Install

> Images and binaries are published for fork releases (`v0.9.0` through `v0.11.1` at the time of writing). You can also build from source with [Dev setup](./dev-setup.md).

## Docker

```bash
docker run -p 3030:3030 -v ./traggodata:/opt/traggo/data ghcr.io/philosowaffle/traggo:latest
```

Images are published to `ghcr.io/philosowaffle/traggo` with the tags `latest`, `<version>` (without a leading `v`), and per-architecture variants `amd64-`, `arm64-`, and `armv7-` for both.

The image is based on `scratch` and runs with `/opt/traggo` as its working directory, so the default SQLite database is `/opt/traggo/data/traggo.db`. Mount `/opt/traggo/data` to keep your data. Configure the container with `-e TRAGGO_...` environment variables; see [Configuration](./configuration.md).

### Docker Compose

```yaml
services:
  traggo:
    image: ghcr.io/philosowaffle/traggo:latest
    ports:
      - "3030:3030"
    volumes:
      - ./traggodata:/opt/traggo/data
    environment:
      TRAGGO_DEFAULT_USER_NAME: admin
      TRAGGO_DEFAULT_USER_PASS: admin
    restart: unless-stopped
```

The repository's `docker-compose.yml` builds the development image locally and is not the install path.

## Binaries

Download release archives from [GitHub Releases](https://github.com/philosowaffle/traggo/releases). Archive names follow `traggo_<version>_<os>_<arch>` and use `.tar.gz` (`.zip` on Windows). The release targets are `linux_amd64`, `linux_arm64`, `linux_armv7`, and `windows_amd64`.

Each archive contains the `traggo` binary (`traggo.exe` on Windows), `LICENSE`, `README.md`, and `.env.sample`.

To run a release binary:

1. Extract the archive.
2. Optionally copy `.env.sample` to `.env` in the same directory as the binary.
3. Run `./traggo` (`traggo.exe` on Windows).

Release binaries are built in production mode, so they read `.env` from the **binary's directory**. The default database path `data/traggo.db` is relative to the **current working directory**; either change into the install directory or set an absolute `TRAGGO_DATABASE_CONNECTION`.

Example systemd unit:

```ini
[Unit]
Description=Traggo

[Service]
WorkingDirectory=/opt/traggo
ExecStart=/opt/traggo/traggo
Restart=on-failure

[Install]
WantedBy=multi-user.target
```

## First login

Open `http://localhost:3030` and log in with `admin` / `admin`.

Change the password right away under **Admin → Users** (`/admin/users`): edit the admin user, enter a new password, and save.

The initial credentials come from `TRAGGO_DEFAULT_USER_NAME` and `TRAGGO_DEFAULT_USER_PASS`. They are used only when the users table is empty, so changing these variables later does not change an existing user.

## Install as an app

Traggo can be installed as a standalone app from a supported browser. Installation requires
HTTPS, except on `localhost` (which browsers treat as a secure context).

- **Desktop Chrome / Edge:** open Traggo and use the install button in the address bar. The
  app then opens in its own window.
- **Android Chrome:** open the browser menu and choose **Install app** (or **Add to Home
  screen**). The launcher icon uses the maskable variant and the app opens without the
  browser bar.
- **iOS Safari:** tap **Share → Add to Home Screen**. The home-screen icon uses
  `apple-touch-icon.png` and the app opens standalone.

### Sub-path deployments

Traggo can be served under a reverse-proxy sub-path (for example `/traggo/`) when the proxy
**strips the prefix** before forwarding to Traggo. The manifest, icons, and app links are
relative, so install and launch work under the prefix. Example nginx configuration:

```nginx
location /traggo/ {
    proxy_pass http://traggo:3030/;
}
```

Traggo does not have a base-path setting of its own; the proxy must remove the prefix. OIDC
login under a sub-path is a separate known limitation (`ui/src/login/oidc.ts` requests
`/auth/oidc/info` from the site root).

## Next steps

- [Configuration](./configuration.md)
- [Terminology](./terminology.md)

---
_Traggo was created by [Jannis Mattheis](https://github.com/jmattheis) as [traggo/server](https://github.com/traggo/server). This page was written for the fork from the current code and is licensed under the [GPL-3.0](../LICENSE)._
