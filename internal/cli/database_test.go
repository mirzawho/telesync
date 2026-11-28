package cli_test

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mirza/telesync/internal/channelstore"
	"github.com/mirza/telesync/internal/cli"
	"github.com/mirza/telesync/internal/daemonlock"
)

type databaseCLI struct {
	configPath string
	database   string
	env        map[string]string
	stdout     bytes.Buffer
	stderr     bytes.Buffer
}

func newDatabaseCLI(t *testing.T) *databaseCLI {
	t.Helper()
	configPath, env := writeRuntimeConfig(t, officialClient)
	return &databaseCLI{
		configPath: configPath,
		database:   filepath.Join(filepath.Dir(configPath), "data", "db", "channels.db"),
		env:        env,
	}
}

func (h *databaseCLI) run(args ...string) int {
	deps := cli.Deps{
		Lookup: func(k string) string { return h.env[k] },
		Stdout: &h.stdout,
		Stderr: &h.stderr,
	}
	args = append(args, "--config", h.configPath)
	return cli.New(deps).Run(context.Background(), args)
}

type databaseSeed struct {
	username string
	category string
	title    string
	channel  int64
}

func seedDatabase(t *testing.T, path string, seed databaseSeed) {
	t.Helper()
	store, err := channelstore.Open(path, channelstore.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := store.CreateUser(ctx, "Database Test User", seed.username, "test-hash", true); err != nil {
		_ = store.Close()
		t.Fatal(err)
	}
	if _, err := store.CreateCategory(ctx, seed.category, "database CLI test"); err != nil {
		_ = store.Close()
		t.Fatal(err)
	}
	if _, err := store.Upsert(ctx, channelstore.Channel{
		ClientKey:        "official",
		ChannelID:        seed.channel,
		PeerType:         channelstore.PeerChannel,
		Title:            seed.title,
		MembershipStatus: channelstore.StatusMember,
	}); err != nil {
		_ = store.Close()
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
}

func assertSeed(t *testing.T, path string, seed databaseSeed, want bool) {
	t.Helper()
	store, err := channelstore.Open(path, channelstore.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	ctx := context.Background()
	_, userFound, err := store.UserByUsername(ctx, seed.username)
	if err != nil {
		t.Fatal(err)
	}
	_, channelFound, err := store.Get(ctx, "official", seed.channel)
	if err != nil {
		t.Fatal(err)
	}
	categories, _, err := store.ListCategories(ctx, channelstore.ListQuery{Page: 1, PerPage: 20})
	if err != nil {
		t.Fatal(err)
	}
	categoryFound := false
	for _, category := range categories {
		if category.Name == seed.category {
			categoryFound = true
			break
		}
	}
	if userFound != want || channelFound != want || categoryFound != want {
		t.Fatalf("seed presence at %q: user=%v channel=%v category=%v; want %v",
			path, userFound, channelFound, categoryFound, want)
	}
}

func TestDatabaseBackupCreatesPrivateReadableSnapshot(t *testing.T) {
	h := newDatabaseCLI(t)
	seed := databaseSeed{username: "source_user", category: "Source", title: "Source channel", channel: 9101}
	seedDatabase(t, h.database, seed)
	backup := filepath.Join(t.TempDir(), "backup.db")

	if code := h.run("database", "backup", backup); code != 0 {
		t.Fatalf("exit = %d, stderr = %s", code, h.stderr.String())
	}
	info, err := os.Stat(backup)
	if err != nil {
		t.Fatalf("backup was not created: %v", err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Errorf("backup permissions = %04o, want 0600", got)
	}
	assertSeed(t, backup, seed, true)
	assertSeed(t, h.database, seed, true)
	if !strings.Contains(strings.ToLower(h.stdout.String()), "backup") {
		t.Fatalf("success output does not identify the backup: %s", h.stdout.String())
	}
}

func TestDatabaseBackupDoesNotOverwriteExistingDestination(t *testing.T) {
	h := newDatabaseCLI(t)
	seedDatabase(t, h.database, databaseSeed{
		username: "existing_user", category: "Existing", title: "Existing channel", channel: 9151,
	})
	backup := filepath.Join(t.TempDir(), "backup.db")
	original := []byte("keep the existing destination")
	if err := os.WriteFile(backup, original, 0o600); err != nil {
		t.Fatal(err)
	}

	if code := h.run("database", "backup", backup); code != 1 {
		t.Fatalf("backup to existing destination exit = %d, want 1; stderr = %s", code, h.stderr.String())
	}
	data, err := os.ReadFile(backup)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, original) {
		t.Fatal("backup overwrote the existing destination")
	}
}

func TestDatabaseRestoreRequiresConfirmationAndReplacesConfiguredDatabase(t *testing.T) {
	h := newDatabaseCLI(t)
	original := databaseSeed{username: "original_user", category: "Original", title: "Original channel", channel: 9201}
	replacement := databaseSeed{username: "restored_user", category: "Restored", title: "Restored channel", channel: 9202}
	seedDatabase(t, h.database, original)

	source := filepath.Join(t.TempDir(), "source.db")
	seedDatabase(t, source, replacement)
	backup := filepath.Join(t.TempDir(), "restore.db")
	copyDatabaseFile(t, source, backup)
	assertSeed(t, backup, replacement, true)

	if code := h.run("database", "restore", backup); code != 2 {
		t.Fatalf("restore without --yes exit = %d, want usage error; stderr = %s", code, h.stderr.String())
	}
	assertSeed(t, h.database, original, true)

	if code := h.run("database", "restore", backup, "--yes"); code != 0 {
		t.Fatalf("restore exit = %d, stderr = %s", code, h.stderr.String())
	}
	assertSeed(t, h.database, original, false)
	assertSeed(t, h.database, replacement, true)
	if !strings.Contains(strings.ToLower(h.stdout.String()), "restor") {
		t.Fatalf("success output does not identify the restore: %s", h.stdout.String())
	}
}

func TestDatabaseRestoreRejectsInvalidBackupWithoutChangingCurrentDatabase(t *testing.T) {
	h := newDatabaseCLI(t)
	original := databaseSeed{username: "safe_user", category: "Keep", title: "Keep channel", channel: 9251}
	seedDatabase(t, h.database, original)
	invalidBackup := filepath.Join(t.TempDir(), "not-a-database.db")
	if err := os.WriteFile(invalidBackup, []byte("not a SQLite database"), 0o600); err != nil {
		t.Fatal(err)
	}

	if code := h.run("database", "restore", invalidBackup, "--yes"); code != 1 {
		t.Fatalf("restore invalid backup exit = %d, want 1; stderr = %s", code, h.stderr.String())
	}
	assertSeed(t, h.database, original, true)
}

func TestDatabaseDeleteClearsRowsAndKeepsDatabaseAndExternalFiles(t *testing.T) {
	h := newDatabaseCLI(t)
	seed := databaseSeed{username: "delete_user", category: "Delete me", title: "Delete channel", channel: 9301}
	seedDatabase(t, h.database, seed)
	externalState := filepath.Join(filepath.Dir(h.configPath), "data", "sessions", "keep-session.box")
	if err := os.MkdirAll(filepath.Dir(externalState), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(externalState, []byte("external session state"), 0o600); err != nil {
		t.Fatal(err)
	}

	if code := h.run("database", "delete"); code != 2 {
		t.Fatalf("delete without --yes exit = %d, want usage error; stderr = %s", code, h.stderr.String())
	}
	assertSeed(t, h.database, seed, true)

	if code := h.run("database", "delete", "--yes"); code != 0 {
		t.Fatalf("delete exit = %d, stderr = %s", code, h.stderr.String())
	}
	if _, err := os.Stat(h.database); err != nil {
		t.Fatalf("delete removed the database file instead of clearing its records: %v", err)
	}
	assertSeed(t, h.database, seed, false)
	assertApplicationDataEmpty(t, h.database)
	if _, err := os.Stat(externalState); err != nil {
		t.Fatalf("database delete changed external session state: %v", err)
	}
	if !strings.Contains(strings.ToLower(h.stdout.String()), "clear") &&
		!strings.Contains(strings.ToLower(h.stdout.String()), "delete") {
		t.Fatalf("success output does not identify the data deletion: %s", h.stdout.String())
	}
}

func TestDatabaseCommandsRefuseWhileDaemonOwnsPersistenceLock(t *testing.T) {
	h := newDatabaseCLI(t)
	seed := databaseSeed{username: "locked_user", category: "Locked", title: "Locked channel", channel: 9401}
	seedDatabase(t, h.database, seed)
	backup := filepath.Join(t.TempDir(), "locked-backup.db")
	if err := channelstore.BackupDatabase(context.Background(), h.database, backup); err != nil {
		t.Fatal(err)
	}
	lock, err := daemonlock.Acquire(filepath.Join(filepath.Dir(h.database), "daemon.lock"))
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()

	commands := [][]string{
		{"database", "backup", filepath.Join(t.TempDir(), "other-backup.db")},
		{"database", "restore", backup, "--yes"},
		{"database", "delete", "--yes"},
	}
	for _, args := range commands {
		h.stderr.Reset()
		if code := h.run(args...); code != 1 {
			t.Errorf("%v while daemon is active exit = %d, want 1; stderr = %s",
				args, code, h.stderr.String())
		}
		if !strings.Contains(strings.ToLower(h.stderr.String()), "persistence") {
			t.Errorf("%v stderr does not explain the active daemon lock: %s", args, h.stderr.String())
		}
	}
	assertSeed(t, h.database, seed, true)
}

func copyDatabaseFile(t *testing.T, source, destination string) {
	t.Helper()
	data, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(destination, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestDatabaseDeletePreservesAppliedSchemaVersion(t *testing.T) {
	h := newDatabaseCLI(t)
	seed := databaseSeed{username: "schema_user", category: "Schema", title: "Schema channel", channel: 9501}
	seedDatabase(t, h.database, seed)
	before := schemaVersion(t, h.database)

	if code := h.run("database", "delete", "--yes"); code != 0 {
		t.Fatalf("delete exit = %d, stderr = %s", code, h.stderr.String())
	}
	if after := schemaVersion(t, h.database); after != before {
		t.Fatalf("schema version after delete = %d, want unchanged %d", after, before)
	}
}

func TestDatabaseHelpListsMaintenanceCommands(t *testing.T) {
	var stdout, stderr bytes.Buffer
	app := cli.New(cli.Deps{Stdout: &stdout, Stderr: &stderr})
	if code := app.Run(context.Background(), []string{"help"}); code != 0 {
		t.Fatalf("help exit = %d, stderr = %s", code, stderr.String())
	}
	for _, want := range []string{
		"telesync database backup",
		"telesync database restore",
		"telesync database delete",
	} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("help does not mention %q:\n%s", want, stdout.String())
		}
	}
}

func TestDatabaseInvalidSyntaxReturnsUsageError(t *testing.T) {
	for _, args := range [][]string{
		{"database"},
		{"database", "unknown"},
		{"database", "backup"},
		{"database", "backup", "snapshot.db", "--yes"},
		{"database", "restore", "snapshot.db"},
		{"database", "delete", "unexpected", "--yes"},
		{"database", "delete", "--yes", "--unknown"},
	} {
		t.Run(strings.Join(args, "_"), func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			app := cli.New(cli.Deps{Stdout: &stdout, Stderr: &stderr})
			if code := app.Run(context.Background(), args); code != 2 {
				t.Errorf("Run(%v) exit = %d, want usage error 2; stderr = %s", args, code, stderr.String())
			}
		})
	}
}

func schemaVersion(t *testing.T, path string) int {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+url.PathEscape(path)+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var version int
	if err := db.QueryRow(`SELECT COALESCE(MAX(version), 0) FROM schema_version`).Scan(&version); err != nil {
		t.Fatal(fmt.Errorf("read schema version: %w", err))
	}
	return version
}

func assertApplicationDataEmpty(t *testing.T, path string) {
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
	var tables []string
	for rows.Next() {
		var table string
		if err := rows.Scan(&table); err != nil {
			_ = rows.Close()
			t.Fatal(err)
		}
		tables = append(tables, table)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		t.Fatal(err)
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	for _, table := range tables {
		var count int
		query := fmt.Sprintf(`SELECT COUNT(*) FROM "%s"`, strings.ReplaceAll(table, `"`, `""`))
		if err := db.QueryRow(query).Scan(&count); err != nil {
			t.Fatalf("count rows in %s: %v", table, err)
		}
		if count != 0 {
			t.Errorf("table %s still contains %d application rows", table, count)
		}
	}
}
