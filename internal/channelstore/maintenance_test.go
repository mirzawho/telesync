package channelstore_test

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mirza/telesync/internal/channelstore"
)

func TestBackupDatabaseCreatesPrivateSQLiteSnapshotWithoutChangingSource(t *testing.T) {
	ctx := context.Background()
	source := filepath.Join(t.TempDir(), "source.db")
	store, err := channelstore.Open(source, channelstore.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateUser(ctx, "Backup User", "backup-user", "hash", true); err != nil {
		_ = store.Close()
		t.Fatal(err)
	}
	if _, err := os.Stat(source + "-wal"); err != nil {
		_ = store.Close()
		t.Fatalf("committed writes are not in an active WAL: %v", err)
	}
	before, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	backup := filepath.Join(t.TempDir(), "backup.db")

	if err := channelstore.BackupDatabase(ctx, source, backup); err != nil {
		t.Fatalf("BackupDatabase: %v", err)
	}
	info, err := os.Stat(backup)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("backup mode = %04o, want 0600", got)
	}
	snapshot, err := channelstore.Open(backup, channelstore.Options{})
	if err != nil {
		t.Fatalf("open backup: %v", err)
	}
	if _, ok, err := snapshot.UserByUsername(ctx, "backup-user"); err != nil || !ok {
		_ = snapshot.Close()
		t.Fatalf("backup user present = %v, err = %v", ok, err)
	}
	if err := snapshot.Close(); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Fatal("backup modified the source database file")
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	originalBackup, err := os.ReadFile(backup)
	if err != nil {
		t.Fatal(err)
	}
	if err := channelstore.BackupDatabase(ctx, source, backup); err == nil {
		t.Fatal("BackupDatabase overwrote an existing destination")
	}
	afterRejectedBackup, err := os.ReadFile(backup)
	if err != nil {
		t.Fatal(err)
	}
	if string(afterRejectedBackup) != string(originalBackup) {
		t.Fatal("rejected backup changed the existing destination")
	}
}

func TestRestoreDatabaseReplacesTargetAndRejectsInvalidSourceAtomically(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	target := filepath.Join(dir, "channels.db")
	targetStore := openMaintenanceStore(t, target)
	if _, err := targetStore.CreateUser(ctx, "Original User", "original-user", "hash", true); err != nil {
		_ = targetStore.Close()
		t.Fatal(err)
	}
	if err := targetStore.Close(); err != nil {
		t.Fatal(err)
	}

	source := filepath.Join(t.TempDir(), "source.db")
	sourceStore := openMaintenanceStore(t, source)
	if _, err := sourceStore.CreateUser(ctx, "Restored User", "restored-user", "hash", true); err != nil {
		_ = sourceStore.Close()
		t.Fatal(err)
	}
	if err := sourceStore.Close(); err != nil {
		t.Fatal(err)
	}
	backup := filepath.Join(t.TempDir(), "backup.db")
	if err := channelstore.BackupDatabase(ctx, source, backup); err != nil {
		t.Fatal(err)
	}
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		if err := os.WriteFile(target+suffix, []byte("stale sidecar"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	if err := channelstore.RestoreDatabase(ctx, target, backup); err != nil {
		t.Fatalf("RestoreDatabase: %v", err)
	}
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		if _, err := os.Stat(target + suffix); !os.IsNotExist(err) {
			t.Errorf("obsolete SQLite sidecar %q remains: %v", suffix, err)
		}
	}
	if info, err := os.Stat(target); err != nil {
		t.Fatal(err)
	} else if got := info.Mode().Perm(); got != 0o600 {
		t.Errorf("restored database mode = %04o, want 0600", got)
	}
	assertMaintenanceUser(t, target, "original-user", false)
	assertMaintenanceUser(t, target, "restored-user", true)

	invalidBackup := filepath.Join(t.TempDir(), "invalid.db")
	if err := os.WriteFile(invalidBackup, []byte("not a SQLite database"), 0o600); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if err := channelstore.RestoreDatabase(ctx, target, invalidBackup); err == nil {
		t.Fatal("RestoreDatabase accepted an invalid SQLite backup")
	}
	after, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Fatal("failed restore modified the current database")
	}
	assertMaintenanceUser(t, target, "restored-user", true)
}

func TestStoreClearEmptiesApplicationTablesAndPreservesSchemaVersion(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "channels.db")
	store := openMaintenanceStore(t, path)
	if _, err := store.CreateUser(ctx, "Clear User", "clear-user", "hash", true); err != nil {
		_ = store.Close()
		t.Fatal(err)
	}
	if _, err := store.CreateCategory(ctx, "Clear Category", "clear test"); err != nil {
		_ = store.Close()
		t.Fatal(err)
	}
	if _, err := store.Upsert(ctx, channelstore.Channel{
		ClientKey: "official", ChannelID: 12345, PeerType: channelstore.PeerChannel,
		Title: "Clear Channel", MembershipStatus: channelstore.StatusMember,
	}); err != nil {
		_ = store.Close()
		t.Fatal(err)
	}
	before, err := store.SchemaVersion(ctx)
	if err != nil {
		_ = store.Close()
		t.Fatal(err)
	}

	if err := store.Clear(ctx); err != nil {
		_ = store.Close()
		t.Fatalf("Clear: %v", err)
	}
	after, err := store.SchemaVersion(ctx)
	if err != nil {
		_ = store.Close()
		t.Fatal(err)
	}
	if after != before {
		_ = store.Close()
		t.Fatalf("schema version after Clear = %d, want %d", after, before)
	}
	if _, ok, err := store.UserByUsername(ctx, "clear-user"); err != nil || ok {
		_ = store.Close()
		t.Fatalf("cleared user present = %v, err = %v", ok, err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	assertNoApplicationRows(t, path)
}

func openMaintenanceStore(t *testing.T, path string) *channelstore.Store {
	t.Helper()
	store, err := channelstore.Open(path, channelstore.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func assertMaintenanceUser(t *testing.T, path, username string, want bool) {
	t.Helper()
	store := openMaintenanceStore(t, path)
	defer store.Close()
	_, found, err := store.UserByUsername(context.Background(), username)
	if err != nil {
		t.Fatal(err)
	}
	if found != want {
		t.Fatalf("user %q present = %v, want %v", username, found, want)
	}
}

func assertNoApplicationRows(t *testing.T, path string) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+url.PathEscape(path)+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rows, err := db.Query(`
SELECT name FROM sqlite_master
WHERE type = 'table' AND name NOT LIKE 'sqlite_%' AND name <> 'schema_version'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var table string
		if err := rows.Scan(&table); err != nil {
			t.Fatal(err)
		}
		query := `SELECT COUNT(*) FROM "` + strings.ReplaceAll(table, `"`, `""`) + `"`
		var count int
		if err := db.QueryRow(query).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Errorf("table %s still has %d rows", table, count)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}
