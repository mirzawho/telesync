---
task_id: compose-empty-bootstrap
title: Let Docker Compose start without a host config or Telegram credentials
status: VERIFYING
created: 2026-11-27
updated: 2026-11-27
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-27)
---

<!-- Status values: DISCOVERING | PLANNING | WRITING_TESTS | AWAITING_APPROVAL |
     APPROVED | IMPLEMENTING | VERIFYING | DONE | BLOCKED
     approval: not_requested | granted (by <who>, <date>) | blocked -->

# Let Docker Compose start without a host config or Telegram credentials

## A. Metadata

See frontmatter. The user selected a no-client bootstrap: the container should
start with its API/daemon available, without a host `telesync.json`, while
Telegram functionality remains unavailable until real client credentials and
authorization are configured. The user explicitly approved implementation by
naming this handoff on 2026-11-27.

## B. Requirements

### Problem

The user runs `docker compose up --build` and the container repeatedly exits
because `/etc/telesync/telesync.json` is a directory. Compose currently bind
mounts `./telesync.json`; that path is not a valid configuration file. The
previous Compose change sets `create_host_path: false`, which prevents silently
creating a directory but still requires a host config and does not meet the
user's requested zero-setup startup.

### Desired behavior

- `docker compose up --build` starts and keeps the daemon running without
  requiring `./telesync.json`, `.env`, or Telegram credentials.
- The image supplies a safe, explicit zero-client config. It invents no
  Telegram app IDs, hashes, phone numbers, sessions, tokens, or credentials.
- `appconfig.Load` accepts an explicit empty `clients` array, but continues to
  validate every configured client as before.
- With no clients, no Telegram workers are created. The API keeps its existing
  loopback default outside Docker; the Docker empty bootstrap listens on the
  container interface and Compose publishes it only on host loopback
  (`127.0.0.1:8080`).
- The empty-client Docker bootstrap may omit JWT because the only published
  host address is loopback. Never allow this exception when clients are
  configured, and do not generate credentials.
- The existing non-root Distroless runtime, persistent `/data` volume, build
  cache behavior, and optional secrets mount remain intact.
- Documentation clearly says that this is a no-Telegram bootstrap and real
  Telegram use requires a separately supplied config and credentials.

### Acceptance criteria

- [x] Focused appconfig tests prove the regular API default remains loopback,
  empty clients load, and only explicit no-client Docker bootstrap opts into a
  container listener; configured clients still require JWT.
- [x] Docker contract test proves Compose does not require a host config file,
  the image contains the bootstrap config, and `.env` is optional.
- [x] `docker compose config --quiet` succeeds when `telesync.json` and `.env`
  are absent (without deleting or modifying any pre-existing host path).
- [x] `docker compose up --build` reaches a running daemon with no Telegram
  workers when those host files and credentials are absent.
- [x] The Docker bootstrap serves its panel at `http://localhost:8080/admin`;
  the published port is not exposed on non-loopback host interfaces.
- [x] Empty-client/no-JWT container listener is accepted, while configured
  clients still require JWT for non-loopback listeners.
- [x] Relevant Go and Node tests pass; final report distinguishes container
  startup from Telegram connectivity (which is not expected or verified).

### Out of scope

- Creating, guessing, or provisioning Telegram developer credentials or
  performing Telegram login.
- Publishing on non-loopback host interfaces, weakening authentication for
  configured clients, or generating credentials.
- Replacing or deleting the user's existing `telesync.json` directory or any
  other host data.
