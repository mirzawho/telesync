---
task_id: workflow-webhook-settings-forms
title: Improve workflow and webhook settings forms
status: VERIFYING
created: 2026-11-28
updated: 2026-11-28
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-28)
---

# Improve workflow and webhook settings forms

## A. Metadata

Approved implementation against the current extensively modified worktree.
This handoff expands the pending
`.agents/handoffs/remove-automation-telegram-server-picker.md`: its six
server-picker Red tests remain in the working tree and are part of this scope.
The prior handoff remains unapproved as a separate plan; its overlapping
server-picker behavior is included and approved through this handoff.

## B. Requirements

### Problem

Workflow and webhook create/edit forms use long, inconsistent settings layouts,
include a redundant source-server choice and prominent incomplete-form warnings,
and their Cancel buttons are coupled to save eligibility. Workflows have no
human-readable name or description, while webhook records already have both.

### Desired behavior

- Add required, trimmed workflow `name` and optional `description` through
  SQLite, domain, repository, service, gateway, API DTOs, frontend, and listing.
  Do not make names unique. Migration backfills names from source-channel titles
  and preserves workflow/destination/run state and existing `enabled` values.
- Omitted `enabled` on workflow creation defaults to true; explicit false is
  preserved. Enabling still requires an enabled destination.
- The selected Telegram account is the source identity; remove source-server
  controls and use only channels belonging to that account. Workflow remains
  single-source; webhook remains multi-source. Keep server/client routing fields
  internal and resolve/validate their relationship authoritatively.
- Use a shared responsive RTL settings-field/section layout across create/edit
  forms. Remove the specified incomplete-state warnings and redundant switch
  icons/badges; preserve runtime errors, permissions, destinations, AI, webhook
  auth methods, secret rules, and advanced settings.
- Cancel always works independent of validation/save eligibility, returns to the
  relevant collection (or existing return destination), and asks for confirmation
  only when the form is dirty. Preserve the existing unsaved-change blocker.
- Validate on interaction/submission, show field errors beside controls, retain
  entered values on refusal, and avoid stale channel data on account changes.

### Acceptance criteria

- [x] Workflow name/description persist, validate, round-trip in create/edit and
  API list/detail responses; existing rows receive useful names.
- [x] Migration preserves IDs, source links, destinations, execution state and
  inactive status; workflow names are not unique.
- [x] Workflow creation defaults active only when `enabled` is omitted; explicit
  false is retained and active workflows still require an active destination.
- [x] Both forms have no manual source server selector and account-scoped source
  choices, with the correct single/multiple selection semantics.
- [x] Both forms use a reusable two-column RTL settings layout that collapses on
  mobile, with right-side field descriptions and left-side controls.
- [x] Required warning banners/badges and switch status icons are removed without
  weakening business rules or hiding runtime errors.
- [x] Cancel works on empty, invalid, untouched and modified forms; dirty forms
  confirm, untouched forms do not.
- [x] Webhook's four auth methods, credential preservation/redaction, request
  defaults, workflow destinations and AI configuration continue to work.
- [ ] Relevant Go/frontend tests, typecheck, build, OpenAPI contract tests and
  `git diff --check` pass. Browser responsive/RTL checks are reported separately.

### Out of scope

- Unrelated global layout, navigation, permissions, Telegram account lifecycle,
  webhook delivery/execution, destination publishing, or AI behavior changes.
- Removing server/client routing columns or changing public route paths.
- Rebuilding/pruning embedded panel assets without first safely resolving the
  already-dirty generated asset tree.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `internal/automation/records.go` | `Workflow`, `WorkflowInput`, webhook/domain records. Workflow currently has no name or description. |
