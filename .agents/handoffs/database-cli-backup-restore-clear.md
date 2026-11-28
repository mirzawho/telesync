---
task_id: database-cli-backup-restore-clear
title: Add CLI commands to back up, restore, and clear the SQLite database
status: VERIFYING
created: 2026-11-26
updated: 2026-11-26
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-26)
---

# Add CLI commands to back up, restore, and clear the SQLite database

## A. Metadata

Approved for implementation by the user on 2026-11-26. Implementation outcomes
and remaining regression status are recorded in §J.

## B. Requirements

### Problem

The hand-parsed CLI has no database maintenance command; `App.Run` reports
`database` as unknown. Operators currently have no supported CLI path to create a
consistent backup, restore one, or clear database records.

### Desired behavior

Proposed CLI:

```text
telesync database backup <destination> [--config <path>]
telesync database restore <backup> --yes [--config <path>]
telesync database delete --yes [--config <path>]
```

The database is the configured `<runtime.data_dir>/channels.db`.

The user clarified that **delete means clear data while preserving the database
file and schema**, not remove the database file. The proposed delete operation
clears all application rows while retaining schema and migration metadata. It
does not remove state stored outside SQLite (for example, files in the session,
peer-cache, or avatar-cache directories); user/account rows in SQLite are
removed, so administrators may need to be recreated with `telesync admin`.

The user approved this command spelling and safety contract by approving this
handoff: restore/delete require `--yes`, and backup refuses an existing
destination.

### Acceptance criteria

- [x] Help and CLI documentation list backup, restore, and delete, including the
  configured database path and destructive-action confirmation.
- [x] Backup creates a readable, SQLite-consistent snapshot with private file
  permissions, leaves the live database unchanged, and does not overwrite an
  existing destination.
- [x] Restore requires `--yes`, replaces the configured database from a valid
  backup, and leaves the current database untouched when the backup is invalid.
- [x] Delete requires `--yes`, clears application rows, preserves the database
  file and applied schema version, and leaves external files untouched.
- [x] All operations refuse to run while the daemon owns the persistence lock.
- [x] Usage errors return exit code 2; operational and lock errors return 1.

### Out of scope

- HTTP/API, OpenAPI, panel, schema, or migration changes.
- Deleting session, peer-cache, or avatar-cache files.
- Clearing data automatically on daemon startup or automatically backing up
  before a restore/delete.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `internal/cli/cli.go` | Hand-parsed top-level command dispatch and help text. |
| `internal/cli/database.go` | Database command parsing, config resolution, lock enforcement, and operation dispatch. |
| `internal/cli/runtime.go` | Shared config path resolution and config loading. |
| `internal/cli/admin.go` | Existing config-aware one-shot CLI pattern; resolves the DB path from `runtime.data_dir`. |
| `internal/cli/admin_test.go` | External-package CLI tests and configured database-path assertion. |
| `internal/cli/database_test.go` | CLI behavior tests for the approved command contract. |
| `internal/appconfig/config.go` | Resolves `runtime.data_dir` relative to the config file; default is `data/db`. |
| `internal/channelstore/maintenance.go` | SQLite snapshot, staged restore, and transactional clear operations. |
| `internal/channelstore/maintenance_test.go` | Storage-level backup/restore/clear safety tests. |
| `internal/channelstore/store.go` | SQLite open/close, WAL, migrations, path and file-mode behavior. |
| `internal/channelstore/migrate.go` | Append-only schema migrations and `schema_version`. |
| `internal/daemonlock/lock_unix.go` | Non-blocking exclusive lock for the persistence directory. |
| `cmd/telesync/runtime.go` | Daemon acquires the persistence lock before opening SQLite. |
| `README.md`, `docs/RUNTIME.md` | Existing CLI command tables and runtime command documentation. |

### Symbols and contracts

- `(*cli.App).Run(ctx, args)` — dispatches commands and returns process exit
  codes; no command framework is used.
- `(*cli.App).loadConfigPath(explicit)` — resolves `--config`,
  `TELESYNC_CONFIG`, or the default config path, then loads the validated
  configuration.
- `appconfig.Config.Runtime.DataDir` — absolute configured data directory;
  `channels.db` is joined beneath it.
- `channelstore.Open(path, opts)` — opens SQLite, creates the parent directory,
  enables WAL/foreign keys, applies pending migrations, and restricts the DB file
  to `0600`.
- `daemonlock.Acquire(path)` — takes a non-blocking exclusive lock; a daemon
  holds `<runtime.data_dir>/daemon.lock` for its lifetime.

### Dependencies and call paths

- `App.Run` → command-specific CLI handler → `loadConfigPath` →
  `Config.Runtime.DataDir/channels.db`.
- `runDaemon` → `daemonlock.Acquire(data_dir/daemon.lock)` →
  `channelstore.Open(data_dir/channels.db)`.
