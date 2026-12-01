---
task_id: release-v0.0.5
title: Prepare Telesync v0.0.5 for public GitHub release
status: VERIFYING
created: 2026-12-01
updated: 2026-12-01
baseline_commit: e0b70d941e05a9362da36a55bb3b026f9277f7d6
approval: granted (by user, 2026-12-01)
---

# Prepare Telesync v0.0.5 for public GitHub release

## A. Metadata

Approved by the user on 2026-12-01. Implementation is proceeding within the
handoff scope. No release tag has been created and nothing has been published.

## B. Requirements

### Problem

The checked-in release version is `0.0.4`. v0.0.5 release preparation must
update it using the existing Make target, synchronize public documentation,
validate the actual release build and ensure release publication remains under
the owner's control.

### Desired behavior

- The package version source is `0.0.5`; panel and executable metadata report it.
- The CLI provides a no-runtime version command whose output is
  `telesync 0.0.5`.
- Release documentation describes only changes verified in the v0.0.4-to-v0.0.5
  history and current implementation.
- No local changes are lost; no tag, commit, push, upload, or GitHub Release is
  created by preparation.

### Acceptance criteria

- [x] Execute the existing version target in write-only/no-tag mode.
- [x] Update/add changelog and correct README/release instructions.
- [x] Audit tracked files, Git history, ignore rules, and release automation for
  sensitive material and generated artifacts.
- [ ] Complete formatting, Go module checks, vet, tests, frontend checks,
  production and release builds; verify CLI output and avoid production
  services/data.
- [x] No commit, tag, push, artifact upload, or GitHub Release.

### Out of scope

- Rewriting history or force-pushing.
- Adding a new license or dependencies without an explicit decision.
- Publishing a release or release artifacts.
- Mixing the existing dirty database-refactor and UI work into release changes.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `Makefile` | `version` target, regular and stripped release builds, project checks |
| `web/scripts/version.mjs` | Existing version management; accepts `--no-tag`/`--stamp` |
| `web/apps/web/package.json` | Current version source, currently `0.0.4` |
| `web/scripts/version.test.mjs` | Existing Node tests for version stamping and tag behavior |
| `internal/cli/cli.go` | CLI command dispatch and usage; no version command currently |
| `cmd/telesync/main.go` | Constructs the CLI app; currently provides no build version |
| `Dockerfile` | Stamps the panel from the tag but has no explicit CLI version wiring |
| `.github/workflows/ci.yml` | CI and GHCR Docker workflow; tag `v*` pushes image tags |
| `README.md`, `docs/RUNTIME.md`, `docs/MIGRATION-V0.0.5.md` | User-facing product, operation, and migration documentation |
| `.gitignore` | Ignores credentials, sessions, databases, binaries, and local state |

### Symbols and contracts

- `web/scripts/version.mjs:releaseCommand()` — resolves a version argument and
  marks `--no-tag` or `--stamp` as write-only.
- `web/scripts/version.mjs:writeVersion()` — changes only the package version.
- `cli.Deps` — dependency seam for CLI tests; currently has no build version.
- `(*cli.App).Run()` — dispatches commands; unknown commands return usage error
  code 2.

### Dependencies and call paths

- `make version` → `VERSION_ARG` → `node web/scripts/version.mjs ...` →
  `web/apps/web/package.json`; plain `make version vX.Y.Z` also tags HEAD.
- `make build` → `make panel` → embedded panel → Go binary.
- Docker tag workflow → `VERSION` build arg → panel package stamp → Docker image
  push to GHCR. A `v*` tag therefore triggers remote publication.
- CLI invocation → `cli.App.Run`; current commands have no version route.

### Graphify findings

- Graphify reported 12,408 nodes, 57,031 edges, and 32 communities. Queries
  connected version stamping to the panel build, Docker tag workflow, README,
  runtime commands, and CLI dispatch.
- The graph is known stale relative to HEAD/working-tree changes (also noted in
  current memory). Conclusions above were verified against source files.

### Constraints that apply

