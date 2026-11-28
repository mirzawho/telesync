package channelstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// BackupDatabase creates a private, SQLite-consistent snapshot at destination.
// The destination must not already exist. VACUUM INTO includes committed WAL
// content in the snapshot and leaves the source database unchanged.
func BackupDatabase(ctx context.Context, source, destination string) error {
	source, err := absoluteDatabasePath(source)
	if err != nil {
		return fmt.Errorf("channelstore: backup source: %w", err)
	}
	destination, err = absoluteDatabasePath(destination)
	if err != nil {
		return fmt.Errorf("channelstore: backup destination: %w", err)
	}
	if err := distinctDatabasePaths(source, destination); err != nil {
		return err
	}
	if err := validateDatabase(ctx, source); err != nil {
		return fmt.Errorf("channelstore: validate backup source: %w", err)
	}
	dir := filepath.Dir(destination)
	if info, err := os.Stat(dir); err != nil {
		return fmt.Errorf("channelstore: backup destination directory: %w", err)
	} else if !info.IsDir() {
		return fmt.Errorf("channelstore: backup destination parent %q is not a directory", dir)
	}
	if _, err := os.Lstat(destination); err == nil {
		return fmt.Errorf("channelstore: backup destination %q already exists", destination)
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("channelstore: inspect backup destination: %w", err)
	}

	stage, err := unusedDatabasePath(dir, ".channels-backup-*.db")
	if err != nil {
		return fmt.Errorf("channelstore: stage backup: %w", err)
	}
	defer removeSQLiteFiles(stage)

	if err := vacuumInto(ctx, source, stage, "ro"); err != nil {
		return fmt.Errorf("channelstore: create backup snapshot: %w", err)
	}
	if err := os.Chmod(stage, 0o600); err != nil {
		return fmt.Errorf("channelstore: restrict backup: %w", err)
	}

	// Linking the completed snapshot publishes it without replacing a file
	// created by another process after the earlier existence check.
	if err := os.Link(stage, destination); err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("channelstore: backup destination %q already exists", destination)
		}
		return fmt.Errorf("channelstore: publish backup: %w", err)
	}
	if err := os.Remove(stage); err != nil {
		return fmt.Errorf("channelstore: backup created at %q but temporary snapshot cleanup failed: %w", destination, err)
	}
	return nil
}

// RestoreDatabase replaces target with a validated backup. The source is first
// snapshotted and migrated in a staging file beside the target; only after all
// validation succeeds is the staged database atomically renamed into place.
func RestoreDatabase(ctx context.Context, target, backup string) error {
	target, err := absoluteDatabasePath(target)
	if err != nil {
		return fmt.Errorf("channelstore: restore target: %w", err)
	}
	backup, err = absoluteDatabasePath(backup)
	if err != nil {
		return fmt.Errorf("channelstore: restore backup: %w", err)
	}
	if err := distinctDatabasePaths(target, backup); err != nil {
		return err
	}
	dir := filepath.Dir(target)
	if info, err := os.Stat(dir); err != nil {
		return fmt.Errorf("channelstore: restore target directory: %w", err)
	} else if !info.IsDir() {
		return fmt.Errorf("channelstore: restore target parent %q is not a directory", dir)
	}

	stage, err := unusedDatabasePath(dir, ".channels-restore-*.db")
	if err != nil {
		return fmt.Errorf("channelstore: stage restore: %w", err)
	}
	defer removeSQLiteFiles(stage)

	if err := vacuumInto(ctx, backup, stage, "ro"); err != nil {
		return fmt.Errorf("channelstore: read restore backup: %w", err)
	}
	if err := validateDatabase(ctx, stage); err != nil {
		return fmt.Errorf("channelstore: invalid restore backup: %w", err)
	}

	// Open only the staged copy: this validates and applies any migrations
	// without changing either the source backup or the live database.
	stagedStore, err := Open(stage, Options{})
	if err != nil {
		return fmt.Errorf("channelstore: prepare restored database: %w", err)
	}
	if err := stagedStore.Close(); err != nil {
		return fmt.Errorf("channelstore: close staged restore: %w", err)
	}
	if err := checkpointDatabase(ctx, stage); err != nil {
		return fmt.Errorf("channelstore: checkpoint staged restore: %w", err)
	}
	if err := validateDatabase(ctx, stage); err != nil {
		return fmt.Errorf("channelstore: validate staged restore: %w", err)
	}
	if err := os.Chmod(stage, 0o600); err != nil {
		return fmt.Errorf("channelstore: restrict staged restore: %w", err)
	}

	if err := replaceSQLiteDatabase(stage, target); err != nil {
		return fmt.Errorf("channelstore: replace database: %w", err)
	}
	return nil
}