- Database maintenance commands take the same lock for the entire
  operation, so backup/restore/clear cannot race the daemon's SQLite use.

### Graphify findings

- Initial saved graph was stale against the heavily modified working tree.
  `graph_stats` is not available in this session, and the installed CLI has no
  `stats` command. A fallback read of `graph.json` found 11,333 nodes and 45,611
  links.
- Ran `graphify update . --no-cluster` to refresh code extraction. The final
  code-only graph contains 12,408 nodes and 57,031 links. Targeted Graphify
  queries surfaced `App`, `runAdmin`, `runDaemon`, `daemonlock.Acquire`,
  `channelstore.Open`, and the CLI/database test files; relevant behavior was
  verified against source.
- This graph reflects the current dirty worktree, not a clean checkout of
  `baseline_commit`. Semantic extraction for changed documentation was not run.
  The graph refresh created/updated `graphify-out/` files and cache entries;
  these working-tree changes are not feature implementation.

### Constraints that apply

- Follow behavior-first Go TDD and the `.agents/workflows/implement-handoff.md`
  approval gate.
- Preserve the daemon's existing lock discipline, SQLite WAL behavior, private
  file permissions, and append-only migration history.
- Use the existing CLI/config patterns; no command framework dependency.
- CLI-only change: no OpenAPI contract work is indicated.
- The working tree contains extensive pre-existing changes. Preserve them and
  keep implementation scope limited to this handoff.

### Risks / limitations

- Restore validates the SQLite integrity and foreign-key state, rejects an
  unsupported schema version, migrates only a staged copy, checkpoints it, and
  atomically replaces the configured file while parking old SQLite sidecars.
- Configuration uses the existing `loadConfigPath`/`appconfig.Load` behavior,
  including full configuration validation; this matches `telesync admin`.
- Delete output explicitly says that only SQLite records were cleared and
  external session/cache files were left untouched.

## D. Implementation plan

1. **`internal/cli/cli.go` and new `internal/cli/database.go`** — register the
   `database` command, parse `backup <destination>`, `restore <backup> --yes`,
   `delete --yes`, and `--config`; show specific usage errors and list the
   commands in help.
2. **`internal/channelstore/` maintenance helpers** — provide SQLite-aware
   snapshot/restore and transactional clear operations. Do not raw-copy a live
   WAL database. Stage and validate restore input before replacing the target;
   preserve the schema and `schema_version` when clearing.
3. **`internal/cli/database.go`** — resolve the configured path and acquire
   `daemonlock.Acquire(filepath.Join(dataDir, "daemon.lock"))` for the complete
   operation. Keep errors visible and avoid printing secret/config values.
4. **Tests** — retain the new CLI tests in `internal/cli/database_test.go`; add
   storage-level tests for consistency, invalid inputs, atomicity, permissions,
   and clear-all behavior if maintenance helpers are introduced. Fix the tests
   only if a genuine test defect is found and record that deviation.
5. **`README.md` and `docs/RUNTIME.md`** — document command syntax, configured
   database location, restore/delete confirmation, and that delete clears SQLite
   rows without removing external session/cache files.
6. **Validate** — run the focused CLI and channelstore tests, then the relevant
   broader Go tests/build/vet and `gofmt`/`git diff --check`; record actual
   outcomes, including unrelated dirty-tree failures.

### Must not change

