# Common tasks. `make` with no target builds ./bin/telesync.
#
#   make            build the admin panel, then build
#                   ./bin/telesync (the binary carries both: GET /admin and
#                   GET /docs)
#   make run        build, then start the daemon in the foreground
#   make admin      build, then create or reset an administrator (asks for it)
#   make check      gofmt + vet + Go and panel-version tests + panel typecheck
#                   and content tests + build, what
#                   AGENTS.md requires (starts no service, network or container)
#   make verify     everything CI runs, in CI's order: the checks above plus the
#                   race tests and a Docker image build (built, never run or
#                   pushed; needs a running Docker engine)
#   make panel      build the panel only and fold it into internal/panel/files
#                   (needs node and the web/ workspace's node_modules)
#   make web-install
#                   install the frontend's dependencies from package-lock.json
#   make web-typecheck
#                   TypeScript check of web/ (needs node_modules; run this
#                   first after adding or changing a dependency)
#   make web-test   the panel's own tests (content parser)
#   make docker     build the image locally: docker build -t telesync:local .
#                   (validates the multi-stage Dockerfile; CI pushes the same
#                   Dockerfile's image to ghcr.io itself)
#   make version VERSION_ARG='v1.0.2 --no-tag'
#                   write 1.0.2 into the panel's package.json without a tag
#   make version v1.0.2
#                   write the version and create tag v1.0.2 at HEAD
#   make clean      remove ./bin and the panel's build output
#
# The version is whatever web/apps/web/package.json holds: the panel imports the
# file, and the Makefile links it into the executable. The version script can
# fall back to the nearest git tag when the file holds no version. See
# web/scripts/version.mjs.

BINARY  := bin/telesync
PKG     := ./cmd/telesync
GOFLAGS :=
GO      ?= go
APP_VERSION := $(shell node web/scripts/version.mjs 2>/dev/null)
APP_REVISION := $(shell git rev-parse --short HEAD 2>/dev/null)
VERSION_LDFLAGS := -X main.buildVersion=$(if $(APP_VERSION),$(APP_VERSION),development) -X main.buildRevision=$(if $(APP_REVISION),$(APP_REVISION),unknown)

.PHONY: all build release run admin check verify fmt vet test test-race cover panel version test-panel web-install web-typecheck web-test docker clean help

all: build

# Every prerequisite is PHONY, so the panel that imports the version is built
# before the binary. OpenAPI is embedded directly from docs/openapi.yaml.
build: panel
	@mkdir -p $(dir $(BINARY))
	$(GO) build $(GOFLAGS) -ldflags="$(VERSION_LDFLAGS)" -o $(BINARY) $(PKG)
	@echo "built $(BINARY)"

# `make version v1.0.2` writes 1.0.2 and creates tag v1.0.2 at HEAD;
# `VERSION_ARG='v1.0.2 --no-tag'` writes only. Without a version it prints the
# package version (or, failing that, the git tag).
VERSION_ARG = $(filter-out version,$(MAKECMDGOALS))
version:
	@node web/scripts/version.mjs $(VERSION_ARG)

# The panel is built by the web/ workspace and copied into the tree the Go
# compiler embeds.
panel:
	@if command -v node >/dev/null 2>&1 && [ -d web/node_modules ]; then \
		node web/scripts/build-panel.mjs; \
	elif [ -f internal/panel/files/index.html ]; then \
		echo "panel: keeping the panel embedded in this tree (node or web/node_modules missing)"; \
	else \
		echo "panel: needs node and web/node_modules; run \`cd web && npm install\` once" >&2; \
		exit 1; \
	fi

release: panel
	@mkdir -p $(dir $(BINARY))
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags="-s -w $(VERSION_LDFLAGS)" -o $(BINARY) $(PKG)
	@echo "built $(BINARY)"

run: build
	./$(BINARY) daemon

admin: build
	./$(BINARY) admin

check: fmt vet test test-panel web-typecheck web-test build

fmt:
	@out=$$(gofmt -l . | grep -v '^bin/'); \
	if [ -n "$$out" ]; then echo "gofmt needs to run on:"; echo "$$out"; exit 1; fi
	@echo "gofmt: clean"

vet:
	$(GO) vet ./...

test:
	$(GO) test ./... -count=1

# The panel's build tooling (the version the build stamps).
test-panel:
	node --test web/scripts/version.test.mjs

web-install:
	@cd web && npm ci --no-audit --no-fund

# Needs the workspace's node_modules (run `make web-install` after changing a
# dependency; the lockfile already pins the tree).
web-typecheck:
	@cd web && npm run typecheck

web-test:
	@cd web/apps/web && npm test

# Builds the multi-stage image locally, never runs one and never pushes one.
# CI's workflow is the same check in automation.
docker:
	docker build -t telesync:local .

# verify runs every check the CI workflow runs, in CI's order: the Go checks
# include the race tests, and the image is built but not run or pushed.
verify: fmt vet test test-race test-panel web-typecheck web-test docker

test-race:
	$(GO) test -race ./internal/auth ./internal/channelstore ./internal/runtime -count=1

cover:
	$(GO) test ./... -coverprofile=coverage.out -count=1
	$(GO) tool cover -func=coverage.out | tail -1

clean:
	rm -rf bin coverage.out web/apps/web/build

help:
	@sed -n '2,31p' Makefile | sed 's/^# \{0,1\}//'

# `make version v1.0.2` names an argument, not a target; without this, make
# would refuse it before the recipe runs.
%:
	@:
