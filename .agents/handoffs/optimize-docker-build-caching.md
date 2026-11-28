---
task_id: optimize-docker-build-caching
title: Reduce Docker Go build memory and preserve build caches
status: VERIFYING
created: 2026-11-27
updated: 2026-11-27
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-27)
---

# Reduce Docker Go build memory and preserve build caches

## A. Metadata

See frontmatter. User explicitly approved this handoff on 2026-11-27.

## B. Requirements

### Problem

`docker compose up --build` can have the Go compiler killed while compiling
`github.com/gotd/td/tg` because the current Dockerfile leaves Go compiler GC and
parallelism at defaults. Source changes also invalidate the frontend stage
because it copies the entire repository before building the panel.

### Desired behavior

- Bound Go build memory pressure with configurable defaults `GOGC=30`,
  `GOMAXPROCS=2`, and `go build -p 1`.
- Persist Go module and build caches using BuildKit cache mounts for
  `/go/pkg/mod` and `/root/.cache/go-build`.
- Preserve npm dependency caching and avoid rebuilding the panel for Go-only
  source changes; keep frontend output embedded in the binary.
- Mount the required host config as a bind file without Compose's implicit
  missing-path directory creation.
- Keep `docker compose up --build`, multi-stage architecture, Go 1.27,
  Node 24, distroless non-root runtime, version stamping, and host-platform
  architecture behavior.

### Acceptance criteria

- [x] `docker compose up --build` builds the image with the existing invocation.
- [x] Go resource values are overridable as build args, with requested defaults.
- [x] Module download and Go compilation share persistent BuildKit cache mounts.
- [x] A Go-only source change does not invalidate npm install or panel build, and
  Go's compiler cache avoids recompiling unchanged dependency packages.
- [x] Runtime image remains distroless/non-root and the panel/version remain
  embedded/stamped as before.
- [x] Compose no longer silently creates a directory when `telesync.json` is
  absent; local config setup remains explicit.
- [x] Validate an ARM64 Docker build and a subsequent source-only rebuild; report
  resource limits honestly if a specific memory-constrained system remains
  unable to compile the large `gotd` package.

### Out of scope

- Go application/runtime behavior, dependency versions, frontend dependencies,
  daemon resource limits, and unrelated dirty-tree work.
- Claiming `-p 1` alone guarantees success: the compiler's individual
  `gotd/td/tg` process can still have a high peak. Lower `GOGC` and
  `GOMAXPROCS` also reduce (but do not strictly cap) memory.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `Dockerfile` | Node 24 panel stage, Go 1.27 build stage, distroless non-root runtime. |
| `compose.yaml` | `VERSION` is currently the only Docker build argument. |
| `.dockerignore` | Excludes host `node_modules`, generated output, and local secrets; retains lockfiles. |
| `web/scripts/build-panel.mjs` | Builds frontend and mirrors generated client files into `internal/panel/files`. |
| `web/scripts/version.mjs` | `--stamp` writes the explicit release version into the frontend package. |
| `web/package-lock.json` | npm dependency lockfile; already modified in the current worktree and must be preserved. |
| `web/scripts/docker-build.test.mjs` | New static contract tests for resource settings, cache mounts, stage ordering, Compose args, and runtime invariants. |
| `.agents/memory/STATE.md`, `.agents/memory/LOG.md` | Project status and preparation record. Both were already modified; changes here are appended/preserved. |

### Symbols and contracts

- `build-panel.mjs` writes `apps/web/build/client` into `/src/internal/panel/files` using a mirror. It creates the destination as needed.
- `version.mjs --stamp "$VERSION"` writes the supplied version; no git metadata is present in the build context.
- Go builds `./cmd/telesync` with `CGO_ENABLED=0`, `GOOS=linux`, `-trimpath`,
  and stripped ldflags.

### Dependencies and call paths

- `web/package*.json` and workspace manifests → `npm ci` → `web/` copy →
  optional version stamp → panel build/mirror → Go stage copies embedded files
  → Go binary embeds the panel.
