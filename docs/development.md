# Development

Build, test and run the project locally.

## Dev Container

### Usage

This project contains a
[pre-built development container](https://containers.dev/guide/prebuild)
`ghcr.io/jovandeginste/workout-tracker-dev-container:latest` (see
`.devcontainer/devcontainer.json`). Inside the container, just run
`make build-server serve`. After building the project when running it, the app
port will be exposed automatically and you can access the app locally on your
machine via http://localhost:8080/.

### Build

For building the dev container locally, the variables `GO_VERSION` and
`NODE_VERSION` must be set. Afterwards, the dev container can be built using the
[Dev Container CLI](https://github.com/devcontainers/cli/) via
`devcontainer build --workspace-folder ./.devcontainer-template/ --image-name ghcr.io/jovandeginste/workout-tracker-dev-container`.
Here's a full example using PowerShell:

```powershell
$env:GO_VERSION="1.24.1"
$env:NODE_VERSION="22"
devcontainer build --workspace-folder ./.devcontainer-template/ --image-name ghcr.io/jovandeginste/workout-tracker-dev-container
```

## Build and run it yourself

- install go
- clone the repository

```bash
go mod vendor
go build -o workout-tracker ./cmd/workout-tracker/
./workout-tracker
```

This does not require npm or Tailwind, since the compiled css is included in the
repository.

## Do some development

You need to install Golang and npm.

Alternatively, if you use [Nix](https://nixos.org/), you can use the provided
flake:

```bash
nix develop
# or with direnv
direnv allow
```

Because I keep forgetting how to build every component, I created a Makefile.

```bash
# Make everything. This is also the default target.
make all # Run tests and build all components

# Install Javascript libraries
make install-deps

# Testing
make test # Runs all the tests
make test-assets test-go # Run tests for the individual components

# Building
make build # Builds all components
make build-frontend # Builds the frontend assets
make build-templates # Builds the templ templates
make build-server # Builds the web server (includes build-templates)
make build-docker # Performs all builds inside Docker containers, creates a Docker image
make swagger # Generates swagger docs
make track-gif # Generates animated track demonstration (docs/screenshots/track.gif)



# Running it
make serve # Runs the compiled binary

# Cleanin' up
make clean # Removes build artifacts

# Development
make dev-docker # Runs the server in a docker compose setup
make dev-docker-sqlite # Runs the server in a docker compose setup with SQLite
make dev-docker-clean # Removes volumes created by the dev-docker targets
make reset-testdata # Replaces data/database.db with known users, profiles and workouts
```

[Back to the README](../README.md)
