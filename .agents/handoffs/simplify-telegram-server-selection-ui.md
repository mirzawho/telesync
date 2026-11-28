---
task_id: simplify-telegram-server-selection-ui
title: Simplify Telegram Server Selection UI
status: VERIFYING
created: 2026-11-28
updated: 2026-11-28
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-28)
---

# Simplify Telegram Server Selection UI

## A. Metadata

See frontmatter. This preparation adds regression tests only; no production
source or API contract has been changed.

## B. Requirements

### Problem

The account wizard and account display helpers currently render generic labels
based on network type (`تلگرام رسمی` / `سرور اختصاصی`). The server configuration
has a stable `key` and `type`, but no display `name`; consequently multiple
custom servers are indistinguishable in the UI.

### Desired behavior

- Add an optional configured `name` to each server/client, defaulting to its
  existing `key` when omitted so legacy config remains valid.
- Return that name in the existing enabled-server listing and use it for
  `/admin/accounts` wizard choices and account server labels. Keep identity and
  login routing keyed by `key`; `name` is presentation only.
- Build choices from the existing server listing, which already omits disabled
  servers. Do not add connection-health restrictions or change login methods.
- Render each wizard choice with only a type-specific icon, configured name,
  and direction-aware next arrow. Use existing Lucide icons (paper plane/send
  for Telegram, server for custom), without endpoints, keys or connection
  details.
- Preserve the title «افزودن حساب تلگرام» and set the initial prompt to
  «سرور موردنظر خود را انتخاب کنید.».
- Keep account authentication, selected key, RTL and theme behavior unchanged.

### Acceptance criteria

- [ ] Config accepts explicit names and accepts legacy configs with no name;
      a missing name safely falls back to the existing key.
- [ ] The enabled server listing returns each configured name and continues to
      omit disabled servers.
- [ ] Multiple custom servers render their distinct names; the official/custom
      icons depend on `type`, not the configured name.
- [ ] The account table and related account server labels use the configured
      name associated with `server_key`.
- [ ] Wizard options disclose no key, endpoint, hostname, IP, port or connection
      details, and preserve the existing key-based selection/login flow.
- [ ] Initial dialog title and prompt match the requested Persian copy.
- [ ] Relevant focused tests, OpenAPI contract tests, typecheck and web build
      pass; no dependency or embedded bundle is changed without a safe review.

### Out of scope

- No `description`, `subtitle` or `display_name` fields.
- No changes to login/authentication behavior, server eligibility policy,
  permissions, worker routing or connection reporting.
- No dependency changes or broad panel redesign.
- No routine mirroring/pruning of `internal/panel/files`; it is extensively
  dirty with user-owned generated assets.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `internal/appconfig/config.go` | `Client` and strict `rawClient` JSON config; currently has `Key` and `Type`, no display name. This file is already modified in the worktree for unrelated config behavior; preserve those edits. |
| `internal/runtime/runtime.go` | `Servers` maps enabled appconfig clients into `gateway.ServerInfo`; currently forwards only key/type and login methods. |
| `internal/gateway/servers.go` | `/api/v1/telegram` lists enabled server rows and serializes `serverView`; current row includes key/type and operational health details. |
| `internal/gateway/servers_test.go` | Existing enabled/disabled server-list contract coverage. Added a test-only Red asserting distinct configured names. |
| `docs/openapi.yaml` | Standalone contract for `GET /api/v1/telegram`; additive `name` response field must be documented during implementation. |
| `web/apps/web/app/lib/types.ts` | `TelegramServer` frontend DTO. This file is already modified in the worktree; preserve unrelated edits. |
| `web/apps/web/app/lib/telegram-account.ts` | `serverLabel` and `wizardServersOf`; current labels are generic and adapter drops any display name. This file is already modified in the worktree; preserve unrelated edits. |
| `web/apps/web/app/components/accounts/account-login-wizard.tsx` | `WizardServer`, `wizardServerLabel`, initial dialog copy, and `ServerStep`; current choices use generic text and `SmartphoneIcon`. |
| `web/apps/web/app/components/accounts/account-list.tsx` | `/admin/accounts` table and profile server labels currently call `serverLabel` using only key/type. |
| `web/apps/web/app/routes/_panel/my-accounts.tsx` | Loads `/telegram`, passes the adapted server list to the wizard, and owns the account list. |
| `web/apps/web/app/components/accounts/accounts.test.tsx` | Added test-only Red assertions for multi-server names, type-specific icons and initial dialog copy. Existing staged/dirty test changes were preserved. |
| `internal/appconfig/config_test.go` | Added test-only config compatibility/name Red. The file contains unrelated pre-existing config tests/edits; preserve them. |

### Symbols and contracts

- `appconfig.Client` / `rawClient` — strict config representation; omitted
  optional fields remain compatible with older JSON.
- `runtime.Servers(cfg, workers)` — only emits enabled clients, preserving their
  configured identity and capability list.
