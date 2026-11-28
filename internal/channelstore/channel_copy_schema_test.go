package channelstore

import (
	"context"
	"path/filepath"
	"testing"
)

func TestChannelCopyMigrationCreatesOperationAndMappingTables(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "state.db"), Options{})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	for _, table := range []string{"channel_copy_operations", "channel_copy_items"} {
		var name string
		err := store.db.QueryRowContext(context.Background(),
			`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, table).Scan(&name)
		if err != nil {
			t.Errorf("durable copy table %q is missing: %v", table, err)
			continue
		}
		if name != table {
			t.Errorf("table name = %q, want %q", name, table)
		}
	}

	for table, required := range map[string][]string{
		"channel_copy_operations": {
			"public_id", "user_id", "source_account_id", "source_channel_id",
			"destination_account_id", "destination_channel_id",
			"snapshot_max_message_id", "status",
		},
		"channel_copy_items": {
			"operation_id", "source_message_id", "destination_message_id",
			"status", "random_id",
		},
	} {
		var exists int
		if err := store.db.QueryRowContext(context.Background(),
			`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, table).Scan(&exists); err != nil {
			t.Fatalf("check %s table: %v", table, err)
		}
		if exists == 0 {
			continue
		}
		rows, err := store.db.QueryContext(context.Background(), `PRAGMA table_info(`+table+`)`)
		if err != nil {
			t.Fatalf("inspect %s columns: %v", table, err)
		}
		columns := map[string]bool{}
		for rows.Next() {
			var cid int
			var name, kind string
			var notNull int
			var defaultValue any
			var primaryKey int
			if err := rows.Scan(&cid, &name, &kind, &notNull, &defaultValue, &primaryKey); err != nil {
				_ = rows.Close()
				t.Fatalf("scan %s column: %v", table, err)
			}
			columns[name] = true
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			t.Fatalf("read %s columns: %v", table, err)
		}
		_ = rows.Close()
		for _, column := range required {
			if !columns[column] {
				t.Errorf("%s is missing required durable column %q", table, column)
			}
		}
	}
}