// Clear removes every application row while retaining schema and migration
// history. Foreign-key checks are deferred until commit so every table can be
// emptied in one transaction regardless of dependency order.
func (s *Store) Clear(ctx context.Context) error {
	if s == nil || s.db == nil {
		return errors.New("channelstore: clear database: store is closed")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("channelstore: begin clear: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `PRAGMA defer_foreign_keys = ON`); err != nil {
		return fmt.Errorf("channelstore: defer clear constraints: %w", err)
	}
	rows, err := tx.QueryContext(ctx, `
SELECT name FROM sqlite_master
WHERE type = 'table' AND name NOT LIKE 'sqlite_%' AND name <> 'schema_version'
ORDER BY name`)
	if err != nil {
		return fmt.Errorf("channelstore: list application tables: %w", err)
	}
	var tables []string
	for rows.Next() {
		var table string
		if err := rows.Scan(&table); err != nil {
			_ = rows.Close()
			return fmt.Errorf("channelstore: list application tables: %w", err)
		}
		tables = append(tables, table)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return fmt.Errorf("channelstore: list application tables: %w", err)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("channelstore: list application tables: %w", err)
	}
	for _, table := range tables {
		query := `DELETE FROM "` + strings.ReplaceAll(table, `"`, `""`) + `"`
		if _, err := tx.ExecContext(ctx, query); err != nil {
			return fmt.Errorf("channelstore: clear table %q: %w", table, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("channelstore: commit clear: %w", err)
	}
	return nil
}

func absoluteDatabasePath(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", errors.New("database path is empty")
	}
	return filepath.Abs(path)
}

func distinctDatabasePaths(first, second string) error {
	if filepath.Clean(first) == filepath.Clean(second) {
		return errors.New("channelstore: source and destination database paths must differ")
	}
	a, aErr := os.Stat(first)
	b, bErr := os.Stat(second)
	if aErr == nil && bErr == nil && os.SameFile(a, b) {
		return errors.New("channelstore: source and destination refer to the same database file")
	}
	return nil
}

func unusedDatabasePath(dir, pattern string) (string, error) {
	file, err := os.CreateTemp(dir, pattern)
	if err != nil {
		return "", err
	}
	path := file.Name()
	if err := file.Close(); err != nil {
		_ = os.Remove(path)
		return "", err
	}
	if err := os.Remove(path); err != nil {
		return "", err
	}
	return path, nil
}

func vacuumInto(ctx context.Context, source, destination, mode string) error {
	if info, err := os.Stat(source); err != nil {
		return fmt.Errorf("inspect source: %w", err)
	} else if !info.Mode().IsRegular() {
		return fmt.Errorf("source %q is not a regular file", source)
	}
	db, err := sql.Open("sqlite", sqliteURI(source, mode))
	if err != nil {
		return err
	}
	db.SetMaxOpenConns(1)
	defer db.Close()
	if err := db.PingContext(ctx); err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, `VACUUM INTO ?`, destination); err != nil {
		return err
	}
	return nil
}

func validateDatabase(ctx context.Context, path string) error {
	db, err := sql.Open("sqlite", sqliteURI(path, "ro"))
	if err != nil {
		return err
	}
	db.SetMaxOpenConns(1)
	defer db.Close()
	if err := db.PingContext(ctx); err != nil {
		return err
	}

	rows, err := db.QueryContext(ctx, `PRAGMA integrity_check`)
	if err != nil {
		return err
	}
	var integrity []string
	for rows.Next() {
		var result string
		if err := rows.Scan(&result); err != nil {
			_ = rows.Close()
			return err
		}
		integrity = append(integrity, result)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if len(integrity) != 1 || integrity[0] != "ok" {
		return fmt.Errorf("SQLite integrity check failed: %s", strings.Join(integrity, "; "))
	}

	foreignKeys, err := db.QueryContext(ctx, `PRAGMA foreign_key_check`)
	if err != nil {
		return err
	}
	if foreignKeys.Next() {
		var table, parent string
		var rowID, foreignKeyID sql.NullInt64
		if err := foreignKeys.Scan(&table, &rowID, &parent, &foreignKeyID); err != nil {
			_ = foreignKeys.Close()
			return err
		}
		_ = foreignKeys.Close()
		return fmt.Errorf("foreign key check failed for table %q referencing %q", table, parent)
	}
	if err := foreignKeys.Err(); err != nil {
		_ = foreignKeys.Close()
		return err
	}
	if err := foreignKeys.Close(); err != nil {
		return err
	}

	var version int
	if err := db.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(version), 0) FROM schema_version`).Scan(&version); err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}
	if version < 1 || version > latestSchemaVersion() {
		return fmt.Errorf("unsupported schema version %d", version)
	}
	return nil
}

func latestSchemaVersion() int {
	if len(migrations) == 0 {
		return 0
	}
	return migrations[len(migrations)-1].version
}

func checkpointDatabase(ctx context.Context, path string) error {
	db, err := sql.Open("sqlite", sqliteURI(path, "rw"))
	if err != nil {
		return err
	}
	db.SetMaxOpenConns(1)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return err
	}
	var busy, logFrames, checkpointedFrames int
	err = db.QueryRowContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`).
		Scan(&busy, &logFrames, &checkpointedFrames)
	closeErr := db.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if busy != 0 {
		return fmt.Errorf("WAL checkpoint remained busy (%d frames, %d checkpointed)",
			logFrames, checkpointedFrames)
	}
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		if err := os.Remove(path + suffix); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove staged SQLite sidecar %q: %w", suffix, err)
		}
	}
	return nil
}