- `gateway.ServerInfo` → `serverView` — existing server-list response; the
  additive public field is `name`, while `key` remains the server identifier.
- `wizardServersOf(servers)` — adapts API server rows for the wizard. It must
  carry name without changing the key or login-method report.
- `AddAccountWizard` resolves selected server by `server.key` and sends the key
  in `startLogin`; this is the invariant to retain.
- `serverLabel` — current implementation ignores configured server names and
  selects a generic label from account network type.

### Dependencies and call paths

- JSON config → `appconfig.Load` → `runtime.Servers` → gateway `ServerInfo` →
  `GET /api/v1/telegram` → `my-accounts.clientLoader` → `wizardServersOf` →
  account wizard.
- `GET /api/v1/telegram` is already fetched by the My Accounts loader. Reuse this
  list to map account `server_key` to configured names; do not add a fetch.
- Wizard click continues to select the existing `key`, resolve login methods
  from that key, and submit `server_key`; visible `name` must never become an
  identifier.

### Graphify findings

- `graphify_graph_stats`: 12,408 nodes, 57,031 edges, 32 communities.
- Targeted queries located `wizardServersOf`, account/wizard components, server
  API and runtime mapping. Traversal also returned stale/generated asset nodes,
  so source files were used as truth.
- Graph report freshness against HEAD is unverified. The working tree is heavily
  modified and `graphify-out/` contains untracked generated/cache data; it was
  preserved and not rebuilt.

### Constraints that apply

- `.agents/workflows/prepare-change.md` requires test-only Red then a handoff
  and stop; production implementation requires separate explicit approval
  naming this handoff.
- Keep RTL/theme/design-system patterns and use existing `lucide-react`; no new
  dependency.
- HTTP response changes require updating `docs/openapi.yaml` and running its
  contract tests.
- Preserve the existing worker/server key and account auth/login contract.
- Preserve all pre-existing work and generated embedded assets.

### Unknowns / risks

- Existing config has no `name`; use key as the default rather than inventing
  display labels or inferring them from type.
- Decide the smallest prop/data path to provide the existing server definitions
  to account-table/profile labels and any other account identity surface that
  renders server names. Keep server mapping optional/safe for callers lacking
  the list.
- Existing `GET /api/v1/telegram` includes health fields for other screens. The
  wizard itself must only render name/icon/arrow; do not accidentally redesign
  the separate status page.
- Extensive staged, unstaged and untracked user changes exist, including
  generated panel assets and unrelated edits in the appconfig/frontend files
  above. Review status before implementation and avoid rebuilding/pruning the
  embedded panel.
- No browser visual check has been performed.

## D. Implementation plan

1. `internal/appconfig/config.go` — add optional `name` to `rawClient` and
   resolved `Client`; normalize absent/blank name to `key`. Keep strict JSON
   validation and all existing config behavior.
2. `internal/runtime/runtime.go`, `internal/gateway/servers.go` — carry name
   through the existing enabled-server mapping and emit additive `name` in the
   existing server view. Do not include endpoint/key material beyond the current
   contract or change server eligibility.
3. `docs/openapi.yaml` — document `name` on the existing server response; run
   OpenAPI structural/contract tests.
4. `web/apps/web/app/lib/types.ts` and `lib/telegram-account.ts` — add the
   server name to `TelegramServer`, preserve it in `wizardServersOf`, and resolve
   labels by server key with a safe fallback.
5. `routes/_panel/my-accounts.tsx`, `components/accounts/account-list.tsx`,
   `components/accounts/account-option.tsx` (only if needed), and
   `account-login-wizard.tsx` — reuse loaded server definitions for account
   labels; replace only the initial prompt; use `SendIcon`/`ServerIcon` based
   on server type; render only name and selection arrow in each server option.
   Keep `key` as the `key`, reducer value and login `server_key`.
6. Run relevant Go config/runtime/gateway and OpenAPI tests, `node
   scripts/test-accounts.mjs`, web typecheck/build, scoped formatting and
   `git diff --check`. Inspect changes before considering embedded assets; do
   not run the mirror/prune script without a safe, additive strategy.

### Must not change

- `server.key` identity, login API requests, auth state machine, account scoping
  or reported login capabilities.
- Worker endpoint/DC/key configuration, server health eligibility or security.
- Generic connection status page layout, unrelated account design, dependencies,
  unrelated API routes, or migration/schema.
