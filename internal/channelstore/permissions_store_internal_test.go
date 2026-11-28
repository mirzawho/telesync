package channelstore

import (
	"context"
	"path/filepath"
	"testing"
)

func TestReplacePermissionsLeavesLegacyResourceRowsDormant(t *testing.T) {
	ctx := context.Background()
	store, err := Open(filepath.Join(t.TempDir(), "permissions.db"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	user, err := store.CreateUser(ctx, "Legacy", "legacy", "hash", true)
	if err != nil {
		t.Fatal(err)
	}
	channel, err := store.Upsert(ctx, Channel{
		ClientKey: "official", ChannelID: 500, PeerType: PeerChannel,
		MembershipStatus: StatusMember,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.ExecContext(ctx, `INSERT INTO user_channels_permission
		(user_id, channel_id, permission, effect, created_at, updated_at)
		VALUES (?, ?, 'view', 'allow', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		user.ID, channel.ID); err != nil {
		t.Fatal(err)
	}
	if err := store.ReplacePermissions(ctx, user.ID, PermissionSet{
		Global: []GlobalPermission{PermissionChannelsView},
	}); err != nil {
		t.Fatal(err)
	}
	set, err := store.PermissionsOf(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(set.Channels) != 0 {
		t.Fatalf("legacy grant remained active: %+v", set.Channels)
	}
	var count int
	if err := store.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM user_channels_permission WHERE user_id = ?`, user.ID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("legacy row count = %d, err=%v; expected preserved row", count, err)
	}
}
