<p align="center">
    <a href="https://github.com/traggo/logo">
        <img height="300px" src="https://raw.githubusercontent.com/traggo/logo/master/logo.png" />
    </a>
</p>

<h1 align="center">traggo</h1>
<p align="center"><i>tag-based time tracking</i></p>
<p align="center">A maintained fork of <a href="https://github.com/traggo/server">traggo/server</a>.</p>

<p align="center">
    <a href="https://github.com/philosowaffle/traggo/actions/workflows/build.yml">
        <img alt="Build Status" src="https://github.com/philosowaffle/traggo/actions/workflows/build.yml/badge.svg?branch=master">
    </a>
    <a href="https://github.com/philosowaffle/traggo/pkgs/container/traggo">
        <img alt="GHCR" src="https://img.shields.io/badge/ghcr.io-philosowaffle%2Ftraggo-blue?logo=docker">
    </a>
    <a href="https://github.com/philosowaffle/traggo/releases/latest">
        <img alt="latest release" src="https://img.shields.io/github/v/release/philosowaffle/traggo">
    </a>
    <a href="https://buymeacoffee.com/philosowaffle">
        <img alt="Buy me a coffee" src="https://img.shields.io/badge/buy%20me%20a%20coffee-FFDD00?logo=buymeacoffee&logoColor=black">
    </a>
</p>

Traggo is a tag-based time tracking tool. In Traggo there are no tasks, only [tagged](https://traggo.net/terminology/#tag) [time spans](https://traggo.net/terminology/#timespan).

With [tags](https://traggo.net/terminology/#tag), Traggo tries to be as customizable as possible, f.ex. if you work on different projects you could add a `project`-tag.
If you like to see statistics from the different things you do, you could add a `type`-tag with values like `email`, `programming`, `meeting`. 
You can do it just as you like.

If you want to use Traggo, you need to host it yourself. This way, you have the full control over your data and no third-party
may be able to read it. Have a look at our [Install Guide](https://traggo.net/install/).

## Features

* easy to setup
* time tracking (obviously)
* customizable dashboards with diagrams
* a list and calendar view of the tracked time
* sleek web ui with multiple themes
* simple user management

---

<a href="./.github/traggo_list.png">
    <img width="265" alt="traggo list" src=".github/traggo_list.png">
</a>
<a href=".github/traggo_calendar.png">
    <img width="265" alt="traggo list" src=".github/traggo_calendar.png">
</a>
<a href=".github/traggo_dashboard.png">
    <img width="265" alt="traggo list" src=".github/traggo_dashboard.png">
</a>

## Docker
```bash
docker run -p 3030:3030 -v ./traggodata:/opt/traggo/data ghcr.io/philosowaffle/traggo:latest
```
Per-arch tags (`amd64-`, `arm64-`, `armv7-` with `latest` and the release version) are also available.
Settings are configured through environment variables; see the [traggo.net configuration docs](https://traggo.net/config/).

[Install](https://traggo.net/install/) ᛫
[Configuration](https://traggo.net/config/) ᛫
[Setup Dev Environment](https://traggo.net/dev/setup/)

## Versioning
We use [SemVer](http://semver.org/) for versioning. For the versions available, see the
[tags on this repository](https://github.com/philosowaffle/traggo/tags).

## Support

If Traggo saves you time, you can [buy me a coffee](https://buymeacoffee.com/philosowaffle).

## Credits
This is a community-maintained fork of [traggo/server](https://github.com/traggo/server).
Traggo was created by [Jannis Mattheis (jmattheis)](https://github.com/jmattheis), who maintained it
with help from many [upstream contributors](https://github.com/traggo/server/graphs/contributors).
Thanks to everyone who built and used the original project. Its documentation is still available at
[traggo.net](https://traggo.net).

Like upstream, this project is licensed under the [GPL-3.0](./LICENSE).