- `go.mod`/`go.sum` → `go mod download` → source copy → `go build`; BuildKit
  mounts should persist module downloads and Go compilation cache between builds.

### Graphify findings

- `graph_stats` reports 12,408 nodes / 57,031 edges / 32 communities.
- Graphify locates the Compose build in `compose.yaml` and the frontend embed
  flow in `web/scripts/build-panel.mjs`; source reads confirm the stage ordering
  and mirror behavior. Graph artifacts were preserved.

### Constraints that apply

- Prepare workflow: do not edit production/build configuration until the user
  explicitly approves this named handoff.
- Preserve all unrelated user changes and generated panel assets.
- Keep the current Go, Node, distroless, version-stamping, embedded-panel and
  host architecture behavior.
- Docker-specific verification is not complete merely because Compose config
  validates.

### Unknowns / risks

- Docker Engine 29.9.3 / BuildKit v0.34.2 are available. Native ARM64 and the
  source-only cache-probe build both passed. An explicit AMD64 target build is
  unverified because pulling its platform image layer failed with an upstream
  registry EOF, not a compile error.
- The user's `docker compose up --build` output showed that the absent host
  `telesync.json` had been created as a directory by short bind syntax; the app
  then correctly reported `read ... is a directory`. The repository's Docker
  quick start requires copying `docs/telesync.example.json` and editing it.
- `GOGC=30` causes earlier collection and can reduce Go heap growth at a CPU
  cost; `GOMAXPROCS=2` and `-p 1` constrain parallel runtime/package work.
  They do not establish a hard memory ceiling for a single compiler process.
- Cache mounts are builder-local and may be cold after pruning or on a different
  BuildKit builder. Verify cache reuse with two builds on the same builder.
- Keep `VERSION` scoped to the panel stage so stamping remains effective while
  its cache is independent of Go source changes.

## D. Implementation plan

1. **`Dockerfile`** — keep Node 24 dependency manifests ahead of source; mount
   `/root/.npm` during `npm ci`; build the panel from `web/` only, without
   `COPY . .` in the panel stage, while retaining version stamping and mirror
   output. Keep the generated output available to the Go stage.
2. **`Dockerfile`** — in Go stage, mount `/go/pkg/mod` for `go mod download`;
   declare configurable defaults `BUILD_GOGC=30`, `BUILD_GOMAXPROCS=2`,
   `BUILD_PARALLELISM=1`; mount module and build caches for `go build`; pass the
   three settings to the Go process and `-p` flag. Preserve `GOOS`, CGO,
   trimpath, ldflags, package target, stage layout, and final image.
3. **`compose.yaml`** — forward the three resource args with matching defaults,
   retaining the existing `VERSION` arg and unchanged Compose invocation. Use
   long bind syntax with `create_host_path: false` for the required config file,
   so a missing config cannot silently become a directory.
4. **`.dockerignore`** — adjust only if tests/build reveal a needed context
   correction; retain lockfiles and existing exclusions.
5. **Verification** — run the new Node contract tests, `docker compose config`,
   `docker compose build --progress=plain`, then repeat after a harmless
   Go-source-only change in a temporary worktree/copy (do not edit or revert
   existing user source). Check that the panel stage is cached and the Go cache
   reports reuse; validate the built image architecture/runtime properties where
   possible.

### Must not change

- Go/Node dependency versions or Go application behavior.
- Multi-stage layout, embedded panel, version stamping, `CGO_ENABLED=0`,
  linux target, distroless image, non-root user, or default Compose command.
- Existing dirty files, particularly `web/package-lock.json` and generated
  `internal/panel/files` assets.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `web/scripts/docker-build.test.mjs` | `Go build exposes conservative, configurable memory and parallelism settings` | Require build args and Go settings. | PASS | `node --test web/scripts/docker-build.test.mjs` |
