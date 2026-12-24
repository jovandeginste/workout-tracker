GIT_REF ?= $(shell git symbolic-ref HEAD)
GIT_REF_NAME ?= $(shell git branch --show-current)
GIT_REF_TYPE ?= branch
GIT_COMMIT ?= $(shell git rev-parse HEAD)
BUILD_TIME ?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
WT_OUTPUT_FILE ?= tmp/workout-tracker
WT_DEBUG_OUTPUT_FILE ?= tmp/wt-debug
LD_FLAGS = -X 'main.buildTime=$(BUILD_TIME)' -X 'main.gitCommit=$(GIT_COMMIT)' -X 'main.gitRef=$(GIT_REF)' -X 'main.gitRefName=$(GIT_REF_NAME)' -X 'main.gitRefType=$(GIT_REF_TYPE)'
DOCKER_BUILD_ARGS = --build-arg BUILD_TIME="$(BUILD_TIME)" --build-arg GIT_COMMIT="$(GIT_COMMIT)" --build-arg GIT_REF="$(GIT_REF)" --build-arg GIT_REF_NAME="$(GIT_REF_NAME)" --build-arg GIT_REF_TYPE="$(GIT_REF_TYPE)"

THEME_SCREENSHOT_WIDTH ?= 1200
THEME_SCREENSHOT_HEIGHT ?= 900
TEMPL_PROXY_PORT = 8090
TEMPL_APP_PORT = 8080

# Go tools are pinned in ./tools and built into ./bin by `make tools`.
TEMPL ?= ./bin/templ
AIR ?= ./bin/air
SWAG ?= ./bin/swag
GIT_SEMVER ?= ./bin/git-semver
GOLANGCI_LINT ?= ./bin/golangci-lint
TOOL_BINARIES = $(TEMPL) $(AIR) $(SWAG) $(GIT_SEMVER) $(GOLANGCI_LINT)

TEMPL_COMMAND ?= $(TEMPL)

# Run the tests in UTC so date/time formatting is reproducible.
GO_TEST = TZ=UTC go test -short -count 1 -mod vendor -covermode=atomic

BRANCH_NAME_DEPS ?= update-deps

.PHONY: all clean test build screenshots meta install-deps reset-testdata tools lint swagger swagger-generate

all: clean install-deps test build

release-patch release-minor release-major: $(GIT_SEMVER)
	$(MAKE) release VERSION=$(shell $(GIT_SEMVER) -target $(subst release-,,$@))

release:
	git tag -s -a $(VERSION) -m "Release $(VERSION)"
	@echo "Now run:"
	@echo "- git push --tags"
	@echo "- gh release create --generate-notes $(VERSION)"

install-deps:
	cd frontend && npm install

tools: $(TOOL_BINARIES)

$(TOOL_BINARIES): tools/go.mod tools/go.sum
	mkdir -p ./bin
	go -C tools build -o ../bin/$(notdir $@) $(TOOL_PACKAGE)

./bin/templ: TOOL_PACKAGE = github.com/a-h/templ/cmd/templ
./bin/air: TOOL_PACKAGE = github.com/air-verse/air
./bin/swag: TOOL_PACKAGE = github.com/swaggo/swag/cmd/swag
./bin/git-semver: TOOL_PACKAGE = github.com/mdomke/git-semver/v6
./bin/golangci-lint: TOOL_PACKAGE = github.com/golangci/golangci-lint/v2/cmd/golangci-lint

clean:
	rm -fv ./assets/output.css ./workout-tracker
	rm -rf ./tmp/ ./node_modules/ ./assets/dist/

watch/templ: $(TEMPL)
	$(TEMPL_COMMAND) generate --watch \
			--include-version=false \
			--open-browser=false \
			--proxy="http://localhost:$(TEMPL_APP_PORT)" \
			--proxyport="$(TEMPL_PROXY_PORT)" \
			--proxybind="0.0.0.0"

