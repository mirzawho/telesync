package gateway_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/mirza/telesync/internal/channelstore"
	"github.com/mirza/telesync/internal/gateway"
)

const statsPermissionsPath = "/api/v1/local/stats/telemetry"

func TestStatisticsPermissionsAreIndependentInAuthMe(t *testing.T) {
	env := newAccountEnv(t, registry{})
	tests := []struct {
		name         string
		permissions  []channelstore.GlobalPermission
		allResources bool
		hardware     bool
	}{
		{name: "neither"},
		{
			name:         "all resources only",
			permissions:  []channelstore.GlobalPermission{channelstore.PermissionStatsViewAllResources},
			allResources: true,
		},
		{
			name:        "hardware only",
			permissions: []channelstore.GlobalPermission{channelstore.PermissionStatsViewHardware},
			hardware:    true,
		},
		{
			name: "both",
			permissions: []channelstore.GlobalPermission{
				channelstore.PermissionStatsViewAllResources,
				channelstore.PermissionStatsViewHardware,
			},
			allResources: true,
			hardware:     true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := env.account(t, "stats-matrix-"+strings.ReplaceAll(tt.name, " ", "-"), tt.permissions...)
			resp := env.send(t, user.token, http.MethodGet, "/api/v1/auth/me", "")
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("GET auth/me = %d: %s", resp.StatusCode, bodyOf(resp))
			}
			var body struct {
				Data struct {
					Access struct {
						AllResources bool `json:"stats_all_resources"`
						Hardware     bool `json:"stats_hardware"`
					} `json:"access"`
				} `json:"data"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
				t.Fatalf("decode auth/me: %v", err)
			}
			if body.Data.Access.AllResources != tt.allResources ||
				body.Data.Access.Hardware != tt.hardware {
				t.Fatalf("statistics access = all:%t hardware:%t, want all:%t hardware:%t",
					body.Data.Access.AllResources, body.Data.Access.Hardware,
					tt.allResources, tt.hardware)
			}
		})
	}
}

func TestAuthenticatedUserCanReadOwnOperationalStatsWithoutStatisticsPermission(t *testing.T) {
	var liveStatusCalls int
	env := newAccountEnv(t, registry{}, func(cfg *gateway.Config) {
		cfg.AccountStatus = func(context.Context, channelstore.Account) string {
			liveStatusCalls++
			return channelstore.AccountStatusConnected
		}
	})
	viewer := env.account(t, "ordinary-viewer", channelstore.PermissionServersView)

	resp := env.send(t, viewer.token, http.MethodGet, statsPermissionsPath+"?range=1h", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET stats without stats.view = %d, want 200: %s", resp.StatusCode, bodyOf(resp))
	}
	if liveStatusCalls != 0 {
		t.Fatalf("empty owner scope checked %d account statuses", liveStatusCalls)
	}
}

func TestAllResourcesStatisticsPermissionCanBeGrantedAndRevokedWithoutNewToken(t *testing.T) {
	env := newAccountEnv(t, registry{})
	target := env.account(t, "stats-target")
	permissionsPath := fmt.Sprintf("/api/v1/local/users/%d/permissions", target.user.ID)
	managerToken := env.defaults.token

	grant := env.send(t, managerToken, http.MethodPut, permissionsPath,
		`{"global_permissions":["stats.view_all_resources"]}`)
	if grant.StatusCode != http.StatusOK {
		t.Fatalf("grant stats.view_all_resources = %d: %s", grant.StatusCode, bodyOf(grant))
	}
	grant.Body.Close()

	me := env.send(t, target.token, http.MethodGet, "/api/v1/auth/me", "")
	if me.StatusCode != http.StatusOK {
		t.Fatalf("GET auth/me after grant = %d: %s", me.StatusCode, bodyOf(me))
	}
	var meBody struct {
		Data struct {
			Permissions struct {
				Global []string `json:"global"`
			} `json:"permissions"`
			Access struct {
				StatsAllResources bool `json:"stats_all_resources"`
			} `json:"access"`
		} `json:"data"`
	}
	if err := json.NewDecoder(me.Body).Decode(&meBody); err != nil {
		me.Body.Close()
		t.Fatal(err)
	}
	me.Body.Close()
	if !meBody.Data.Access.StatsAllResources {
		t.Fatal("auth/me access.stats_all_resources is false after grant")
	}
	found := false
	for _, permission := range meBody.Data.Permissions.Global {
		if permission == "stats.view_all_resources" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("auth/me permissions omit stats.view_all_resources: %v", meBody.Data.Permissions.Global)
	}

	allowed := env.send(t, target.token, http.MethodGet, statsPermissionsPath, "")
	if allowed.StatusCode != http.StatusOK {
		t.Fatalf("GET stats after grant = %d: %s", allowed.StatusCode, bodyOf(allowed))
	}
	allowed.Body.Close()

	revoke := env.send(t, managerToken, http.MethodPut, permissionsPath,
		`{"global_permissions":[]}`)
	if revoke.StatusCode != http.StatusOK {
		t.Fatalf("revoke statistics permissions = %d: %s", revoke.StatusCode, bodyOf(revoke))
	}
	revoke.Body.Close()

	denied := env.send(t, target.token, http.MethodGet, statsPermissionsPath, "")
	defer denied.Body.Close()
	if denied.StatusCode != http.StatusOK {
		t.Fatalf("GET own stats after revoke with the same token = %d, want 200: %s",
			denied.StatusCode, bodyOf(denied))
	}
}

func TestOperatorRetainsOperationalStatsAccess(t *testing.T) {
	env := newAccountEnv(t, registry{})

	resp := env.send(t, operatorToken, http.MethodGet, statsPermissionsPath, "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET stats as deployment operator = %d, want 200: %s",
			resp.StatusCode, bodyOf(resp))
	}
}