| `internal/channelstore/migrate.go` | Ordered SQLite migrations; version 29 is current in the dirty tree; workflow table was introduced at migration 13. |
| `internal/channelstore/workflows.go` | Workflow create/update validation, persistence, list/detail scans and queries. Creation currently rejects enabled workflows with no active destination. |
| `internal/channelstore/workflows_test.go` | Workflow persistence and destination ownership tests. |
| `internal/gateway/automation.go` | Workflow request/response DTOs, create/update handlers, source/destination authorization and request merging. `workflowRequest.Enabled` is optional; create currently seeds false. |
| `internal/gateway/automation_routes_test.go` | End-to-end gateway/store workflow route coverage. |
| `docs/openapi.yaml` | Standalone public OpenAPI contract; additive workflow request/response fields must be documented. |
| `web/apps/web/app/lib/automation.ts` | Workflow/webhook frontend models, body builders and API decoders. Webhook already includes name/description. |
| `web/apps/web/app/components/automation/{workflow-form,webhook-form}.tsx` | Shared create/edit form components; account/server selectors, fields, warnings, switches and actions. |
| `web/apps/web/app/components/automation/source-selection.tsx` | Account ownership filtering and server-selection helpers. |
| `web/apps/web/app/components/automation/form-shell.tsx` | Shared page/actions shell; Cancel currently accepts a disabled prop. |
| `web/apps/web/app/components/automation/{workflow-form,webhook-form}.test.tsx` | SSR/form behavior tests, including six existing pending Red cases for server-picker removal. |
| `web/apps/web/app/components/automation/workflows-table.tsx` | Workflow listing currently identifies workflows primarily by source channel. |
| `web/apps/web/app/routes/_panel/automation-{workflow,webhook}-form.tsx` | Shared create/edit route loaders/actions, list reads, dirty guard and return behavior. Both currently request `/telegram` for server choices. |
| `web/apps/web/app/routes/_panel/automation.test.tsx` | Collection/listing route tests. |
| `.agents/handoffs/remove-automation-telegram-server-picker.md` | Existing awaiting-approval handoff for the overlapping six server-picker tests. |

### Symbols and contracts

- `automation.Workflow` / `WorkflowInput` — domain and persistence contract;
  add `Name` and `Description`.
- `workflowColumns`, `scanWorkflowRow`, `CreateWorkflow`,
  `UpdateWorkflow`, list/detail SQL — persistence contract in channelstore.
- `workflowRequest` / `workflowView` / `workflowInputOf` — public HTTP contract;
  create's missing `enabled` must seed true, while explicit false remains false.
- Source channel IDs in workflow/webhook configuration are local
  `managed_channels.id`, not Telegram peer IDs. Telegram destinations resolve an
  exact `(account_id, telegram channel)` registration and derive `client_key`
  from that account.
- Webhook `name`, `description`, auth modes, and secret handling are already
  present and must remain compatible.
- Both route modules already share their respective form component across new
  and edit paths and have dirty-navigation guards. Explicit Cancel navigates
  through `automationReturnTo`.

### Dependencies and call paths

- Workflow: route loader → owned account/local-channel inventory + workflow
  list/detail → form → `workflowBody` → route action → gateway
  `workflowInputOf` → automation service → channelstore SQLite.
- Workflow execution resolves source registration/account and destinations from
  persisted records; do not couple execution to the new display name.
- Webhook: route loader → owned accounts/local-channel inventory/status/record →
  form → `webhookSubmitFields` → gateway/service/store. Secret is never read
  back; omitted secret preserves stored secret.
- Source account ownership is represented by `TelegramAccount.server_key`;
  managed source rows carry `account_id` and `client_key`. The source channel's
  persisted registration remains the backend authority.

### Graphify findings

- `graph_stats` returned 12,408 nodes, 57,031 edges, 32 communities.
- Targeted Graphify results identify the form shell, workflow/webhook forms,
  channelstore workflow methods and account/channel relationships. Broad
  traversals were noisy; facts above were checked against source.
- Many source files and generated outputs are dirty relative to HEAD, so graph
  freshness against the working tree is unverified. Graphify output was not
  rebuilt or edited.

### Constraints that apply

- This repository mandates prepare → named handoff → explicit approval →
  implement. No production edits in preparation.
- Preserve user changes; current working tree includes extensive edits and
  untracked files, including migration 29, automation source/tests, and embedded
  panel assets.
- Permissions remain deny-by-default via `gateway.visible()`; resolve Telegram
  IDs to local managed rows before permission checks.
- Never arbitrarily choose among account/server relationships. Never expose
  credentials. Webhook secrets stay write-only and AES-GCM/backend rules remain.