| same | `Go module and compiler caches persist across download and build steps` | Require module/build cache mounts. | PASS | same |
| same | `frontend output is independent of Go source changes and npm uses a cache mount` | Require frontend stage separation and npm cache. | PASS | same |
| same | `Compose forwards overridable Go build resource arguments` | Require Compose ARG forwarding. | PASS | same |
| same | `Compose refuses to create a directory when the required config file is missing` | Require explicit non-creating config bind. | PASS | same |
| same | `Build keeps the existing runtime image, non-root user and build-time stamping` | Guard runtime/stamping invariants. | PASS | same |
| same | `Docker context excludes host dependency trees without excluding lockfiles` | Guard context hygiene. | PASS | same |

## F. Red-phase evidence

- Command: `node --test web/scripts/docker-build.test.mjs`
- Exit code: `1`
- Result: 6 tests; 2 passed, 4 failed.
- Failure excerpts:
  ```
  Go build exposes conservative, configurable memory and parallelism settings
    expected ARG BUILD_GOGC=30
  Go module and compiler caches persist across download and build steps
    expected cache mount for /go/pkg/mod
  frontend output is independent of Go source changes and npm uses a cache mount
    expected panel stage not to COPY . .
  Compose forwards overridable Go build resource arguments
    expected BUILD_GOGC: ${BUILD_GOGC:-30}
  ```
- Why the failures are genuine: the missing values/cache mounts/stage separation
  and Compose arguments are directly asserted user-visible build behavior and
  are absent from the current files. Two invariant tests pass without changing
  assertions.
- Environment/unrelated failures: none for this command.
- Additional check: `docker compose config --quiet` passed. This validates the
  existing Compose file only, not an image build. Docker Engine 29.9.3 is
  available; no optimized image build was run.
- Follow-up Red: the additional config-mount test failed against the short
  bind syntax, as expected; after switching to long bind syntax it passes.

## G. Implementation instructions

Follow `.agents/workflows/implement-handoff.md` only after explicit approval
naming `optimize-docker-build-caching.md`. Preserve the red assertions and run
the two-build cache validation without disturbing existing work.

## H. Validation

- Targeted: `node --test web/scripts/docker-build.test.mjs` (expected Red recorded).
- Compose syntax: `docker compose config --quiet` (passed on current config).
- Config bind guard: the seventh Node contract test requires
  `bind.create_host_path: false` (passed).
- `docker compose build --progress=plain`: passed; compiled the ARM64 image with
  `GOGC=30`, `GOMAXPROCS=2`, `-p 1`. Go download took 114.7s and compilation
  163.6s on the cold build.
- Source-only cache probe: copied the dirty working tree to an isolated
  temporary context, added only a no-op Go package source file, then built with
  the same BuildKit builder. npm install, panel build, and `go mod download`
  were `CACHED`; `go build` reran and completed in 1.9s with its cache mounts.
- `docker image inspect telesync:local`: `linux/arm64`, user
  `nonroot:nonroot`.
- `docker compose config --quiet`, `git diff --check` on changed build files,
  `node --check web/scripts/docker-build.test.mjs`, and the focused Node tests
  passed (7/7).
- Explicit AMD64 target build: failed while downloading the Go base-image layer
  from the configured registry mirror (`unexpected EOF`), before build steps ran.
- User later ran `docker compose up --build`; image build and container creation
  succeeded, but startup failed because the host `telesync.json` path was a
  directory. Long bind syntax now prevents Compose from silently creating that
  directory when absent. The pre-existing empty directory must still be
  replaced locally by a real config file before startup.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Targeted tests passed
- [ ] Regression tests passed
- [ ] Validation complete → status `DONE`

## J. Final notes

The worktree contains extensive unrelated modifications/untracked files. Only
the named Docker files, the new Node test, this handoff, and required memory
log/state entries were changed. The new Node test's regexes were adjusted to
accept valid Dockerfile line continuations after the first Green run; assertions
were not weakened. Preserve all unrelated changes. AMD64 was not validated due
to a registry EOF, and no app startup was tested against a real config.
