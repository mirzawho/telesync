package docs_test

import (
	"strings"
	"testing"

	apidocs "github.com/mirza/telesync/docs"
	"gopkg.in/yaml.v3"
)

func TestConnectionTelemetryOpenAPIContract(t *testing.T) {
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

	if operation.OperationID == "" {
		t.Error("connection telemetry operation has no operationId")
	}
	if !strings.Contains(strings.ToLower(operation.Description), "90 days") ||
		!strings.Contains(strings.ToLower(operation.Description), "30 seconds") ||
		!strings.Contains(strings.ToLower(operation.Description), "worker health rpc") ||
		!strings.Contains(strings.ToLower(operation.Description), "unknown") {
		t.Errorf("operation description omits collection, retention, latency, or unknown-state definitions: %q",
			operation.Description)
	}

	hasRange := false
	for _, parameter := range operation.Parameters {
		if parameter.Name == "range" && parameter.In == "query" {
			hasRange = true
			if parameter.Required {
				t.Error("range parameter must be optional")
			}
			if parameter.Schema.Default != "24h" {
				t.Errorf("range default = %q, want 24h", parameter.Schema.Default)
			}
			wantRanges := []string{"1h", "6h", "24h", "7d", "30d"}
			if len(parameter.Schema.Enum) != len(wantRanges) {
				t.Errorf("range enum = %v, want %v", parameter.Schema.Enum, wantRanges)
			} else {
				for i, want := range wantRanges {
					if parameter.Schema.Enum[i] != want {
						t.Errorf("range enum = %v, want %v", parameter.Schema.Enum, wantRanges)
						break
					}
				}
			}
			break
		}
	}
	if !hasRange {
		t.Error("connection telemetry operation has no range query parameter")
	}
	protected := false
	for _, requirement := range operation.Security {
		if _, ok := requirement["BearerAuth"]; ok {
			protected = true
			break
		}
	}
	if !protected {
		t.Error("connection telemetry operation is not protected by BearerAuth")
	}
	for _, code := range []string{"200", "400", "401", "403", "503"} {
		if _, ok := operation.Responses[code]; !ok {
			t.Errorf("connection telemetry operation has no %s response", code)
		}
	}
}
