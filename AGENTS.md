# telesync — agent guide

`telesync` is a Telegram content-management and distribution daemon: supervised
isolated MTProto workers behind an HTTP API, SQLite inventory, and embedded
Persian admin panel. The workflow is **acquire → manage → read → select →
prepare → publish** to Telegram or WordPress. Product intent/status is in
`PROJECT_BRIEF.md`; the compact current snapshot is `.agents/memory/STATE.md`.

## Architecture

```
browser/scripts → gateway + supervisor + SQLite → worker RPC → MTProto
```

`cmd/telesync` wires `runtime`; `gateway` owns HTTP/authz, `rpc` the worker
contract, `worker` the per-client service, `gotdclient` the only gotd adapter,
and `channelstore` SQLite. `web/` is the frontend and `internal/panel` embeds
it; the root `panel/` is not the product.

## Proportionate investigation

Use targeted source reads, `rg`, language tooling and tests as primary
investigation methods. Use an existing relevant Graphify graph when useful; an
unavailable, stale or incomplete graph is not itself a blocker. Do not generate
or update graph artifacts merely as ritual. Verify load-bearing facts against
source, reuse earlier findings where still applicable, and distinguish verified
facts from requirements, proposals and unknowns. Check relevant repository
context, skills, tests and working-tree changes proportionately to the task.

## Development lifecycle

State the selected mode briefly:

- **Direct Change** — when the user explicitly asks to fix or implement a
  bounded issue that needs no substantial architectural decision, database
  migration, breaking public contract or material security/permission change.
  Targeted inspection → brief plan with immediate acceptance criteria and
  explicit non-goals → reproduce or add a regression → smallest fix →
  validate → report. The request authorizes scoped working-tree production
  changes in the same execution; no handoff, READY status or repeated approval
  is required. Multiple packages, an internal helper or a small test seam alone
  do not make a change architectural.
- **Prepare / Approved Implementation** — use preparation when explicitly
  requested, or for a database migration, breaking public API, material
  security/permission change, major new persistence/recovery model,
  substantial architectural redesign, or a genuinely unresolved consequential
  product decision. Follow `.agents/workflows/prepare-change.md` and stop
  before production implementation. Implement an approved handoff using
  `.agents/workflows/implement-handoff.md` only when the user explicitly
  authorizes it by name.

If a Direct Change reveals a real high-risk dependency, explain that dependency
and seek approval for the additional scope; continue independent work where
possible. Related improvements are follow-ups unless necessary for correctness
or safety, and an ideal future architecture is not a prerequisite for a
reproduced fix. Minimize responsibility and risk, not file count; do not claim
a partial repair meets deferred requirements.

Existing incomplete handoffs may be used as evidence without blocking an
explicitly authorized bounded Direct Change. Do not mark historical handoffs
approved, complete or implemented without the corresponding authorization and
evidence. Explicit requests to remain in preparation take precedence. No
implementation request authorizes deployment, live-data changes, publication,
commit or push.

## Always preserve

- Use behavior-first TDD; load `.agents/skills/tdd-go/SKILL.md` for the exact
  loop and test seams.
- Keep clients isolated: official leaves gotd DC/resolver/key options at zero;
  custom uses only configured endpoint, DC and PEM keys. Never silently fall
  back between clients, endpoints, CDN or keys; unknown client = 404, unavailable
  worker = 503.
- Never leak or invent secrets, phone numbers, access hashes, credentials,
  tokens, backend values, permissions, or results. Mask secrets/phones with the
  existing helpers.
- Keep application permissions separate from Telegram capabilities. Resolve
  Telegram ids to local `managed_channels.id` before permission checks. Every
  channel/category/site route uses `gateway.visible()`: deny by default, explicit
  deny wins, and writes require view.
- Reads do not write, mark messages read, or publish. Telegram/WordPress and
  SQLite are not one transaction; report `partial_failure` honestly. Preserve
  external-side-effect uncertainty and duplicate-publication protection.
- Route/contract changes require updating `docs/openapi.yaml` and its contract
  tests; load `.agents/skills/api-documentation/SKILL.md`. Schema changes
  require a new migration, never edits to an applied one.
- Keep WordPress HTTPS/public-host/resolve-once/no-redirect/no-proxy guards and
  backend-only AES-GCM credentials. Do not hardcode client names or keys.

## Work and verification

For nontrivial changes, trace workflow/problem/owner/routes/permissions/status
and decisions before designing; reuse patterns and name unknowns or owner
decisions instead of guessing. Reports distinguish verified fact, requirement,
proposal and unknown; claims distinguish tests/build, handshake, authorization
and live verification. A sandbox skip is not a pass.

Useful checks (run the smallest relevant set): `gofmt -l .`, `go vet ./...`,
`go test ./...`, `go build ./...`, OpenAPI contract tests, and `npm run
typecheck` in `web/`.

Run affected tests and focused static checks first; run broader required checks
where feasible. Compare unrelated failures with an observed baseline rather
than silently skipping them or absorbing their repair into scope. Report
passing, failing, skipped, unexecuted and compile-blocked tests separately; do
not claim the full suite passes when it does not. Documentation-only policy
changes do not require an application build.

Unwritten code, unfinished local tests and not-yet-created implementation APIs
are ordinary work, not automatically external blockers. Missing permissions,
inaccessible necessary dependencies, genuine environment failures and
unresolved safety-critical decisions may block work. Report incomplete work
honestly and leave concise continuation notes without repeatedly recreating
plans.

## Load on demand

Admin-panel UI: load `.agents/skills/telesync-admin-ui/SKILL.md`.
Product/status: `PROJECT_BRIEF.md`; current state: `.agents/memory/STATE.md`;
architecture: `.agents/memory/ARCHITECTURE.md`; decisions:
`.agents/memory/DECISIONS.md`; gotd facts: `.agents/memory/GOTD_NOTES.md`;
API: `docs/openapi.yaml` (served with Scalar at `/docs`); routing and gotd
workflows are in their skills.

Before stopping, update `STATE.md` with changed/verified/unverified facts and
append `LOG.md`; record new decisions or gotd facts in their topic files and
update the product status matrix only when status changed.