func replaceSQLiteDatabase(stage, target string) error {
	type parkedFile struct {
		original string
		parked   string
	}
	var parked []parkedFile
	restoreParked := func() error {
		var errs []error
		for i := len(parked) - 1; i >= 0; i-- {
			if err := os.Rename(parked[i].parked, parked[i].original); err != nil {
				errs = append(errs, fmt.Errorf("restore SQLite sidecar %q: %w", parked[i].original, err))
			}
		}
		return errors.Join(errs...)
	}

	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		original := target + suffix
		if _, err := os.Lstat(original); errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			return err
		}
		parkedPath, err := unusedDatabasePath(filepath.Dir(target), ".channels-old-sidecar-*.tmp")
		if err != nil {
			if restoreErr := restoreParked(); restoreErr != nil {
				return errors.Join(err, restoreErr)
			}
			return err
		}
		if err := os.Rename(original, parkedPath); err != nil {
			if restoreErr := restoreParked(); restoreErr != nil {
				return errors.Join(err, restoreErr)
			}
			return err
		}
		parked = append(parked, parkedFile{original: original, parked: parkedPath})
	}
	if err := os.Rename(stage, target); err != nil {
		if restoreErr := restoreParked(); restoreErr != nil {
			return errors.Join(err, restoreErr)
		}
		return err
	}
	var cleanupErrs []error
	for _, file := range parked {
		if err := os.Remove(file.parked); err != nil {
			cleanupErrs = append(cleanupErrs, fmt.Errorf("remove obsolete SQLite sidecar: %w", err))
		}
	}
	return errors.Join(cleanupErrs...)
}

func removeSQLiteFiles(path string) {
	for _, candidate := range []string{path, path + "-wal", path + "-shm", path + "-journal"} {
		_ = os.Remove(candidate)
	}
}

func sqliteURI(path, mode string) string {
	return "file:" + url.PathEscape(path) + "?mode=" + mode + "&_pragma=busy_timeout(5000)"
}