- Redesigning the app's normal interactive first-run starter config.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `compose.yaml` | Currently sets `TELESYNC_CONFIG` to `/etc/telesync/telesync.json`, requires `.env`, and bind-mounts `./telesync.json`. |
| `Dockerfile` | Builds the binary and currently copies no runtime config into the Distroless image. |
| `internal/appconfig/config.go` | `Load` parses and validates config; `build` rejects an empty client list at lines 786–789. |
| `internal/appconfig/config_test.go` | Existing `TestRejectMissingRequiredFields` currently asserts that empty clients fail; new test replaces that expectation for an explicit empty array. |
| `internal/runtime/runtime.go` | `Registry` loops configured clients; `RunDaemon` starts the gateway and passes `EnabledClients()` to the supervisor, so an empty list creates no configured Telegram worker. |
| `web/scripts/docker-build.test.mjs` | Docker/Compose contract tests; currently expects a required host config bind. |
| `README.md` | Docker quick start currently instructs copying `docs/telesync.example.json` before Compose. |
| `docs/CONFIGURATION.md` | Documents the regular binary's first-run starter; retain those semantics, and document the Docker empty bootstrap separately. |
| `.agents/memory/STATE.md`, `.agents/memory/LOG.md` | Required state and work log. |

### Symbols and contracts

- `appconfig.Load(path, lookup)` reads JSON and calls `build`; currently rejects
  zero clients but accepts only fully valid configured clients.
- `runtime.Registry(cfg, build)` invokes the worker factory only for enabled
  configured clients.
- `runtime.RunDaemon` can start its listener and gateway while passing an empty
  enabled-client list to the supervisor.
- `appconfig.CreateIfMissing` and `Starter` implement the existing regular
  first-run experience; do not change them for this Docker-only behavior.

### Dependencies and call paths

- Compose service → image-provided `/etc/telesync/telesync.json` →
  CLI `loadConfigPath` → `appconfig.Load` → `runtime.RunDaemon` →
  gateway/listener plus zero configured workers.
- Compose optional `.env` → runtime environment (when supplied); absence must
  not prevent the no-client bootstrap.

### Graphify findings

- Graph statistics: 12,408 nodes, 57,031 edges, 32 communities (92% extracted,
  8% inferred).
- Targeted queries located `appconfig.Load`/`build`, CLI config resolution,
  `runtime.Registry`, `runtime.RunDaemon`, and their existing tests.
- Verified source relationship: an empty `Config.Clients` means `Registry`
  creates no workers, and `RunDaemon` gives the supervisor an empty client list.
- Graph is available at `graphify-out/graph.json`; baseline commit recorded
  above. The graph response did not expose a separate generation commit.

### Constraints that apply

- Preserve strict validation of non-empty clients, backend isolation, and
  no-secret/no-invented-credential rules.
- Preserve loopback-only API default, non-root Distroless runtime, ARM64/AMD64
  support, and existing Compose build settings.
- Behavior-first TDD: Red tests are written and recorded below. This preparation
  session must stop before production changes.
- Preserve all other dirty/untracked work in the repository.

### Unknowns / risks

- Local Compose CLI is v5.7.1 and accepts `env_file.required: false`, verified
  by config validation in an isolated directory without `.env`.
- The owner chose to keep account login/session features disabled when the
  no-client bootstrap has no account-session encryption key; no key is generated.
- The daemon has been verified running with the image config and no clients.
- Telegram connectivity is intentionally absent in the no-client mode.
- The user's existing host `telesync.json` directory may remain; the new Compose
  path must not read, overwrite, or remove it.
- On 2026-11-28, confirmed that the container had no published ports and was
  listening only on container loopback, explaining host connection refusal.
  The user approved an unauthenticated panel published only on host loopback.
  Compose now publishes `127.0.0.1:8080:8080`; the service listens on
  `0.0.0.0:8080` only under an explicit empty-client `allow_localhost_port`
  configuration.

## D. Implementation plan

1. **`internal/appconfig/config.go`** — remove the unconditional empty-client
   rejection only; continue validating each provided client and all other
   configuration. Do not alter the regular starter config.
2. **`docs/telesync.empty.json`** — provide a minimal empty-client config with
   explicit `allow_localhost_port`, no credentials, and the container listener.
3. **`Dockerfile`** — copy that config into the runtime image at
   `/etc/telesync/telesync.json`, readable by the non-root runtime user. Ensure
   `/data` is owned by UID/GID 65532 so newly initialized named volumes are
   writable by the non-root runtime.
