package docs_test

import (
	"strings"
	"testing"

	apidocs "github.com/mirza/telesync/docs"
	"gopkg.in/yaml.v3"
)

func TestHardwareOpenAPIDocumentsNetworkRatesAndNamespaceScope(t *testing.T) {
	spec := string(apidocs.OpenAPISpec())
	for _, required := range []string{
		"network_rx_bytes_per_second",
		"network_tx_bytes_per_second",
		"bytes per second",
		"network namespace",
	} {
		if !strings.Contains(strings.ToLower(spec), strings.ToLower(required)) {
			t.Errorf("hardware OpenAPI contract omits %q", required)
		}
	}
}

func TestHardwareCurrentOpenAPIDocumentsLifetimeNetworkTotals(t *testing.T) {
	spec := string(apidocs.OpenAPISpec())
	for _, required := range []string{
		"total_rx_bytes",
		"total_tx_bytes",
		"total_traffic_bytes",
		"tracking_started_at",
		"updated_at",
		"lifetime",
		"retention",
	} {
		if !strings.Contains(strings.ToLower(spec), strings.ToLower(required)) {
			t.Errorf("hardware current OpenAPI contract omits %q", required)
		}
	}

	var document openAPIDocument
	if err := yaml.Unmarshal(apidocs.OpenAPISpec(), &document); err != nil {
		t.Fatalf("parse OpenAPI YAML: %v", err)
	}
	current := document.Components.Schemas["HardwareCurrentResourcePoint"]
	properties, _ := current["properties"].(map[string]any)
	for _, field := range []string{
		"total_rx_bytes",
		"total_tx_bytes",
		"total_traffic_bytes",
		"tracking_started_at",
		"updated_at",
	} {
		if _, ok := properties[field]; !ok {
			t.Errorf("HardwareCurrentResourcePoint schema omits %q", field)
		}
	}
}

func TestOperationalStatsOpenAPIContractDocumentsLivePerConnectionData(t *testing.T) {
	var spec openAPIDocument
	if err := yaml.Unmarshal(apidocs.OpenAPISpec(), &spec); err != nil {
		t.Fatalf("parse embedded OpenAPI YAML: %v", err)
	}
	methods, ok := spec.Paths["/api/v1/local/stats/telemetry"]
	if !ok {
		t.Fatal("GET /api/v1/local/stats/telemetry is missing")
	}
	operation, ok := methods["get"]
	if !ok {
		t.Fatal("GET /api/v1/local/stats/telemetry is missing")
	}

	description := strings.ToLower(operation.Description)
	for _, required := range []string{
		"stats.view_all_resources",
		"owned by that user",
		"live status",
		"per-connection",
		"monitoring freshness",
		"insufficient history",
		"state transitions",
		"recovery",
	} {
		if !strings.Contains(description, required) {
			t.Errorf("telemetry operation description omits %q: %q", required, operation.Description)
		}
	}
	for _, code := range []string{"200", "400", "401", "403", "503"} {
		if _, ok := operation.Responses[code]; !ok {
			t.Errorf("operational stats operation has no %s response", code)
		}
	}
	protected := false
	for _, requirement := range operation.Security {
		if _, ok := requirement["BearerAuth"]; ok {
			protected = true
			break
		}
	}
	if !protected {
		t.Error("operational stats route is not protected by BearerAuth")
	}

	telemetrySchema := spec.Components.Schemas["ResponseGetApiV1LocalStatsTelemetry"]
	properties, _ := telemetrySchema["properties"].(map[string]any)
	data, _ := properties["data"].(map[string]any)
	dataProperties, _ := data["properties"].(map[string]any)
	telemetry, _ := dataProperties["telemetry"].(map[string]any)
	telemetryProperties, _ := telemetry["properties"].(map[string]any)
	overallStatus, _ := telemetryProperties["overall_status"].(map[string]any)
	enum, _ := overallStatus["enum"].([]any)
	hasAuthenticationRequired := false
	for _, value := range enum {
		if value == "authentication_required" {
			hasAuthenticationRequired = true
			break
		}
	}
	if !hasAuthenticationRequired {
		t.Errorf("operational stats OpenAPI enum omits authentication_required: %#v", enum)
	}
	connections, _ := telemetryProperties["connections"].(map[string]any)
	connectionItems, _ := connections["items"].(map[string]any)
	connectionProperties, _ := connectionItems["properties"].(map[string]any)
	for _, field := range []string{
		"display_name", "telegram_user_id", "first_name", "last_name", "profile_updated_at",
		"server_name", "username", "phone_masked", "created_at",
	} {
		if _, ok := connectionProperties[field]; !ok {
			t.Errorf("operational connection OpenAPI schema omits %q", field)
		}
	}

	me, ok := spec.Paths["/api/v1/auth/me"]["get"]
	if !ok || !strings.Contains(strings.ToLower(me.Description), "access.stats_all_resources") ||
		!strings.Contains(strings.ToLower(me.Description), "access.stats_hardware") {
		t.Errorf("GET /api/v1/auth/me does not document independent Statistics access summaries: %+v", me)
	}

	hardware, ok := spec.Paths["/api/v1/local/stats/hardware"]["get"]
	if !ok || !strings.Contains(strings.ToLower(hardware.Description), "stats.view_hardware") ||
		!strings.Contains(strings.ToLower(hardware.Description), "stats.view_all_resources") ||
		!strings.Contains(strings.ToLower(hardware.Description), "automatically") {
		t.Errorf("hardware Statistics route does not document its independent permission: %+v", hardware)
	}
	if _, ok := spec.Components.Schemas["ResponseGetApiV1LocalStatsHardware"]; !ok {
		t.Error("hardware Statistics response schema is missing")
	}
	for _, route := range []string{
		"/api/v1/local/stats/hardware/current",
		"/api/v1/local/stats/hardware/history",
		"/api/v1/local/stats/hardware/summary",
		"/api/v1/local/stats/hardware/samples",
	} {
		if _, ok := spec.Paths[route]["get"]; !ok {
			t.Errorf("hardware Statistics route %q is missing from OpenAPI", route)
		}
	}
	for _, schema := range []string{
		"ResponseGetApiV1LocalStatsHardwareCurrent",
		"ResponseGetApiV1LocalStatsHardwareHistory",
		"ResponseGetApiV1LocalStatsHardwareSummary",
		"ResponseGetApiV1LocalStatsHardwareSamples",
	} {
		if _, ok := spec.Components.Schemas[schema]; !ok {
			t.Errorf("hardware Statistics OpenAPI schema %q is missing", schema)
		}
	}
}
