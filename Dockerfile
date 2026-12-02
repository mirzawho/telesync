# syntax=docker/dockerfile:1

# The admin panel, built by the web/ workspace and copied into the tree the Go
# compiler embeds. The panel build ends by rendering its one page through a
# preview server; build-panel.mjs writes that page from the build's manifest
# when no listener can be opened, so the step needs no port either way.
#
# The version is the git tag, handed in by the caller (the release workflow
# names it): a build context carries no .git, so git cannot answer here. It is
# written into the panel's package.json, which the panel imports. No tag is no
# version, not a guess.
FROM node:24-bookworm AS panel

ARG VERSION=""
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
COPY web/apps/web/package.json apps/web/
COPY web/packages/ui/package.json packages/ui/
RUN --mount=type=cache,target=/root/.npm \
    npm ci --no-audit --no-fund
COPY web/ ./
WORKDIR /src
RUN [ -z "$VERSION" ] || node web/scripts/version.mjs --stamp "$VERSION" \
 && node web/scripts/build-panel.mjs

# Go 1.27 matches the go directive in go.mod (go 1.27.3).
FROM golang:1.27-bookworm AS build

WORKDIR /src

ARG VERSION=""
ARG REVISION=unknown

# Dependencies first so layer caching works across source-only changes.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

# The source, then the panel the previous stage built, so `go build` folds the
# current panel into the binary.
COPY . .
# The context can contain an older embedded panel. The panel stage is built
# independently of Go sources, so replace that tree rather than overlaying it.
RUN rm -rf internal/panel/files
COPY --from=panel /src/internal/panel/files ./internal/panel/files

ARG BUILD_GOGC=30
ARG BUILD_GOMAXPROCS=2
ARG BUILD_PARALLELISM=1

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    if [ -n "$VERSION" ]; then BUILD_VERSION="$VERSION"; else BUILD_VERSION=development; fi \
    && \
    CGO_ENABLED=0 \
    GOOS=linux \
    GOGC=${BUILD_GOGC} \
    GOMAXPROCS=${BUILD_GOMAXPROCS} \
    go build \
        -p ${BUILD_PARALLELISM} \
        -trimpath \
        -ldflags="-s -w -X main.buildVersion=${BUILD_VERSION} -X main.buildRevision=${REVISION}" \
        -o /out/telesync ./cmd/telesync
RUN mkdir -p /out/data

# Minimal runtime. distroless static has no shell, no package manager and a
# non-root user (65532) by default.
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /out/telesync /usr/local/bin/telesync
COPY docs/telesync.empty.json /etc/telesync/telesync.json
COPY --from=build --chown=65532:65532 /out/data /data

# The daemon spawns `telesync worker` processes; both come from the same binary.
# The bootstrap configuration is image-provided; runtime state stays in /data.
VOLUME ["/data"]

USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/telesync"]
CMD ["daemon"]
