package channelstore

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

func TestConnectionTelemetrySamplesPersistAcrossStoreRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "telemetry.db")

	store, err := Open(path, Options{})
	if err != nil {
		t.Fatalf("open store: %v", err)
	}

	var table string
	if err := store.db.QueryRowContext(ctx, `
SELECT name FROM sqlite_master
WHERE type = 'table' AND name = 'connection_telemetry_samples'`).Scan(&table); err != nil {
		_ = store.Close()
		t.Fatalf("connection telemetry table is not installed: %v", err)
	}

	columns := map[string]bool{}
	rows, err := store.db.QueryContext(ctx, `PRAGMA table_info(connection_telemetry_samples)`)
	if err != nil {
		_ = store.Close()
		t.Fatalf("inspect connection telemetry columns: %v", err)
	}
	for rows.Next() {
		var cid, notNull, primaryKey int
		var name, columnType string
		var defaultValue sql.NullString
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &primaryKey); err != nil {
			_ = rows.Close()
			_ = store.Close()
			t.Fatalf("read connection telemetry column: %v", err)
		}
		columns[name] = true
	}
	if err := rows.Close(); err != nil {
		_ = store.Close()
		t.Fatalf("close connection telemetry columns: %v", err)
	}
	for _, name := range []string{"account_id", "sampled_at", "state", "latency_ms", "error_code"} {
		if !columns[name] {
			_ = store.Close()
			t.Errorf("connection telemetry table has no %q column", name)
		}
	}
	for _, name := range []string{
		"owner_user_id", "server_key", "phone_number", "remote_username",
		"endpoint", "last_error", "error_message",
	} {
		if columns[name] {
			_ = store.Close()
			t.Errorf("connection telemetry table must not persist %q", name)
		}
	}
	if t.Failed() {
		_ = store.Close()
		return
	}

	const (
		accountID = "opaque-account-reference"
		sampledAt = "2026-11-26T12:00:00Z"
	)
	if _, err := store.db.ExecContext(ctx, `
INSERT INTO connection_telemetry_samples
	(account_id, sampled_at, state, latency_ms, error_code)
VALUES (?, ?, 'connected', 37, '')`, accountID, sampledAt); err != nil {
		_ = store.Close()
		t.Fatalf("insert connection telemetry sample: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("close store before restart: %v", err)
	}

	reopened, err := Open(path, Options{})
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	defer reopened.Close()

	var gotAt, gotState, gotError string
	var gotLatency int
	if err := reopened.db.QueryRowContext(ctx, `
SELECT sampled_at, state, latency_ms, error_code
FROM connection_telemetry_samples WHERE account_id = ?`, accountID).
		Scan(&gotAt, &gotState, &gotLatency, &gotError); err != nil {
		t.Fatalf("read sample after restart: %v", err)
	}
	if gotAt != sampledAt || gotState != "connected" || gotLatency != 37 || gotError != "" {
		t.Fatalf("sample after restart = (%q, %q, %d, %q)", gotAt, gotState, gotLatency, gotError)
	}
}