- Preserve all existing uncommitted changes and local runtime data.
- Do not create a tag: CI's `v*` trigger pushes Docker images to GHCR.
- A source behavior change must follow Prepare → Red → handoff → explicit named
  approval before implementation.
- No production Telegram or WordPress calls.

### Unknowns / risks

- Current working tree contains extensive dirty source changes, untracked
  handoffs/tests/docs and regenerated embedded assets. HEAD `e0b70d9` is one
  commit ahead of `origin/main`; `origin/main` is titled “before v0.0.5 release”.
  The local modifications include a substantial database redesign and other
  unfinished work. Their intended inclusion in the release is unknown.
- A full build may rewrite tracked/untracked embedded panel assets already
  modified in the worktree; it was not run.
- No `CHANGELOG.md`, `LICENSE`, `SECURITY.md`, or `CONTRIBUTING.md` is present
  in the tracked tree. Whether to add a license is an owner decision.
- CI has no GitHub Release or cross-platform binary artifact job. Its `v*`
  Docker path pushes GHCR images, despite README text claiming CI does not
  publish.
- The version target is present and complete. Its script supports no-tag mode,
  but the Make target passes goals as args; the safe invocation to validate is
  `make version VERSION_ARG='v0.0.5 --no-tag'`.
- Current CLI has no version output. Build-version wiring must be decided and
  tested before the binary can truthfully report v0.0.5.
- Secret-pattern searches over tracked source/document extensions found no
  matches for common private-key/API-token/JWT/API-hash forms. `.env` and local
  runtime paths are ignored and untracked. This is a limited heuristic scan,
  not a comprehensive credential scanner; `gitleaks` was not installed.
- Git history contains agent-host checkpoint commit metadata. Review whether
  that metadata and tracked Graphify/Vite artifacts should be removed before
  the repository is made public; do not rewrite history.
- Go module and frontend dependency versions are pinned; CI uses Go from
  `go.mod` and Node 24. No dependency change is proposed.

## D. Implementation plan

1. Implement the CLI version command using the test seam in `internal/cli`; add
   an explicit build-version value in `cmd/telesync` and wire the same package
   version through normal and release Make builds and Docker builds. Keep the
   panel version and CLI version identical. Preserve a clear development value
   when no version is stamped.
2. Extend `internal/cli/version_test.go` and build/version tooling tests for the
   command output, empty/development behavior, and no-tag stamping.
3. Execute
   `make version VERSION_ARG='v0.0.5 --no-tag'` only after confirming the
   release target cannot tag; never run plain `make version v0.0.5`.
4. Add a v0.0.5 changelog entry based on `origin/main`'s changes from v0.0.4
   and verified code. Update README version/CI language and safe installation,
   configuration, CLI, API/webhook, Docker, and release instructions where
   needed. Keep old changelog text intact if an existing changelog appears.
5. Review ignore rules and the complete tracked-file/history audit. Remove or
   ignore only confirmed generated artifacts; do not alter local data or rewrite
   history. Do not decide a license for the owner.
6. Once the working tree has a release baseline that is safe to build, run
   targeted tests, full Go/frontend checks, `make build`, and `make release`;
   verify the binary's version command and document all outcomes.

### Must not change

- Existing unrelated dirty files, local config, `.env`, databases, sessions,
  keys, generated assets not produced by this task, or user data.