- Existing daemon/worker/auth behavior or the daemon's locking lifetime.
- Applied database migrations or non-database persistence directories.
- HTTP/API/OpenAPI and frontend contracts.
- Unrelated dirty-tree edits.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/cli/database_test.go` | `TestDatabaseBackupCreatesPrivateReadableSnapshot` | Backup is readable/private and leaves source data intact. | PASS | `go test ./internal/cli -run TestDatabase -count=1` |
| `internal/cli/database_test.go` | `TestDatabaseBackupDoesNotOverwriteExistingDestination` | Existing backup destination is preserved. | PASS | same |
| `internal/cli/database_test.go` | `TestDatabaseRestoreRequiresConfirmationAndReplacesConfiguredDatabase` | Confirmation gate and successful restore. | PASS | same |
| `internal/cli/database_test.go` | `TestDatabaseRestoreRejectsInvalidBackupWithoutChangingCurrentDatabase` | Invalid backup does not modify the live DB. | PASS | same |
| `internal/cli/database_test.go` | `TestDatabaseDeleteClearsRowsAndKeepsDatabaseAndExternalFiles` | Clears all app tables but preserves file/schema-independent external state. | PASS | same |
| `internal/cli/database_test.go` | `TestDatabaseCommandsRefuseWhileDaemonOwnsPersistenceLock` | Backup, restore, and delete refuse while daemon lock is held. | PASS | same |
| `internal/cli/database_test.go` | `TestDatabaseDeletePreservesAppliedSchemaVersion` | Clear operation retains migration version. | PASS | same |
| `internal/cli/database_test.go` | `TestDatabaseHelpListsMaintenanceCommands` | Help includes all three CLI verbs. | PASS | same |
| `internal/cli/database_test.go` | `TestDatabaseInvalidSyntaxReturnsUsageError` | Invalid syntax returns exit code 2. | PASS | same |
| `internal/channelstore/maintenance_test.go` | `TestBackupDatabaseCreatesPrivateSQLiteSnapshotWithoutChangingSource` | WAL-aware snapshot, mode 0600, source unchanged, no overwrite. | PASS | `go test ./internal/cli ./internal/channelstore -count=1` |
| `internal/channelstore/maintenance_test.go` | `TestRestoreDatabaseReplacesTargetAndRejectsInvalidSourceAtomically` | Staged restore, invalid-source atomicity, sidecar cleanup, mode 0600. | PASS | same |
| `internal/channelstore/maintenance_test.go` | `TestStoreClearEmptiesApplicationTablesAndPreservesSchemaVersion` | Transactional clear empties application tables and preserves schema version. | PASS | same |

## F. Red-phase evidence

- Command: `go test ./internal/cli -run TestDatabase -count=1`
- Exit code: `1`
- Result: package compiled; all eight new tests reached assertions and failed
  because the unchanged CLI reports `unknown command "database"` (the help test
  reports that none of the proposed command forms appear).
- Failure excerpt:
  ```text
  --- FAIL: TestDatabaseBackupCreatesPrivateReadableSnapshot
      database_test.go:125: exit = 2, stderr = unknown command "database"
  --- FAIL: TestDatabaseHelpListsMaintenanceCommands
      database_test.go:296: help does not mention "telesync database backup"
  ```
- Why this is a genuine Red:
  - Backup/restore/delete assertions require new behavior absent from the current
    CLI; the test package compiles and test fixtures create real SQLite data.
  - The help assertion verifies the proposed command surface is absent.
- Environment/unrelated failures: none encountered in this targeted run.

## G. Implementation instructions

1. Verify the user explicitly approved this handoff by name. Otherwise stop.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this file, and
   `.agents/skills/tdd-go/SKILL.md`.
3. Re-run the Red command in §F against the current working tree and compare
   with this evidence. Preserve unrelated dirty files.
4. Implement §D in order; do not change the intended clear-data behavior without
   recording the reason and getting owner input where necessary.
5. Run §H validation and record actual outcomes in §I and §J.

## H. Validation

- Targeted: `go test ./internal/cli -run TestDatabase -count=1`
- Storage regression (if storage helpers are added): `go test ./internal/channelstore -count=1`
- Regression: `go test ./...`
- Static: `gofmt -l .`, `go vet ./...`, `go build ./...`, and
  `git diff --check`.
- Done when all acceptance criteria in §B pass, targeted/regression checks are
  recorded, and this handoff documents unrelated failures honestly.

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

- Implemented `telesync database backup|restore|delete`, command parsing,
  confirmation/usage errors, configured database path resolution, and
  persistence-lock enforcement in `internal/cli/database.go`. Added SQLite-aware
  backup snapshots, validated staged restore with migrations and sidecar-safe
  atomic replacement, and transactional row clearing in
  `internal/channelstore/maintenance.go`. Updated `README.md` and
  `docs/RUNTIME.md`.
- PASS: `go test ./internal/cli -run TestDatabase -count=1`;
  `go test ./internal/cli ./internal/channelstore -count=1`;
  `go vet ./...`; `go build ./...`; `git diff --check`. All Go files changed for
  this handoff are gofmt-clean.
- `gofmt -l .` reports six unrelated existing files:
  `.claude/worktrees/full-message-replacement-api-b6e9bd/internal/rpc/rpc.go`,
  `internal/channelstore/channel_creation_operations.go`,
  `internal/channelstore/message_edit_operations.go`,
  `internal/editing/service_test.go`,
  `internal/gateway/authz_test_helpers_test.go`, and
  `internal/gateway/gateway_test.go`.
- `go test ./...` remains red in the dirty tree: `cmd/telesync` direct-send
  worker-unavailable test; `docs` local-channel OpenAPI route assertions;
  `internal/automation/webhooks` account-field expectation; numerous
  `internal/gateway` authorization, route, automation, channel, send, publish,
  and stats tests; and `internal/gotdclient` sticker destination readback.
  `internal/cli` and `internal/channelstore` both pass their full package suites.
  These broad failures are outside this handoff's changed behavior and are not
  proven baseline.
- Existing worktree edits in `README.md`, `docs/RUNTIME.md`,
  `internal/channelstore/store.go`, `internal/channelstore/migrate.go`,
  `internal/appconfig/config.go`, and `cmd/telesync/runtime.go` were preserved;
  this task only added documentation in the relevant sections and did not alter
  the existing store/migration/runtime/config edits. No commit or push.