watch/server: $(AIR)
	$(AIR) \
			--build.full_bin           "APP_ENV=development WT_COMPRESS=0 $(WT_OUTPUT_FILE)" \
			--build.cmd                "make build-server notify-proxy" \
			--build.delay              1000 \
			--build.exclude_dir        "assets,docs,testdata,tmp,vendor" \
			--build.exclude_regex      "_test.go" \
			--build.exclude_unchanged  false \
			--build.include_ext        "go,html,json,yaml" \
			--build.stop_on_error      true \
			--screen.clear_on_rebuild  false

watch/tailwind:
	cd frontend && npm run watch:tw

notify-proxy: $(TEMPL)
	$(TEMPL_COMMAND) generate \
			--include-version=false \
			--notify-proxy --proxyport=$(TEMPL_PROXY_PORT)

dev-backend:
	$(MAKE) watch/templ &
	$(MAKE) watch/server

dev:
	echo "DEPRECATED: Use 'make dev-docker' instead"
	$(MAKE) watch/templ &
	$(MAKE) watch/server &
	$(MAKE) watch/tailwind &
	sleep infinity

dev-docker: dev-docker-postgres

dev-docker-postgres: go-vendor
	docker compose \
			--project-directory ./docker/ \
			--profile dev-postgres \
			up --build

dev-docker-sqlite: go-vendor
	docker compose \
			--project-directory ./docker/ \
			--profile dev-sqlite \
			up --build

dev-docker-clean:
	docker compose --project-directory ./docker/ \
			--profile dev-sqlite \
			--profile dev-postgres \
			down --remove-orphans --volumes

reset-testdata: build-server
	./scripts/reset-testdata.sh --no-build

build: build-frontend build-templates build-server build-docker screenshots
meta: swagger screenshots changelog

build-cli:
	go build -ldflags "$(LD_FLAGS)" -o $(WT_DEBUG_OUTPUT_FILE) ./cmd/wt-debug/

build-server:
	go build -ldflags "$(LD_FLAGS)" -o $(WT_OUTPUT_FILE) ./cmd/workout-tracker/

build-docker:
	docker build --tag workout-tracker --pull $(DOCKER_BUILD_ARGS) --file ./docker/Dockerfile .

swagger-generate: $(SWAG)
	$(SWAG) init \
			--parseDependency \
			--dir ./pkg/app/,./pkg/database/,./vendor/gorm.io/gorm/,./vendor/github.com/codingsince1985/geo-golang/ \
			--generalInfo api_handlers.go \
			--output ./swagger

swagger: swagger-generate
	git commit swagger/ -m "Update swagger" -m "changelog: ignore" || echo "No changes to commit"

build-frontend: install-deps
	cd frontend && npm run build

build-templates: $(TEMPL)
	$(TEMPL_COMMAND) generate \
			--include-version=false

test-packages:
	$(GO_TEST) ./pkg/...

test-templates:
	$(GO_TEST) ./views/...

test-commands:
	$(GO_TEST) ./cmd/...

verify-templates: $(TEMPL)
	$(TEMPL_COMMAND) fmt --fail -v .

format-templates: $(TEMPL)
	$(TEMPL_COMMAND) fmt -v .

serve:
	$(WT_OUTPUT_FILE)

test: test-go test-assets test-js

test-assets:
	prettier --check .

test-js:
	cd frontend && npm test

test-go: test-commands test-templates test-packages lint

lint: $(GOLANGCI_LINT)
	$(GOLANGCI_LINT) run --allow-parallel-runners

screenshots: generate-screenshots screenshots-theme screenshots-responsive screenshots-i18n track-gif

define run_with_server
	export WT_BIND=[::]:8180 WT_DSN=./tmp/screenshots.db; \
			$(WT_OUTPUT_FILE) & \
			export SERVER_PID=$$!; \
			sleep 3; \
			$(1); \
			kill $${SERVER_PID}
