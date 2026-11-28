package channelstore

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestCategoryNameScopeMigrationPreservesReferencesAndScopesUniqueness(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "category-name-scope.db")
	old := openInternalAt(t, path, 30)
	const timestamp = "2026-11-28T00:00:00Z"

	for _, user := range []struct {
		id       int64
		username string
	}{
		{101, "category_owner_one"},
		{102, "category_owner_two"},
	} {
		if _, err := old.db.ExecContext(ctx, `INSERT INTO users
			(id, fullname, username, password_hash, is_active, created_at, updated_at)
			VALUES (?, ?, ?, 'test-hash', 1, ?, ?)`,
			user.id, user.username, user.username, timestamp, timestamp); err != nil {
			t.Fatalf("seed user %d: %v", user.id, err)
		}
	}
	if _, err := old.db.ExecContext(ctx, `INSERT INTO telegram_accounts
		(id, owner_user_id, server_key, network_type, status, created_at, updated_at)
		VALUES ('acc_category_migration', 101, 'official', '', 'disconnected', ?, ?)`,
		timestamp, timestamp); err != nil {
		t.Fatalf("seed account: %v", err)
	}
	if _, err := old.db.ExecContext(ctx, `INSERT INTO wordpress_sites
		(url, title, username, credential_version, credential_nonce, credential_ciphertext,
		 credential_sealed_at, created_at, updated_at)
		VALUES ('https://categories.example.com', 'Site', 'admin', 1, x'00', x'01', ?, ?, ?)`,
		timestamp, timestamp, timestamp); err != nil {
		t.Fatalf("seed WordPress site: %v", err)
	}
	result, err := old.db.ExecContext(ctx, `INSERT INTO categories
		(name, description, created_at, updated_at, owner_user_id)
		VALUES ('Shared', 'preserve me', ?, ?, 101)`, timestamp, timestamp)
	if err != nil {
		t.Fatalf("seed category: %v", err)
	}
	categoryID, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("read seeded category id: %v", err)
	}
	for _, stmt := range []struct {
		name string
		sql  string
		args []any
	}{
		{
			name: "category permission",
			sql: `INSERT INTO user_categories_permission
				(user_id, category_id, permission, effect, created_at, updated_at)
				VALUES (101, ?, 'view', 'allow', ?, ?)`,
			args: []any{categoryID, timestamp, timestamp},
		},
		{
			name: "site category link",
			sql: `INSERT INTO wordpress_site_categories (site_id, category_id, created_at)
				VALUES (1, ?, ?)`,
			args: []any{categoryID, timestamp},
		},
		{
			name: "channel category assignment",
			sql: `INSERT INTO channel_categories
				(client_key, channel_id, category_id, created_at, account_id)
				VALUES ('official', '7001', ?, ?, 'acc_category_migration')`,
			args: []any{categoryID, timestamp},
		},
	} {
		if _, err := old.db.ExecContext(ctx, stmt.sql, stmt.args...); err != nil {
			t.Fatalf("seed %s: %v", stmt.name, err)
		}
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}

	upgraded, err := Open(path, Options{})
	if err != nil {
		t.Fatalf("open upgraded database: %v", err)
	}
	defer upgraded.Close()

	got, ok, err := upgraded.GetCategory(ctx, categoryID)
	if err != nil || !ok {
		t.Fatalf("category after migration: ok=%v err=%v", ok, err)
	}
	if got.OwnerUserID != 101 || got.Name != "Shared" || got.Description != "preserve me" {
		t.Fatalf("migrated category = %+v", got)
	}
	for _, relation := range []struct {
		name, table string
	}{
		{"category permission", "user_categories_permission"},
		{"site category link", "wordpress_site_categories"},
		{"channel category assignment", "channel_categories"},
	} {
		var count int
		if err := upgraded.db.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM `+relation.table+` WHERE category_id = ?`, categoryID).Scan(&count); err != nil {
			t.Fatalf("count %s: %v", relation.name, err)
		}
		if count != 1 {
			t.Errorf("%s count after migration = %d, want 1", relation.name, count)
		}
	}
	tx, err := upgraded.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := requireNoForeignKeyViolations(ctx, tx); err != nil {
		_ = tx.Rollback()
		t.Fatalf("foreign keys after migration: %v", err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}

	if _, err := upgraded.CreateCategoryForOwner(ctx, 102, "shared", ""); err != nil {
		t.Fatalf("different owner reusing name: %v", err)
	}
	if _, err := upgraded.CreateCategoryForOwner(ctx, 101, "SHARED", ""); !errors.Is(err, ErrDuplicateName) {
		t.Fatalf("same-owner duplicate error = %v, want ErrDuplicateName", err)
	}
	if _, err := upgraded.CreateCategory(ctx, "shared", ""); err != nil {
		t.Fatalf("operator category reusing name: %v", err)
	}
	if err := upgraded.DeleteUser(ctx, 101); err != nil {
		t.Fatalf("delete category owner: %v", err)
	}
	got, ok, err = upgraded.GetCategory(ctx, categoryID)
	if err != nil || !ok || got.OwnerUserID != 0 {
		t.Fatalf("category after owner deletion: category=%+v ok=%v err=%v", got, ok, err)
	}
}
