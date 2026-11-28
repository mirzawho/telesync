package wordpress_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/mirza/telesync/internal/wordpress"
)

func TestPublicHealthChecksDoNotSendAuthentication(t *testing.T) {
	client, site := newSite(t, func(w http.ResponseWriter, r *http.Request) {
		if _, _, ok := r.BasicAuth(); ok {
			t.Error("anonymous health check sent Basic Authentication")
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/", "/wp-json/":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"name": "Test site", "routes": map[string]any{"/wp/v2": map[string]any{}},
			})
		default:
			http.NotFound(w, r)
		}
	})

	website := client.CheckPublicWebsite(context.Background(), siteURL)
	if website.Status != wordpress.HealthProbeHealthy || website.HTTPStatus != http.StatusOK {
		t.Fatalf("website result = %+v, want healthy HTTP 200", website)
	}
	api := client.CheckPublicREST(context.Background(), siteURL)
	if api.Status != wordpress.HealthProbeHealthy || api.HTTPStatus != http.StatusOK {
		t.Fatalf("public REST result = %+v, want healthy HTTP 200", api)
	}
	if site.hits.Load() != 2 {
		t.Fatalf("anonymous probe request count = %d, want two", site.hits.Load())
	}
}

func TestAuthenticatedHealthCheckUsesReadOnlyCurrentUserEndpoint(t *testing.T) {
	client, _ := newSite(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("authenticated check method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/wp-json/wp/v2/users/me" || r.URL.Query().Get("context") != "edit" {
			t.Errorf("authenticated check target = %s?%s", r.URL.Path, r.URL.RawQuery)
		}
		user, password, ok := r.BasicAuth()
		if !ok || user != "monitor-user" || password != "never-return-this" {
			t.Error("authenticated check did not use the configured credential")
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": 17, "slug": "monitor-user", "name": "Monitor User",
		})
	})

	result := client.CheckAuthentication(
		context.Background(), siteURL, "monitor-user", "never-return-this",
	)
	if result.Status != wordpress.HealthProbeHealthy || result.UserID == nil ||
		*result.UserID != 17 || result.Username != "monitor-user" {
		t.Fatalf("authenticated result = %+v, want verified user id and slug", result)
	}
}

func TestAuthenticatedHealthCheckSeparatesInvalidCredentialsAndPermissionDenial(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		want   wordpress.HealthProbeStatus
	}{
		{"invalid credentials", http.StatusUnauthorized, `{"code":"rest_not_logged_in"}`, wordpress.HealthProbeInvalidCredentials},
		{"insufficient permission", http.StatusForbidden, `{"code":"rest_forbidden"}`, wordpress.HealthProbePermissionDenied},
		{"unclassified forbidden", http.StatusForbidden, `{"code":"plugin_challenge"}`, wordpress.HealthProbeUnexpectedResponse},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, _ := newSite(t, func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			})
			result := client.CheckAuthentication(
				context.Background(), siteURL, "monitor-user", "password",
			)
			if result.Status != tt.want {
				t.Fatalf("status = %q, want %q", result.Status, tt.want)
			}
		})
	}
}
