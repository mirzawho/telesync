package channelstore_test

import (
	"testing"

	"github.com/mirza/telesync/internal/channelstore"
)

func TestStatisticsDashboardPermissionsAreIndependent(t *testing.T) {
	allResources := channelstore.GlobalPermission("stats.view_all_resources")
	hardware := channelstore.GlobalPermission("stats.view_hardware")

	if !allResources.Valid() {
		t.Fatal("stats.view_all_resources is not a grantable global permission")
	}
	if !hardware.Valid() {
		t.Fatal("stats.view_hardware is not a grantable global permission")
	}
	if allResources == hardware {
		t.Fatal("all-resources and hardware access must remain independent")
	}
}