- Update `docs/openapi.yaml` and contract tests for public DTO changes.
- Use the established frontend React Router loader/action/resource pattern,
  shared account selectors, RTL tokens, Field/Input primitives and
  `ConfirmDialog`/existing blocker patterns.

### Unknowns / risks

- Existing workflow naming convention for migrated rows is undefined. Proposed
  fallback: source title, then a stable localized `ورک‌فلو <id>` for missing or
  blank titles. Names remain non-unique.
- Account-scoped channel loading must preserve source channel local IDs and the
  existing permission/ownership filter. Do not substitute the Telegram account
  channel endpoint's remote IDs directly into workflow source fields.
- Current dirty frontend changes already contain the six server-picker Red
  tests. The old handoff remains unapproved; this handoff must explicitly include
  those requirements without treating that file as approved.
- Go package tests currently fail to compile due unrelated untracked
  hardware-network tests that reference absent store/types. Backend Red status
  cannot be established until that existing blocker is resolved or an isolated
  buildable baseline is used.
- The embedded-panel mirror script prunes assets and the embedded directory has
  extensive dirty/untracked files; inspect before any build that writes there.
- Browser automation is not confirmed available; do not claim responsive visual
  verification without running it.

## D. Implementation plan

1. **Tests first** — extend `internal/channelstore` tests for workflow metadata,
   blank-name validation, migration backfill/preservation and inactive state;
   extend `internal/gateway` route tests for create/update/list/detail contracts,
   omitted/explicit `enabled`, blank-name refusal and account/source mismatch.
   Retain the six existing frontend server-picker tests and expand form tests
   for field metadata, alerts, clean switches, cancel/dirty behavior, selection
   semantics, auth modes, AI and destinations.
2. **`internal/channelstore/migrate.go`** — add a forward-only migration after
   29; add non-null `name`/`description`, backfill from source title with a stable
   fallback, and do not update existing enabled values or add name uniqueness.
3. **Domain/store** — add fields to `Workflow`/`WorkflowInput`; trim and validate
   name; persist/scan/update fields in all workflow queries. Keep destination,
   run, ownership and config revision behavior intact.
4. **Gateway/API** — add request/view fields, merge omitted values on PATCH,
   reject blank names, seed `Enabled: true` for creates only, preserve explicit
   false, test active-destination rule, and update OpenAPI source/contracts.
5. **Frontend model/list** — add name/description to workflow decoding, draft,
   seed/body/action, and render workflow name with source title/context and
   description secondarily in listing.
6. **Frontend reusable layout** — add `SettingsSection`/`SettingsField` in the
   existing automation component area using shared Field primitives/tokens,
   accessible label/error IDs, two-column desktop and one-column mobile layout.
7. **Workflow form** — reorganize into the requested sections; remove source
   server UI and warnings/icons; account-scope source selection; retain single
   source, destination, AI and activation behaviors. Cancel is independent of
   save validity.
8. **Webhook form** — apply the same section/field layout, account-scoped
   multi-source selection, LTR URL/technical inputs, mode-dependent auth fields,
   clean switches, and working Cancel; preserve secret semantics and advanced
   controls.
9. **Routes and tests** — stop fetching server inventory solely for source
   forms; preserve account/source ownership, permissions, async loading/error
   states and stale-response safety. Validate both create/edit return and dirty
   guards.
10. **Validation** — run focused Go tests, automation/UI tests, web typecheck and
    build, OpenAPI tests, scoped formatting and `git diff --check`; inspect
    embedded panel effects before deciding whether safe synchronization is
    possible. Browser-check desktop/tablet/mobile RTL if available.

### Must not change

- Workflow execution, source ownership, managed-channel IDs, destination
  resolution, AI settings or destination behavior.
- Webhook auth methods, secret storage/redaction, delivery semantics, HTTPS/SSRF
  guards, advanced request defaults or API paths.
- Existing inactive workflow state or webhook activation defaults.
- Application permission policy, Telegram server configuration, generic
  server-selection components used elsewhere, generated assets, or unrelated
  dirty work.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `web/apps/web/app/components/automation/workflow-form.test.tsx` | existing server-selection Red cases | Remove server field, account enables source picker, loader avoids `/telegram`. | FAIL (genuine Red) | `cd web/apps/web && node scripts/test-automation.mjs` |
