package channelstore_test

import (
	"context"
	"testing"

	"github.com/mirza/telesync/internal/channelstore"
)

func TestReplacePermissionsPersistsOnlyGlobalPermissions(t *testing.T) {
	ctx := context.Background()
	store := open(t)
	user := mustUser(t, store, "system-permissions", true)
	want := []channelstore.GlobalPermission{
		channelstore.PermissionChannelsView,
		channelstore.PermissionWordPressView,
	}
	if err := store.ReplacePermissions(ctx, user.ID, channelstore.PermissionSet{Global: want}); err != nil {
		t.Fatal(err)
	}
	got, err := store.PermissionsOf(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Global) != len(want) || got.Global[0] != want[0] || got.Global[1] != want[1] {
		t.Fatalf("permissions = %+v, want %v", got, want)
	}
}

func TestAuthorizerForUsesOnlyGlobalPermissions(t *testing.T) {
	ctx := context.Background()
	store := open(t)
	user := mustUser(t, store, "global-authz", true)
	if err := store.ReplacePermissions(ctx, user.ID, channelstore.PermissionSet{
		Global: []channelstore.GlobalPermission{channelstore.PermissionWordPressView},
		Channels: []channelstore.ResourcePermissions{{
			ResourceID: 41,
			Permissions: []channelstore.ResourcePermission{
				{Action: channelstore.ActionView, Effect: channelstore.EffectAllow},
			},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	auth, err := store.AuthorizerFor(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !auth.Global(channelstore.PermissionWordPressView) {
		t.Fatal("global permission was lost")
	}
	if auth.Allowed(channelstore.KindChannel, channelstore.ActionView, 41) {
		t.Fatal("legacy resource grant still authorizes the channel")
	}
}
