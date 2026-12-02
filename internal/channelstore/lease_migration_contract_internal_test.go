package channelstore

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

// This exercises the real Go migration runner, not a copy of its SQL.
func TestContractLeaseMigrationFromPopulatedV39(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "migration.db")+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	s := &Store{db: db, now: time.Now}
	if _, err := db.ExecContext(ctx, `CREATE TABLE schema_version(version INTEGER NOT NULL, applied_at TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	for _, m := range migrations {
		if m.version > 39 {
			break
		}
		if err := s.applyMigration(ctx, m); err != nil {
			t.Fatalf("migration %d: %v", m.version, err)
		}
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO users(id,fullname,username,password_hash,created_at,updated_at)
		VALUES (1,'Fixture','fixture','hash','2026-01-01','2026-01-01')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO telegram_accounts
		(id,owner_user_id,server_key,network_type,status,created_at,updated_at)
		VALUES ('fixture-account',1,'official','telegram','connected','2026-01-01','2026-01-01')`); err != nil {
		t.Fatal(err)
	}
	for i, status := range []string{"pending", "processing", "retry_wait", "succeeded", "failed", "cancelled"} {
		if _, err := db.ExecContext(ctx, `INSERT INTO automation_jobs
			(event_id,job_type,target_id,status,attempt_count,max_attempts,available_at,created_at,updated_at,account_id,owner_user_id)
			VALUES (?, 'telegram_message_send', ?, ?, 1, 5, '2026-01-01', '2026-01-01', '2026-01-01','fixture-account',1)`,
			status, i+1, status); err != nil {
			t.Fatal(err)
		}
	}
	before := schemaObjects(t, db)
	beforeJobs := migrationJobs(t, db)
	if err := s.migrate(ctx); err != nil {
		t.Fatalf("upgrade: %v", err)
	}
	if version, err := s.SchemaVersion(ctx); err != nil || version != 40 {
		t.Fatalf("version=%d err=%v, want 40", version, err)
	}
	if got := schemaObjects(t, db); got != before {
		t.Fatalf("indexes or triggers changed:\nbefore %s\nafter %s", before, got)
	}
	if got := migrationJobs(t, db); got != beforeJobs {
		t.Fatalf("queue records changed:\nbefore %s\nafter %s", beforeJobs, got)
	}
	var count int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM automation_jobs WHERE lease_token='' AND lease_generation=0`).Scan(&count); err != nil || count != 6 {
		t.Fatalf("rows with legacy defaults=%d err=%v", count, err)
	}
	rows, err := db.QueryContext(ctx, `PRAGMA foreign_key_check`)
	if err != nil {
		t.Fatal(err)
	}
	if rows.Next() {
		rows.Close()
		t.Fatal("foreign-key violations")
	}
	rows.Close()
	var integrity string
	if err := db.QueryRowContext(ctx, `PRAGMA integrity_check`).Scan(&integrity); err != nil || integrity != "ok" {
		t.Fatalf("integrity=%q err=%v", integrity, err)
	}
	// A processing row that predates tokens is never automatically replayed.
	// Its persisted quarantine is exercised by TestContractQuarantineSurvivesRestart.
	var status string
	if err := db.QueryRowContext(ctx, `SELECT status FROM automation_jobs WHERE event_id='processing'`).Scan(&status); err != nil || status != "processing" {
		t.Fatalf("legacy processing state=%q err=%v", status, err)
	}
}

func migrationJobs(t *testing.T, db *sql.DB) string {
	t.Helper()
	rows, err := db.Query(`SELECT id, event_id, job_type, target_id, status,
		attempt_count, max_attempts, available_at, created_at, updated_at,
		COALESCE(account_id,''), COALESCE(owner_user_id,0)
		FROM automation_jobs ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out string
	for rows.Next() {
		var id, target, attempt, max, owner int
		var event, kind, status, available, created, updated, account string
		if err := rows.Scan(&id, &event, &kind, &target, &status, &attempt, &max, &available, &created, &updated, &account, &owner); err != nil {
			t.Fatal(err)
		}
		out += fmt.Sprintf("%d:%s:%s:%d:%s:%d:%d:%s:%s:%s:%s:%d\n",
			id, event, kind, target, status, attempt, max, available, created, updated, account, owner)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func schemaObjects(t *testing.T, db *sql.DB) string {
	t.Helper()
	rows, err := db.Query(`SELECT type || ':' || name || ':' || sql FROM sqlite_master
		WHERE type IN ('index','trigger') AND sql IS NOT NULL ORDER BY type,name`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatal(err)
		}
		out += line + "\n"
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestContractLeaseMigrationFailureRollsBack(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "rollback.db")+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	s := &Store{db: db, now: time.Now}
	if _, err := db.ExecContext(ctx, `CREATE TABLE schema_version(version INTEGER NOT NULL, applied_at TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	for _, m := range migrations {
		if m.version > 39 {
			break
		}
		if err := s.applyMigration(ctx, m); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO automation_jobs
		(event_id,job_type,target_id,status,attempt_count,max_attempts,available_at,created_at,updated_at)
		VALUES ('rollback-fixture','telegram_message_send',1,'pending',1,5,'2026-01-01','2026-01-01','2026-01-01')`); err != nil {
		t.Fatal(err)
	}
	before := schemaObjects(t, db)
	beforeJobs := migrationJobs(t, db)
	err = s.applyMigration(ctx, migration{version: 40, name: "test injected failure", stmts: []string{
		`ALTER TABLE automation_jobs ADD COLUMN lease_generation INTEGER NOT NULL DEFAULT 0`,
		`SELECT nonexistent_column FROM automation_jobs`,
	}})
	if err == nil {
		t.Fatal("migration with injected error succeeded")
	}
	if version, err := s.SchemaVersion(ctx); err != nil || version != 39 {
		t.Fatalf("version=%d err=%v", version, err)
	}
	if _, err := db.ExecContext(ctx, `SELECT lease_generation FROM automation_jobs`); err == nil {
		t.Fatal("partially applied migration survived rollback")
	}
	if got := schemaObjects(t, db); got != before {
		t.Fatal("rollback changed indexes or triggers")
	}
	if got := migrationJobs(t, db); got != beforeJobs {
		t.Fatal("rollback changed queue records")
	}
}
