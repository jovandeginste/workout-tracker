[![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/jovandeginste/workout-tracker)](https://github.com/jovandeginste/workout-tracker/blob/master/go.mod)
[![GitHub Release](https://img.shields.io/github/v/release/jovandeginste/workout-tracker)](https://github.com/jovandeginste/workout-tracker/releases/latest)
[![GitHub Downloads (all assets, latest release)](https://img.shields.io/github/downloads/jovandeginste/workout-tracker/latest/total)](https://github.com/jovandeginste/workout-tracker/releases/latest)

[![Go Report Card](https://goreportcard.com/badge/github.com/jovandeginste/workout-tracker)](https://goreportcard.com/report/github.com/jovandeginste/workout-tracker)
[![Libraries.io dependency status for GitHub repo](https://img.shields.io/librariesio/github/jovandeginste/workout-tracker)](https://libraries.io/go/github.com%2Fjovandeginste%2Fworkout-tracker%2Fv2)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Swagger Validator](https://img.shields.io/swagger/valid/3.0?specUrl=https%3A%2F%2Fraw.githubusercontent.com%2Fjovandeginste%2Fworkout-tracker%2Fmaster%2Fswagger%2Fswagger.json)](https://editor.swagger.io/?url=https://raw.githubusercontent.com/jovandeginste/workout-tracker/master/swagger/swagger.json)

[![Translation status](https://hosted.weblate.org/widget/workout-tracker/svg-badge.svg)](https://hosted.weblate.org/engage/workout-tracker/)

[![Chat on Matrix](https://matrix.to/img/matrix-badge.svg)](https://matrix.to/#/#workout-tracker:matrix.org)

> [!NOTE]  
> AI is used as a tool in this project. [Read more](#use-of-ai).

A workout tracking web application for personal use (or family, friends), geared
towards running and other GPX-based activities

Self-hosted, everything included.

Chat with the community
[on Matrix](https://matrix.to/#/#workout-tracker:matrix.org)

## Features

- upload workout records (gpx, tcx or fit files)
  - manually, or automatically via API (eg. Fitotrack)
- keep track of personal daily stats (weight, step count, ...)
  - manually, or via API and sync
- create manual workout records (weight lifting, push-ups, swimming, ...)
- create route segments to keep track of your progress
  - this application will try to detect matches of your workouts
  - detect common stretches in your own workouts and turn them into route
    segments
- keep track of equipment you are using
- check your progress through statistics
- see your "heatmap": where have you been (a lot)?

## Quick start

Run the container and open <http://localhost:8080>:

```bash
docker run -p 8080:8080 -v .:/data ghcr.io/jovandeginste/workout-tracker:latest
```

See [Getting started](docs/getting-started.md) for Docker Compose, PostgreSQL,
persistent data and native binaries.

## Documentation

- [Getting started](docs/getting-started.md) — Docker, Compose and native
  binaries
- [Configuration](docs/configuration.md) — config file, environment variables,
  login text, local accounts
- [LDAP authentication](docs/ldap.md)
- [OpenID Connect](docs/oidc.md) — Authelia, Keycloak, ...
- [Reverse-proxy authentication](docs/reverse-proxy-auth.md) — Authelia +
  Traefik
- [API usage](docs/api.md) — API keys, workouts, daily measurements, imports
- [Development](docs/development.md) — dev container, build and Make targets
- [Screenshots](docs/screenshots.md)
- [Technical details](docs/technical.md) — architecture, technologies,
  compatibility
- [Donating workout files](docs/donating-workouts.md)

Bugs and ideas are tracked in
[the issue tracker](https://github.com/jovandeginste/workout-tracker/issues).

## Screenshots

![](docs/screenshots/dashboard.png)

A quick look at the dashboard. See [Screenshots](docs/screenshots.md) for the
full tour.

## Use of AI

AI is used for debugging, code writing, algorithm design and similar tasks. It
is a tool, not an author.

Every change in this project is either written by a human, or reviewed by a
human before it is merged. No code, documentation or translation ends up here
without a person checking it.