endef

# The screenshots expect tmp/screenshots.db. Create it from the test data with:
#   WT_DB=./tmp/screenshots.db ./scripts/reset-testdata.sh --yes
generate-screenshots: build-server
	$(call run_with_server,K6_BROWSER_ARGS="force-dark-mode" k6 run screenshots.js)

generate-track-frames: build-server
	mkdir -p tmp/
	$(call run_with_server,K6_BROWSER_ARGS="force-dark-mode" k6 run track.js)

track-gif: generate-track-frames
	magick convert -delay 50 -loop 0 tmp/track-frame-*.png docs/screenshots/track.gif
	rm tmp/track-frame-*.png

screenshots-i18n:
	magick convert -delay 400 docs/screenshots/profile-*.png docs/screenshots/profile.gif

define theme_screenshot
	convert $(1) \
			-resize $(4)x$(5)^ \
			-gravity center \
			-extent $(4)x$(5) \
			tmp/dark_resized.jpg
	convert $(2) \
			-resize $(4)x$(5)^ \
			-gravity center \
			-extent $(4)x$(5) \
			tmp/light_resized.jpg
	convert -size $(4)x$(5) \
			xc:white -draw "polygon 0,0 $(4),0 $(4),$(5)" -alpha off \
			tmp/mask.png
	convert tmp/dark_resized.jpg tmp/light_resized.jpg tmp/mask.png \
			-composite $(3)
	rm -f tmp/dark_resized.jpg tmp/light_resized.jpg tmp/mask.png
endef

screenshots-theme:
	mkdir -p tmp/
	$(call theme_screenshot,docs/screenshots/single_workout-dark.png,docs/screenshots/single_workout-light.png,docs/screenshots/single_workout-theme.jpg,$(THEME_SCREENSHOT_WIDTH),$(THEME_SCREENSHOT_HEIGHT))
	$(call theme_screenshot,docs/screenshots/heatmap.png,docs/screenshots/heatmap-light.png,docs/screenshots/heatmap-theme.jpg,1600,900)
	$(call theme_screenshot,docs/screenshots/statistics.png,docs/screenshots/statistics-light.png,docs/screenshots/statistics-theme.jpg,1600,1354)

screenshots-responsive:
	montage \
			-font Liberation-Sans \
			-density 300 \
			-tile 3x0 \
			-geometry +5+5 \
			-background none \
			docs/screenshots/dashboard-responsive.png docs/screenshots/single_workout-responsive.png docs/screenshots/statistics-responsive.png docs/screenshots/responsive.png

go-vendor:
	go mod vendor

go-cover:
	go test -short -count 1 -mod vendor -covermode=atomic -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out
	rm -vf coverage.out

update-deps:
	# Check no changes
	@if [[ "$$(git status --porcelain | wc -l)" -gt 0 ]]; then echo "There are changes; please commit or stash them first"; exit 1; fi
	# Check if branch exists locally or remotely
	@if git show-ref --verify --quiet refs/heads/$(BRANCH_NAME_DEPS); then echo "Branch $(BRANCH_NAME_DEPS) already exists locally. Aborting."; exit 1; fi
	@if git ls-remote --exit-code --heads origin $(BRANCH_NAME_DEPS); then echo "Branch $(BRANCH_NAME_DEPS) already exists remotely. Aborting."; exit 1; fi
	git switch --create $(BRANCH_NAME_DEPS)
	cd frontend && npm update
	go get -u -t ./...
	go mod tidy
	go mod vendor
	go -C tools get -u tool
	go -C tools mod tidy
	git add .
	git commit -m "build(deps): Update Go and frontend dependencies"
	git push origin $(BRANCH_NAME_DEPS)

changelog:
	git cliff -o CHANGELOG.md
	prettier --write CHANGELOG.md
	git commit CHANGELOG.md -m "Update changelog" -m "changelog: ignore"