4. **`compose.yaml`** — keep `TELESYNC_CONFIG` pointed at the image config,
   remove the host config bind, make `.env` optional, and publish
   `127.0.0.1:8080:8080` for the local panel.
5. **`internal/appconfig/config.go`, `internal/appconfig/config_test.go`,
   `internal/runtime/runtime.go`, `internal/runtime/strict_test.go`, and
   `web/scripts/docker-build.test.mjs`** — allow a non-loopback listener without
   JWT only with explicit `allow_localhost_port` and no clients; retain
   configured-client and WordPress listener guards; run the recorded Red tests
   to Green;
   retain cases proving malformed configured clients still fail.
6. **`README.md` and `docs/CONFIGURATION.md`** — distinguish one-command,
   zero-client Docker startup from later real Telegram setup; preserve the
   regular CLI's first-run behavior.
7. **`cmd/telesync/runtime.go` and `cmd/telesync/runtime_test.go`** — allow the
   daemon to start with no clients and no session key; log that account
   login/session features are disabled; skip login recovery and persisted
   account Runner restoration. Preserve the missing-key failure when any client
   is configured; ensure account session clearing fails closed.
8. **`internal/gateway/accounts_authz_test.go`** — verify login start returns
   `503 login_not_configured` when the runtime provides no login service.
9. **Validation** — run focused and broader Go tests, Node/Compose checks, build
   and start the container. Leave it running as requested; record that live
   Telegram connectivity was not tested.
10. **`.agents/memory/STATE.md` and `.agents/memory/LOG.md`** — record actual
   implementation and validation outcomes, not intentions.

### Must not change

- The regular default `Starter`, CLI's config path precedence, or behavior for a
  supplied config with invalid/missing client credentials.
- The user's host config path, `.env`, secrets, persisted session data, or
  unrelated worktree changes.
- API exposure/authentication defaults, backend routing behavior, or credentials.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/appconfig/config_test.go` | `TestLoadAcceptsEmptyClientsForContainerBootstrap`, `TestEmptyClientRemoteBindRequiresExplicitLocalhostPortOptIn`, `TestLocalhostPortOptInDoesNotAllowConfiguredClientsWithoutJWT`, `TestRemoteBindRequiresAuthentication` | Allow only explicit no-client local-port bootstrap; preserve JWT requirement for configured clients. | PASS | `go test ./internal/appconfig -count=1` |
| `internal/runtime/strict_test.go` | `TestDaemonAllowsLocalOnlyContainerBootstrapWithoutWordPressKey`, `TestDaemonRefusesANonLoopbackListenerWhenWordPressIsUnconfigured` | Allow the explicit empty bootstrap and preserve configured-client WordPress guard. | PASS | `go test ./internal/runtime -count=1` |
| `cmd/telesync/runtime_test.go` | `TestDaemonStartsWithoutSessionKeyWhenNoClientsAreConfigured` | Start the no-client daemon without a key while preserving configured-client refusal. | PASS | `go test ./cmd/telesync ./internal/appconfig ./internal/runtime ./internal/cli -count=1` |
| `internal/gateway/accounts_authz_test.go` | `TestTelegramLoginIsUnavailableWhenSessionEncryptionIsNotConfigured` | Ensure no-key bootstrap returns the established 503 instead of accepting Telegram login. | PASS | `go test ./internal/gateway -run TestTelegramLoginIsUnavailableWhenSessionEncryptionIsNotConfigured -count=1` |
| `web/scripts/docker-build.test.mjs` | `Compose starts from the image's no-client config without requiring a host config file` | Require image config, no host config bind, optional `.env`, local-only port publish, and writable non-root data volume. | PASS | `node --test web/scripts/docker-build.test.mjs` |

## F. Red-phase evidence

- Go command: `go test ./internal/appconfig -run TestLoadAcceptsEmptyClientsForContainerBootstrap -count=1`
- Exit code: `1`.
- Failure excerpt:
  ```
  --- FAIL: TestLoadAcceptsEmptyClientsForContainerBootstrap
      config_test.go:286: Load empty bootstrap config: configuration is invalid: at least one client must be configured
  ```