| `web/apps/web/app/components/automation/webhook-form.test.tsx` | existing server-selection Red cases | Same behaviors for multi-source webhook. | FAIL (genuine Red) | Same |
| `internal/channelstore/workflow_metadata_migration_internal_test.go` | `TestWorkflowMetadataMigrationPreservesExistingConfiguration` | Backfill source-derived name and preserve description/config/destination/inactive state. | BLOCKED (package compile) | `go test ./internal/channelstore -run '^TestWorkflowMetadataMigrationPreservesExistingConfiguration$' -count=1` |
| `internal/gateway/automation_workflow_metadata_test.go` | `TestWorkflowCreateAcceptsAndReturnsNameAndDescription` | Create contract and trimming/round-trip. | BLOCKED (package compile) | `go test ./internal/gateway -run '^TestWorkflow(CreateAcceptsAndReturnsNameAndDescription|CreateRejectsAWhitespaceOnlyName|CreateDefaultsToEnabledWhenItCanPublish)$' -count=1` |
| Same | `TestWorkflowCreateRejectsAWhitespaceOnlyName` | Reject missing/blank workflow names. | BLOCKED (package compile) | Same |
| Same | `TestWorkflowCreateDefaultsToEnabledWhenItCanPublish` | Default-on when omitted and destination is valid. | BLOCKED (package compile) | Same |
| `internal/gateway/automation_routes_test.go` | `TestWorkflowRoutesReachSQLite` | Existing explicit false and update behavior regression. | Not run separately | `go test ./internal/gateway -run '^TestWorkflowRoutesReachSQLite$' -count=1` |

## F. Red-phase evidence

- Frontend command: `node scripts/test-automation.mjs` from `web/apps/web`
- Exit code: `1`; 216 tests ran, 210 passed and the six existing server-picker
  tests failed as expected.
- Failure excerpt:
  ```
  ✖ loading a webhook form does not request a separate server list
  ✖ a webhook source follows its account without a separate server choice
  ✖ choosing a webhook account enables its source-channel picker
  ✖ a workflow source follows its account without a separate server choice
  ✖ choosing a workflow account enables its source-channel picker
  ✖ loading a workflow form does not request a separate server list
  ```
- These are genuine Reds: render output contains the removed selector, picker
  remains disabled after account-only selection, and route loaders request
  `/api/v1/telegram`. The test suite compiled and ran; other 210 tests passed.
- Backend focused commands were attempted. Both are BLOCKED before test
  execution by existing untracked hardware-network test files:
  `internal/channelstore/hardware_network_traffic_test.go` references missing
  `Store.HardwareNetworkTraffic`, `HardwareResourceSample.NetworkCounters`,
  and network traffic types; `internal/gateway/stats_hardware_expanded_test.go`
  references the same missing network types. These failures are not evidence
  for or against the new backend assertions.
- `gofmt` on the two new Go test files and `git diff --check` passed.
- Environment/unrelated failures: the backend package compile blockers above;
  broader Go tests were not run.

## G. Implementation instructions

1. Verify this handoff has been explicitly approved by name before production
   edits. Approval of this handoff does not silently approve or rewrite other
   pending handoffs; resolve overlap with
   `remove-automation-telegram-server-picker.md` explicitly.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this handoff and
   applicable UI/API/TDD skills.
3. Recheck worktree changes and fix/classify the package compile blockers without
   disturbing their owner work. Re-run all Red commands and compare against §F.
4. Implement §D in order. Keep the new tests intact except for proven test bugs.
5. Run §H and record actual results; do not claim browser/live verification
   unless performed.

## H. Validation

- Targeted channelstore/gateway workflow tests and frontend automation tests.
- `cd web && npm test --workspace web`
- `cd web && npm run typecheck`
- `cd web && npm run build`
- `go test ./docs ./internal/gateway -run 'OpenAPI|ScalarDocs' -count=1`
- `go vet ./...`, `go build ./...`, scoped `gofmt`, and `git diff --check`.
- Inspect `web/scripts/build-panel.mjs` and generated asset changes before
  writing/pruning `internal/panel/files`.
