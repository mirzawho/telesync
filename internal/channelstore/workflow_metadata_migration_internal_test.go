package channelstore

import (
	"context"
	"path/filepath"
	"testing"
)

func TestWorkflowMetadataMigrationPreservesExistingConfiguration(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "workflow-metadata.db")
	old := openInternalAt(t, path, 29)
	const timestamp = "2026-01-01T00:00:00Z"
	if _, err := old.db.ExecContext(ctx, `INSERT INTO telegram_accounts
		(id, owner_user_id, server_key, network_type, status, created_at, updated_at)
		VALUES ('legacy_official', NULL, 'official', '', 'quarantined', ?, ?)`,
		timestamp, timestamp); err != nil {
		t.Fatalf("seed account: %v", err)
	}
	if _, err := old.db.ExecContext(ctx, `INSERT INTO managed_channels
		(id, account_id, client_key, channel_id, peer_type, title, membership_status, created_at, updated_at, last_synced_at)
		VALUES (101, 'legacy_official', 'official', 7001, 'channel', 'Source news', 'member', ?, ?, ?)`,
		timestamp, timestamp, timestamp); err != nil {
		t.Fatalf("seed source channel: %v", err)
	}
	if _, err := old.db.ExecContext(ctx, `INSERT INTO workflows
		(id, managed_channel_id, enabled, ai_enabled, ai_prompt, ai_send_images,
		 ai_publish_on_failure, config_revision, created_at, updated_at)
		VALUES (501, 101, 0, 1, 'keep this prompt', 1, 1, 7, ?, ?)`,
		timestamp, timestamp); err != nil {
		t.Fatalf("seed workflow: %v", err)
	}
	if _, err := old.db.ExecContext(ctx, `INSERT INTO workflow_destinations
		(id, workflow_id, destination_type, client_key, channel_id, site_id, account_id, options,
		 position, enabled, created_at, updated_at)
		VALUES (601, 501, 'telegram', 'official', 7002, 0, 'legacy_official', '{"silent":true}',
		 3, 0, ?, ?)`, timestamp, timestamp); err != nil {
		t.Fatalf("seed workflow destination: %v", err)
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}

	upgraded, err := Open(path, Options{})
	if err != nil {
		t.Fatalf("open upgraded database: %v", err)
	}
	defer upgraded.Close()

	var name, description, prompt, destinationOptions string
	var enabled, aiEnabled, sendImages, publishOnFailure, destinationEnabled int
	var revision int
	if err := upgraded.db.QueryRowContext(ctx, `SELECT w.name, w.description, w.enabled,
		w.ai_enabled, w.ai_prompt, w.ai_send_images, w.ai_publish_on_failure,
		w.config_revision, d.options, d.enabled
		FROM workflows w JOIN workflow_destinations d ON d.workflow_id = w.id
		WHERE w.id = 501 AND d.id = 601`).Scan(
		&name, &description, &enabled, &aiEnabled, &prompt, &sendImages,
		&publishOnFailure, &revision, &destinationOptions, &destinationEnabled,
	); err != nil {
		t.Fatalf("read migrated workflow and destination: %v", err)
	}
	if name != "Source news" || description != "" {
		t.Errorf("migrated metadata = (%q, %q), want source title and empty description", name, description)
	}
	if enabled != 0 || aiEnabled != 1 || prompt != "keep this prompt" ||
		sendImages != 1 || publishOnFailure != 1 || revision != 7 {
		t.Errorf("workflow configuration changed during migration")
	}
	if destinationOptions != `{"silent":true}` || destinationEnabled != 0 {
		t.Errorf("workflow destination changed during migration")
	}
}