- Existing unrelated dirty/staged work and generated assets.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/appconfig/config_test.go` | `TestClientDisplayNameIsOptionalAndConfigurable` | Verify optional legacy config/key fallback and explicit configured name | PASS after implementation | `go test ./internal/appconfig -run '^TestClientDisplayNameIsOptionalAndConfigurable$' -count=1` |
| `internal/gateway/servers_test.go` | `TestServerListReturnsConfiguredNamesForEachEnabledServer` | Verify enabled API rows keep distinct names and disabled rows remain omitted | PASS after implementation | `go test ./internal/gateway -run '^TestServerListReturnsConfiguredNamesForEachEnabledServer$' -count=1` |
| `internal/runtime/runtime_test.go` | `TestServersListsEnabledClientsOnlyAndNeverTheirConfiguration` | Verify runtime carries configured server names and safe selector fields | PASS after implementation | `go test ./internal/runtime -run '^TestServersListsEnabledClientsOnlyAndNeverTheirConfiguration$' -count=1` |
| `web/apps/web/app/components/accounts/accounts.test.tsx` | `account server labels use configured names for each server key` | Verify official plus two custom server labels map by key in account table | PASS after implementation | `node scripts/test-accounts.mjs` from `web/apps/web` |
| Same | `server options are compact nonwrapping rows with the icon right and arrow left` | Verify distinct names, type-specific icons and no visible keys/generic labels | PASS after implementation | Same |
| Same | `add-account server step keeps the title and uses the concise server prompt` | Preserve dialog title and assert requested initial prompt | PASS after implementation | Same |
| Same | `account details use the configured server name when available` | Ensure account detail labels share the configured name | PASS after implementation | Same |

## F. Red-phase evidence

- Command: `go test ./internal/appconfig -run '^TestClientDisplayNameIsOptionalAndConfigurable$' -count=1`
- Exit code: `1`.
- Failure excerpt:
  ```
  --- FAIL: TestClientDisplayNameIsOptionalAndConfigurable
      config_test.go:91: legacy client should expose its key as the display-name fallback
  ```
- Command: `go test ./internal/gateway -run '^TestServerListReturnsConfiguredNamesForEachEnabledServer$' -count=1`
- Exit code: `1`.
- Failure excerpt:
  ```
  server[0] = ("official", ""), want ("official", "تلگرام")
  server[1] = ("custom-a", ""), want ("custom-a", "سرور آلفا")
  server[2] = ("custom-b", ""), want ("custom-b", "سرور بتا")
  ```
- Command: `node scripts/test-accounts.mjs` from `web/apps/web`
- Exit code: `1`; 154 pass, 3 fail in the latest run. The three newly added
  assertions fail because the account table and server rows render generic
  labels/icons and the dialog source has the old prompt. Existing 154 tests
  passed in that run.
- `git diff --check` passed.
- These are genuine Red failures: production behavior lacks configured-name
  propagation/rendering, type-specific option icons and the requested prompt.
  No production code was changed.
- Environment/unrelated failures: none in the focused Go runs. The account test
  run reports only the three intended new failures. Broad regression/build,
  browser and live Telegram checks were not run.

## G. Implementation instructions

1. Verify the user explicitly approved
   `.agents/handoffs/simplify-telegram-server-selection-ui.md`; otherwise stop.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this file,
   `.agents/skills/tdd-go/SKILL.md`, `.agents/skills/telesync-admin-ui/SKILL.md`,
   and `.agents/skills/api-documentation/SKILL.md`.
3. Inspect current status and only the relevant staged/unstaged hunks; this
   repository has substantial pre-existing changes. Re-run the recorded Red
   commands and compare.
4. Implement §D in order, preserving all unrelated work.
5. Complete §H and update §I/§J plus `.agents/memory/STATE.md` and `LOG.md`.

## H. Validation

- Targeted config/runtime/gateway tests pass. `node scripts/test-accounts.mjs`
  passes 158/158.
- Regression: web build, `go vet ./...`, and `go build ./...` pass. Typecheck
  fails in unrelated dirty `app/routes/_panel/stats.tsx` locations (nullable
  numbers and missing `AreaChart`/`Area`). `go test ./...` fails across the
  dirty tree in docs, gateway, gotdclient and other packages; see §J.
- Contract: focused gateway server-list tests pass. The OpenAPI test command is
  blocked by the current document's missing canonical local-channel paths,
  obsolete local leave path, and missing hardware-statistics response schemas.
  `docs/openapi.yaml` is untracked/pre-existing worktree content; this task adds
  `name` to the existing GET `/api/v1/telegram` response schema only.
- Static: scoped `gofmt`, scoped Prettier, and `git diff --check` pass.
- Do not claim browser, live Telegram or embedded-bundle verification unless
  actually performed; do not run a pruning embed script over dirty assets.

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

Implementation is complete but validation remains `VERIFYING`. Configured
names now flow through appconfig → runtime → gateway JSON and render in the
wizard, account table and details. The key remains the selection/login
identifier. The dialog prompt and type-based choice icons are updated; the
OpenAPI server response schema documents the additive name field. No embedded
panel assets were generated or changed.

Known validation blockers are current dirty-tree OpenAPI inconsistencies,
unrelated TypeScript errors in the Stats route, and broad Go-suite failures in
unrelated permission/route/automation/stats/gotdclient behavior. They have not
been compared against a clean baseline. The full suite initially also flagged
the server-row field allowlist; that scoped test now allows `name`, and focused
server-list tests pass. No browser or live Telegram verification was performed.
Existing dirty/generated assets were preserved.