- Done when all §B acceptance criteria pass, the backend compile blocker is
  resolved/classified, and §J records the actual verification and remaining
  browser/live gaps.

### Results (2026-11-28)

- `node scripts/test-automation.mjs`: PASS, 216/216.
- Focused buildable channelstore sources/tests, excluding the unrelated
  `hardware_network_traffic_test.go`: PASS, including workflow/migration tests.
- Focused buildable gateway sources/tests, excluding unrelated
  `stats_hardware_expanded_test.go`: PASS for workflow metadata, blank-name
  refusal, omitted-enabled default, and route/store workflow coverage.
- Focused OpenAPI structural, route, and automation account-scope contracts:
  PASS.
- `npm run build --workspace web`: PASS.
- `npm run typecheck`: BLOCKED by two unrelated errors in
  `app/routes/_panel/stats.test.tsx` (`total_rx_bytes` is not in
  `HardwareResourcePoint`); no automation form/type errors were reported.
- Broad selected gateway regressions still fail in existing dirty-tree
  account/authorization/legacy-route expectations; not a clean-baseline
  comparison. Full package tests remain blocked by the hardware-network test
  compile issue described above.
- `git diff --check` and scoped Go formatting: PASS.
- Initial frontend-only builds did not run the embedded-panel mirror. Before
  this follow-up, `internal/panel/files` did not match the production client
  output, and the existing `bin/telesync` was dated Nov 27 and lacked workflow
  metadata/layout bundle markers.
- `make build`: PASS. This ran `node web/scripts/build-panel.mjs`, embedded 170
  files, then `go build -o bin/telesync ./cmd/telesync`. A hash comparison now
  reports 170/170 source and embedded files identical, with no missing, extra,
  or differing files. `bin/telesync` contains `workflow-name`,
  `workflow-description`, `settings-layout-`, and
  `workflow_display_metadata`.
- Runtime: `docker compose up -d --build telesync` restarted the existing
  container rather than replacing its old container ID. Re-ran the documented
  Docker build with `--force-recreate`; the container now runs the image tag's
  exact image ID, command `/usr/local/bin/telesync daemon`, and
  `http://127.0.0.1:8080/healthz` returns 200. The Dockerfile's panel-build
  layer was cached; inspection of the prior stopped image showed it already
  contained the updated frontend bundle. Therefore the confirmed stale artifact
  was the local host `bin/telesync`/embedded tree, not that Docker image.
- The configured database was already at schema version 30 before startup.
  After startup it remains at v30; a SQLite online backup comparison shows the
  same selected counts: 9 managed channels, 1 workflow, 1 workflow destination,
  20 workflow runs, and 0 webhooks/deliveries/sources. Migration 30 had already
  been applied; this startup did not reapply it.
- Live browser attempt: isolated headless Chrome loaded all four requested
  paths, but each redirected to the Persian login page because the browser had
  no authenticated session. Safari WebDriver could not be enabled without the
  macOS administrator password; Chrome AppleEvents JavaScript is disabled.
  No credentials were supplied or read, no authenticated form screenshot was
  captured, and desktop/tablet/mobile visual checks remain blocked.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F) — frontend Red verified; backend tests initially blocked
- [x] Approved by user
- [x] Implementation started
- [x] Targeted tests passed
- [ ] Regression tests passed
- [ ] Validation complete → status `DONE`

## J. Final notes

User explicitly approved this handoff by name on 2026-11-28. The existing six
frontend server-picker tests are included here, without separately approving the
older overlapping handoff. Extensive pre-existing worktree changes and generated
assets remain protected. The runtime build/embed gap is now fixed and the
configured Docker app is running the rebuilt image; the local host binary is
also rebuilt at `bin/telesync`. The confirmed stale path was the pre-existing
host binary and embedded asset tree. The prior Docker image was already
carrying the updated UI, so its stale assets do not explain the user's exact
browser session. At investigation time no Telesync process was running; the
current browser check is unauthenticated and redirects to login. Do not mark
this handoff done until an authenticated browser session can verify the create
and edit forms plus desktop/tablet/mobile layout. App typecheck and broader
dirty-tree Go regressions remain as recorded above; leave status `VERIFYING`.
