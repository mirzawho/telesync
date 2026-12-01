# Validation at the preparation boundary

**Result: reproducible correctness failure; no production fix applied.** This is not a completed redesign or an all-green repository. The atomic-reservation [handoff](../../.agents/handoffs/persistence-redesign.md) is awaiting named approval.

|Check|Actual result|
|---|---|
|Fresh migrate via `channelstore.Open`, catalog capture, re-inspect with `-copy` and compare|PASS. v34, 40 tables including internal/ledger, 101 indexes, 8 triggers. FK check empty. No deployment backup inspected.|
|`tools/test_preflight.py`|PASS on fresh v34 with exact, unregistered, noncanonical and quarantined assignments. Diagnostic only; no backfill or destructive swap.|
|Seed and `go run docs/database-redesign/tools/bench.go`|PASS. Real driver, FK check empty, EQP/latencies and pool sizes 1/2/4/8 recorded. Scratch-only index.|
|Inventory and `-static-plans`|PASS. 355 call sites, 225 resolved statements prepared on fixture. Dynamic statements identified; significant variants measured separately.|
|Identity, categories, permission persistence, account-specific publish/replay, claims/retry/lease, duplicate job tests|19 focused existing tests passed with isolated overlay below. Four additional v21/v22 uniqueness, quarantine and upgrade tests passed. v1 upgrade and backup/restore tests also passed.|
|Concurrent same body, new reservation|**RED**: identical requests can get `ErrIdempotencyConflict` (“different request”).|
|Concurrent same body, failed reservation|**RED**: 16 of 24 callers acquired execution rights to one row in the recorded two-handle run. Count is scheduling-dependent.|
|Concurrent different bodies|PASS: one body wins, the other conflicts, persisted hash belongs to winner.|
|`TestMigrationTwentyThreeScopesPublishKeysAndPreservesLegacyRows`|Existing fixture FAILS before upgrade: current account writer tries to insert `remote_first_name` in a v22 database. Not evidence that migration 23 loses rows. Seed using v22 columns in the approved repair.|
|`go build ./...`, `gofmt -l` on touched Go files|Build passed; no touched-file formatting issues.|
|Baseline `go test ./...` before new tests|FAIL: channelstore, gateway and telemetry tests reference missing hardware-network APIs; docs contract tests, automation workflow tests and a gotd sticker test also failed. `go vet ./...` reports the hardware type mismatch.|

### Reproduce the actual Red

Plain `go test ./internal/channelstore` cannot compile the existing hardware traffic test. The overlay excludes **only that unrelated test file**, without modifying it or production code:

```sh
scratch=$(mktemp -d)
python3 - "$scratch/overlay.json" <<'PY'
import json, pathlib, sys
p = pathlib.Path("internal/channelstore/hardware_network_traffic_test.go").resolve()
pathlib.Path(sys.argv[1]).write_text(json.dumps({"Replace": {str(p): ""}}))
PY
go test -overlay="$scratch/overlay.json" ./internal/channelstore \
  -run 'Test(ConcurrentPublishReservation|CompetingPublishBodies)' -count=1 -v
```

Observed exit 1, assertions executed, no live publishing. An overlay run is not a replacement for the full suite.

### Release gates still open

1. Implement and validate the short atomic write-first reservation, legacy NULL/WordPress replay and account isolation across handles; qualify the fix against baseline suite failures.
2. Batch account-scoped channel resolution and workflow/webhook child loads. Prove constant SQL counts on the actual endpoints, including visibility-filtered totals. Known N+1 paths remain.
3. Run schema/assignment diagnostics against a representative consistent backup; define discovery/unregister semantics. Prove row equivalence, fault rollback, legacy upgrades and FK integrity before any bridge replacement.
4. Measure production-like claim/write amplification, retention growth, API and worker latency before replacing indexes or pool settings. No production speedup, final rollout, or rollback under live traffic has been verified.
