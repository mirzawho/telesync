package docs_test

import (
	"strings"
	"testing"

	apidocs "github.com/mirza/telesync/docs"
	"gopkg.in/yaml.v3"
)

func TestOpenAPIContainsProtectedChannelCopyOperations(t *testing.T) {
	const collection = "/api/v1/telegram/accounts/{source_account_id}/channels/{source_channel_id}/messages/copy"
	const operation = collection + "/{operation_id}"

	var spec struct {
		Paths map[string]map[string]struct {
			OperationID string                `yaml:"operationId"`
			Summary     string                `yaml:"summary"`
			Description string                `yaml:"description"`
			Security    []map[string][]string `yaml:"security"`
		} `yaml:"paths"`
	}
	if err := yaml.Unmarshal(apidocs.OpenAPISpec(), &spec); err != nil {
		t.Fatalf("parse OpenAPI document: %v", err)
	}

	for _, route := range []struct {
		path   string
		method string
	}{
		{collection, "post"},
		{operation, "get"},
		{operation + "/pause", "post"},
		{operation + "/resume", "post"},
		{operation + "/cancel", "post"},
		{"/api/v1/copy-jobs", "get"},
		{"/api/v1/copy-jobs/summary", "get"},
		{"/api/v1/copy-jobs/{operation_id}", "get"},
		{"/api/v1/copy-jobs/{operation_id}/messages", "get"},
		{"/api/v1/copy-jobs/{operation_id}/messages/{source_message_id}/diagnostics", "get"},
		{"/api/v1/copy-jobs/{operation_id}/errors", "get"},
		{"/api/v1/copy-jobs/{operation_id}/{action}", "post"},
	} {
		methods, ok := spec.Paths[route.path]
		if !ok {
			t.Errorf("OpenAPI path %s is missing", route.path)
			continue
		}
		entry, ok := methods[route.method]
		if !ok {
			t.Errorf("OpenAPI operation %s %s is missing", route.method, route.path)
			continue
		}
		if entry.OperationID == "" {
			t.Errorf("%s %s has no operationId", route.method, route.path)
		}
		protected := false
		for _, requirement := range entry.Security {
			if _, ok := requirement["BearerAuth"]; ok {
				protected = true
				break
			}
		}
		if !protected {
			t.Errorf("%s %s is not protected by BearerAuth", route.method, route.path)
		}
	}
	if len(spec.Paths) == 0 {
		t.Fatal("OpenAPI paths are empty")
	}
	resume := spec.Paths[operation+"/resume"]["post"]
	for _, phrase := range []string{"unknown operation", "pending items", "never resent automatically"} {
		if !strings.Contains(strings.ToLower(resume.Description), phrase) {
			t.Errorf("resume description %q does not document %q", resume.Description, phrase)
		}
	}
}
