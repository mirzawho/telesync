package channelstore

import (
	"context"
	"path/filepath"
	"testing"
)

func TestStatsViewIsAGrantableGlobalPermission(t *testing.T) {
	const statsView GlobalPermission = "stats.view"

	if !statsView.Valid() {
		t.Fatal("stats.view is not recognized as a global permission")
	}
	found := false
	for _, permission := range GlobalPermissions() {
		if permission == statsView {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("GlobalPermissions() does not include stats.view")
	}

	ctx := context.Background()
	store, err := Open(filepath.Join(t.TempDir(), "stats-permission.db"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	user, err := store.CreateUser(ctx, "Stats reader", "stats-reader", "hash", true)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ReplacePermissions(ctx, user.ID, PermissionSet{
		Global: []GlobalPermission{statsView},
	}); err != nil {
		t.Fatalf("grant stats.view: %v", err)
	}
	authorizer, err := store.AuthorizerFor(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !authorizer.Global(statsView) {
		t.Fatal("stored stats.view was not effective")
	}
}