- Node command: `node --test web/scripts/docker-build.test.mjs`
- Exit code: `1` (6 passed, 1 failed).
- Failure excerpt:
  ```
  ✖ Compose starts from the image's no-client config without requiring a host config file
  AssertionError: the input was expected to not match /source: \.\/telesync\.json/
  ```
- Why these are genuine Reds:
  - The appconfig test compiles and fails specifically because empty clients are
    currently rejected.
  - The Compose contract test fails specifically because Compose still mounts
    `./telesync.json`; the assertions also require the image config and optional
    `.env`, which are currently absent.
- Environment/unrelated failures: none for these two targeted commands. Node test
  runner reports 6 existing Docker contract tests passed.
- Local-panel extension Red (2026-11-28):
  - Appconfig test failed because unauthenticated non-loopback listeners require
    JWT.
  - Runtime test failed because the WordPress listener guard refused the
    no-client non-loopback listener.
  - Docker contract test failed because the image config still used loopback
    and Compose had no published port.

## G. Implementation instructions

1. Verify you are authorized: the user explicitly named this handoff as
   approved. If not, stop and report `AWAITING_APPROVAL`.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this file, and
   `.agents/skills/tdd-go/SKILL.md`. Do not re-run repository-wide discovery.
3. Confirm the baseline commit still exists and the working tree is sane;
   re-run the Red command in §F and compare with the recorded evidence.
4. Execute §D in order. Do not rewrite §E tests except to fix genuine test
   bugs, and say so in §J if you do.
5. Run §H validation. Record results in §I and §J.

## H. Validation

- Targeted: `go test ./internal/appconfig -run TestLoadAcceptsEmptyClientsForContainerBootstrap -count=1`; `node --test web/scripts/docker-build.test.mjs`.
- Compose: unset or temporarily hide host `telesync.json` and `.env` only in an isolated copy/context (never rename/delete user's actual paths), run `docker compose config --quiet`, build, then verify startup stays running and logs do not show a config-read/restart error. **PASS:** isolated config validation, build, in-container config validation, running status, host-loopback-only mapping, HTTP 200 from `/admin`, and container listener logs.
- Regression: `go test ./internal/appconfig ./internal/runtime ./internal/cli`; focused Docker Node test.
- Static: `gofmt -l internal/appconfig/config.go internal/appconfig/config_test.go`; `git diff --check` for changed files.
- Done when: all acceptance criteria in §B are checked and §J records commands/outcomes, including startup versus Telegram connectivity.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Targeted tests passed
- [x] Regression tests passed
- [ ] Validation complete → status `DONE`

## J. Final notes

User approved this handoff on 2026-11-27 and chose to disable account/session
features when the no-client bootstrap has no key. On 2026-11-28, after the user
reported the UI was inaccessible, verified the root cause: Compose had no host
port mapping and the service listened on container loopback. The user explicitly
approved an unauthenticated panel only on host loopback. Implemented explicit
`api.allow_localhost_port` for empty clients, host-loopback-only Compose
publishing, and updated Docker/configuration docs. Configured clients still
require JWT for non-loopback listeners; no secret is generated. The host
`telesync.json` directory and session data were not touched.

Passing checks: targeted appconfig/runtime Go tests, seven Docker Node contract
tests, Compose config, image build, and in-container `config validate`.
`docker compose up --build` is running attached as requested. Docker confirms
only `127.0.0.1:8080->8080/tcp` is published; logs show `0.0.0.0:8080`.
`/admin` returns HTTP 200 and Persian RTL HTML; `/` returns 404, so use
`/admin`. No Telegram worker or Telegram connectivity was tested.

`go vet ./...` and `go build ./...` passed. Full `go test ./... -count=1`
remains red in dirty-tree docs canonical-route, broad gateway
authorization/resource, and gotdclient sticker/readback tests. `gofmt -l .`
lists unrelated files outside this change; all changed Go files are formatted.
Thus feature-specific acceptance criteria and in-scope regression tests pass,
but repository-wide validation remains `VERIFYING`. Preserve unrelated
worktree changes.