- Git history, remotes, tags, or publication state.
- Migration history or unrelated architecture.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/cli/version_test.go` | `TestVersionPrintsBuildVersionWithoutRuntime` | Verify exact CLI version output without config or runtime startup | BLOCKED at compile: `cli.Deps` lacks `Version` | `go test ./internal/cli -run '^TestVersionPrintsBuildVersionWithoutRuntime$' -count=1` |
| `web/scripts/version.test.mjs` | existing `--stamp` tests | Verify version stamping does not create a tag | Not run in this preparation | `node --test web/scripts/version.test.mjs` |

## F. Red-phase evidence

- Command: `go test ./internal/cli -run '^TestVersionPrintsBuildVersionWithoutRuntime$' -count=1`
- Exit code: `1`.
- Failure excerpt:
  ```
  internal/cli/version_test.go:14:3: unknown field Version in struct literal of type cli.Deps
  FAIL github.com/mirza/telesync/internal/cli [build failed]
  ```
- Why this is a genuine Red:
  - The test specifies the required `cli.Deps.Version` contract, invokes the
    version command without runtime dependencies, and asserts exact v0.0.5
    output. The current CLI dependency contract and dispatcher do not implement
    it. Compilation fails because the field required by this contract is
    missing; this missing-API Red is explicitly documented here.
- Environment/unrelated failures: none for the focused command; the package did
  not reach test execution.

## G. Implementation instructions

1. Approval received explicitly naming this handoff; authorization box ticked.
2. Read `AGENTS.md`, the implementation workflow, this handoff, and
   `.agents/skills/tdd-go/SKILL.md`.
3. Before any build that can write generated assets, ask the owner to resolve
   the existing dirty worktree or work from a separately authorized clean
   baseline. Do not stash, reset, clean, checkout, or overwrite their files.
4. Re-run the Red command and compare with §F.
5. Implement §D in order. Never run the tag-creating invocation.
6. Run §H and record only actually executed results.

## H. Validation

- Targeted: `go test ./internal/cli -run '^TestVersionPrintsBuildVersionWithoutRuntime$' -count=1`
- Release/version tooling: `node --test web/scripts/version.test.mjs`
- Static: `gofmt -l .`, `go mod tidy -diff` (or equivalent read-only module check),
  `go vet ./...`, `go test ./...`, `go build ./...`.
- Frontend: `cd web && npm run typecheck`; `cd web/apps/web && npm test`.
- Build: `make build`, `make release`.
- Verify with the built binary's supported version command; no live services or
  production data.
- No remote publication; no tag.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Targeted CLI and release-tooling tests passed
- [ ] Full regression checks passed (existing unrelated worktree failures)
- [ ] Production/release Make builds safely completed
- [ ] Validation complete → status `DONE`

## J. Final notes

Implementation remains `VERIFYING`; release readiness is not claimed.

- `make version VERSION_ARG='v0.0.5 --no-tag'` completed and reported
  `0.0.5` in `web/apps/web/package.json` and the derived `apps/web` lockfile
  workspace. `node web/scripts/version.mjs` also reports `0.0.5`; `git tag
  --list v0.0.5` returned no tag.
- Added `telesync version`, with build metadata wired through `Makefile` and
  Docker builds. A direct static Go build using the release ldflags completed,
  and its binary printed exactly `telesync 0.0.5`. `make -n build` and
  `make -n release` show the expected version flags.
- Passed: focused CLI version tests and `go vet ./internal/cli`; Node version
  tests (20/20); Docker build contract tests (8/8); `go mod tidy -diff`;
  `go build ./...`; example-config JSON validation; scoped `gofmt` and
  `git diff --check`.
- Broader validation is not green on this worktree. `go test ./...` and
  `go vet ./...` fail on existing hardware-network API/test drift, OpenAPI
  contract failures, workflow fixtures requiring names, and a gotd sticker
  readback test. Frontend typecheck and app tests also report unrelated dirty
  channel-information/Stats and panel contract failures. `gofmt -l .` reports
  six pre-existing dirty files outside the release changes. No clean-baseline
  comparison was made.
- Did not run `make build` or `make release`: the worktree already contains
  modified and untracked `internal/panel/files` assets, and these targets
  rebuild/replace embedded panel output. Resolving that baseline requires owner
  direction; no cleanup, stash, reset, or overwrite was attempted.
- Release docs/changelog, `.gitignore`, and removal of the two tracked `.vite`
  dependency metadata files are included in this work. Security checks remain
  heuristic; `gitleaks` is unavailable.
- No tag, commit, push, upload, GitHub Release, or live Telegram/WordPress
  operation occurred. Existing unrelated dirty changes and runtime data were
  preserved.
