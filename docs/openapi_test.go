package docs_test

import (
	"fmt"
	"strings"
	"testing"

	apidocs "github.com/mirza/telesync/docs"
	"gopkg.in/yaml.v3"
)

type openAPIDocument struct {
	OpenAPI string `yaml:"openapi"`
	Servers []struct {
		URL string `yaml:"url"`
	} `yaml:"servers"`
	Paths map[string]map[string]struct {
		Parameters []struct {
			Name     string `yaml:"name"`
			In       string `yaml:"in"`
			Required bool   `yaml:"required"`
			Schema   struct {
				Default string   `yaml:"default"`
				Enum    []string `yaml:"enum"`
			} `yaml:"schema"`
		} `yaml:"parameters"`
		OperationID string `yaml:"operationId"`
		Responses   map[string]struct {
			Content map[string]struct {
				Schema map[string]any `yaml:"schema"`
			} `yaml:"content"`
		} `yaml:"responses"`
		Tags        []string `yaml:"tags"`
		Summary     string   `yaml:"summary"`
		Description string   `yaml:"description"`
		RequestBody struct {
			Content map[string]struct {
				Schema map[string]any `yaml:"schema"`
			} `yaml:"content"`
		} `yaml:"requestBody"`
		Security []map[string][]string `yaml:"security"`
	} `yaml:"paths"`
	Components struct {
		SecuritySchemes map[string]any            `yaml:"securitySchemes"`
		Schemas         map[string]map[string]any `yaml:"schemas"`
	} `yaml:"components"`
}

func TestOpenAPIDocumentIsValidAndReferencesDeclaredComponents(t *testing.T) {
	var spec openAPIDocument
	if err := yaml.Unmarshal(apidocs.OpenAPISpec(), &spec); err != nil {
		t.Fatalf("parse embedded OpenAPI YAML: %v", err)
	}
	if !strings.HasPrefix(spec.OpenAPI, "3.") {
		t.Fatalf("OpenAPI version = %q, want 3.x", spec.OpenAPI)
	}
	if len(spec.Servers) == 0 || spec.Servers[0].URL != "/" {
		t.Fatalf("OpenAPI server URL = %#v, want origin-root URL independent of docs/panel location", spec.Servers)
	}
	if resolved := strings.TrimSuffix(spec.Servers[0].URL, "/") + "/api/v1/auth/me"; resolved != "/api/v1/auth/me" {
		t.Fatalf("OpenAPI auth/me resolves to %q, want root API path", resolved)
	}
	if _, ok := spec.Components.SecuritySchemes["BearerAuth"]; !ok {
		t.Fatal("BearerAuth security scheme is missing")
	}
	for name, schema := range spec.Components.Schemas {
		checkRefs(t, spec.Components.Schemas, "component "+name, schema)
	}

	operations := 0
	operationIDs := map[string]string{}
	for path, methods := range spec.Paths {
		placeholderNames := map[string]bool{}
		for _, segment := range strings.Split(path, "/") {
			if strings.HasPrefix(segment, "{") && strings.HasSuffix(segment, "}") {
				placeholderNames[strings.Trim(segment, "{}")] = true
			}
		}
		for method, operation := range methods {
			operations++
			if operation.OperationID == "" {
				t.Errorf("%s %s has no operationId", strings.ToUpper(method), path)
			} else if previous, exists := operationIDs[operation.OperationID]; exists {
				t.Errorf("%s %s duplicates operationId used by %s", strings.ToUpper(method), path, previous)
			} else {
				operationIDs[operation.OperationID] = strings.ToUpper(method) + " " + path
			}
			parameterNames := map[string]bool{}
			for _, parameter := range operation.Parameters {
				if parameter.In == "path" {
					parameterNames[parameter.Name] = true
				}
			}
			for name := range placeholderNames {
				if !parameterNames[name] {
					t.Errorf("%s %s has no path parameter for {%s}", strings.ToUpper(method), path, name)
				}
			}
			if len(operation.Responses) == 0 {
				t.Errorf("%s %s has no responses", strings.ToUpper(method), path)
			}
			if schema, ok := operation.RequestBody.Content["application/json"]; ok {
				checkSchemaRef(t, spec.Components.Schemas, strings.ToUpper(method)+" "+path, schema.Schema)
			}
			for code, response := range operation.Responses {
				for _, media := range response.Content {
					checkSchemaRef(t, spec.Components.Schemas, fmt.Sprintf("%s %s response %s", strings.ToUpper(method), path, code), media.Schema)
				}
			}
		}
	}
	if operations < 80 {
		t.Fatalf("OpenAPI document contains only %d operations; expected the implemented API inventory", operations)
	}
}

func TestOpenAPICategoryNameUniquenessIsOwnerScoped(t *testing.T) {
	var spec openAPIDocument
	if err := yaml.Unmarshal(apidocs.OpenAPISpec(), &spec); err != nil {
		t.Fatal(err)
	}
	for _, method := range []string{"post", "put"} {
		operation, ok := spec.Paths["/api/v1/local/categories"][method]
		if method == "put" {
			operation, ok = spec.Paths["/api/v1/local/categories/{id}"][method]
		}
		if !ok {
			t.Fatalf("%s category operation is missing", strings.ToUpper(method))
		}
		want := "within the caller's owner scope"
		if method == "put" {
			want = "within the category owner's scope"
		}
		if !strings.Contains(operation.Description, want) {
			t.Errorf("%s category description = %q, want owner-scoped name uniqueness",
				strings.ToUpper(method), operation.Description)
		}
	}
}

func TestOpenAPISharedCategoriesDocumentManagementCapability(t *testing.T) {
	raw := string(apidocs.OpenAPISpec())
	for _, required := range []string{
		"categories.manage_all",
		"Requires categories.view; lists all users' categories",
		"LocalCategory",
		"can_manage",
		"Whether this caller may edit and delete this category.",
	} {
		if !strings.Contains(raw, required) {
			t.Errorf("OpenAPI document omits %q", required)
		}
	}
}

func TestOpenAPITelegramLoginDocumentsPersianPhoneDigits(t *testing.T) {
	var spec struct {
		Components struct {
			Schemas map[string]struct {
				Properties map[string]struct {
					Description string `yaml:"description"`
				} `yaml:"properties"`
			} `yaml:"schemas"`
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(apidocs.OpenAPISpec(), &spec); err != nil {
		t.Fatalf("parse embedded OpenAPI YAML: %v", err)
	}
	phone := spec.Components.Schemas["CreateTelegramLoginAttemptRequest"].Properties["phone_number"]
	if !strings.Contains(phone.Description, "Persian digits") ||
		!strings.Contains(phone.Description, "ASCII") {
		t.Fatalf("phone_number description = %q, want Persian-to-ASCII digit normalization",
			phone.Description)
	}
}

func TestOpenAPIIncludesPublicAndProtectedGatewayRoutes(t *testing.T) {
	var spec openAPIDocument
	if err := yaml.Unmarshal(apidocs.OpenAPISpec(), &spec); err != nil {
		t.Fatal(err)
	}
	for _, route := range []struct {
		path      string
		method    string
		protected bool
	}{
		{"/healthz", "get", false},
		{"/api/v1/auth/login", "post", false},
		{"/api/v1/auth/me", "get", true},
		{"/api/v1/telegram/{key}/health", "get", true},
		{"/api/v1/local/channels", "get", true},
		{"/api/v1/local/automation/workflows/{id}/runs", "get", true},
	} {
		methods, ok := spec.Paths[route.path]
		if !ok {
			t.Errorf("OpenAPI route %s is missing", route.path)
			continue
		}
		operation, ok := methods[route.method]
		if !ok {
			t.Errorf("OpenAPI operation %s %s is missing", strings.ToUpper(route.method), route.path)
			continue
		}
		protected := false
		for _, requirement := range operation.Security {
			_, protected = requirement["BearerAuth"]
			if protected {
				break
			}
		}
		if protected != route.protected {
			t.Errorf("%s %s protected = %v, want %v", strings.ToUpper(route.method), route.path, protected, route.protected)
		}
	}

	if len(spec.Components.Schemas) == 0 {
		t.Fatal("OpenAPI components are empty")
	}
}

func TestOpenAPILocalChannelsUseCanonicalResourceRoutes(t *testing.T) {
	var spec openAPIDocument
	if err := yaml.Unmarshal(apidocs.OpenAPISpec(), &spec); err != nil {
		t.Fatal(err)
	}

	for _, route := range []struct {
		path   string
		method string
	}{
		{"/api/v1/local/channels", "get"},
		{"/api/v1/local/channels/{channel_id}", "get"},
		{"/api/v1/local/channels/{channel_id}", "delete"},
		{"/api/v1/local/channels/{channel_id}/avatar", "get"},
		{"/api/v1/local/channels/{channel_id}/messages", "get"},
		{"/api/v1/local/channels/{channel_id}/categories", "get"},
		{"/api/v1/local/channels/{channel_id}/categories", "put"},
	} {
		methods, ok := spec.Paths[route.path]
		if !ok {
			t.Errorf("canonical local channel path %s is missing", route.path)
			continue
		}
		if _, ok := methods[route.method]; !ok {
			t.Errorf("canonical local channel operation %s %s is missing",
				strings.ToUpper(route.method), route.path)
		}
	}

	for path := range spec.Paths {
		if strings.HasPrefix(path, "/api/v1/managed-channels") {
			t.Errorf("obsolete managed-channels path remains: %s", path)
		}
		if path == "/api/v1/local/channels/{id}/leave" {
			t.Errorf("obsolete local-channel leave path remains: %s", path)
		}
	}
}

func TestOpenAPITelegramAccountAndLoginLifecycleContract(t *testing.T) {
	var spec openAPIDocument
	if err := yaml.Unmarshal(apidocs.OpenAPISpec(), &spec); err != nil {
		t.Fatal(err)
	}
	want := []struct {
		path, method, operationID, tag string
	}{
		{"/api/v1/telegram/accounts", "get", "listTelegramAccounts", "Telegram Accounts"},
		{"/api/v1/telegram/accounts/{account_id}", "get", "getTelegramAccount", "Telegram Accounts"},
		{"/api/v1/telegram/accounts/{account_id}", "delete", "deleteTelegramAccount", "Telegram Accounts"},
		{"/api/v1/telegram/accounts/{account_id}/disconnect", "post", "disconnectTelegramAccount", "Telegram Accounts"},
		{"/api/v1/telegram/accounts/{account_id}/logout", "post", "logoutTelegramAccount", "Telegram Accounts"},
		{"/api/v1/telegram/login-attempts", "post", "createTelegramLoginAttempt", "Telegram Login"},
		{"/api/v1/telegram/login-attempts/{attempt_id}", "get", "getTelegramLoginAttempt", "Telegram Login"},
		{"/api/v1/telegram/login-attempts/{attempt_id}", "delete", "cancelTelegramLoginAttempt", "Telegram Login"},
		{"/api/v1/telegram/login-attempts/{attempt_id}/code", "post", "submitTelegramLoginCode", "Telegram Login"},
		{"/api/v1/telegram/login-attempts/{attempt_id}/password", "post", "submitTelegramLoginPassword", "Telegram Login"},
	}
	for _, route := range want {
		methods, ok := spec.Paths[route.path]
		if !ok {
			t.Errorf("canonical Telegram path %s is missing", route.path)
			continue
		}
		op, ok := methods[route.method]
		if !ok {
			t.Errorf("%s %s is missing", strings.ToUpper(route.method), route.path)
			continue
		}
		if op.OperationID != route.operationID {
			t.Errorf("%s %s operationId = %q, want %q",
				strings.ToUpper(route.method), route.path, op.OperationID, route.operationID)
		}
		if len(op.Tags) != 1 || op.Tags[0] != route.tag {
			t.Errorf("%s %s tags = %v, want [%s]",
				strings.ToUpper(route.method), route.path, op.Tags, route.tag)
		}
		if op.Summary == "" || strings.HasPrefix(op.Summary, "GET ") || strings.HasPrefix(op.Summary, "POST ") {
			t.Errorf("%s %s has an unhelpful summary %q", strings.ToUpper(route.method), route.path, op.Summary)
		}
		if op.Description == "" || strings.Contains(op.Description, "Gateway route.") {
			t.Errorf("%s %s has an unhelpful description", strings.ToUpper(route.method), route.path)
		}
		if _, ok := op.Responses["default"]; ok {
			t.Errorf("%s %s uses a default response instead of explicit status codes",
				strings.ToUpper(route.method), route.path)
		}
	}

	for path := range spec.Paths {
		if strings.HasPrefix(path, "/api/v1/me/telegram-accounts") ||
			path == "/api/v1/telegram/login-attempts/{attempt_id}/cancel" {
			t.Errorf("obsolete Telegram lifecycle path remains: %s", path)
		}
	}
	for _, schema := range []string{
		"TelegramAccount", "TelegramAccountListResponse", "TelegramAccountResponse",
		"TelegramLoginAttempt", "CreateTelegramLoginAttemptRequest",
		"SubmitTelegramLoginCodeRequest", "SubmitTelegramLoginPasswordRequest",
	} {
		if spec.Components.Schemas[schema] == nil {
			t.Errorf("Telegram lifecycle schema %q is missing", schema)
		}
	}
}

func TestOpenAPIAutomationResourcesCarryCanonicalAccountScope(t *testing.T) {
	var spec openAPIDocument
	if err := yaml.Unmarshal(apidocs.OpenAPISpec(), &spec); err != nil {
		t.Fatal(err)
	}

	for _, check := range []struct {
		schema string
		field  string
	}{
		{"WebhookRequest", "account_id"},
		{"WorkflowRequest", "account_id"},
		{"WebhookEventSource", "account_id"},
		{"WebhookEventSource", "managed_channel_id"},
		{"WebhookEventSource", "client_key"},
		{"WebhookEventSource", "telegram_channel_id"},
	} {
		schema := spec.Components.Schemas[check.schema]
		properties, ok := schema["properties"].(map[string]any)
		if !ok {
			t.Errorf("schema %q has no properties", check.schema)
			continue
		}
		if _, ok := properties[check.field]; !ok {
			t.Errorf("schema %q has no %q property", check.schema, check.field)
		}
	}

	for _, check := range []struct {
		schema string
		object string
	}{
		{"ResponsePostApiV1LocalAutomationWebhooks", "webhook"},
		{"ResponseGetApiV1LocalAutomationWebhooksId", "webhook"},
		{"ResponsePatchApiV1LocalAutomationWebhooksId", "webhook"},
		{"ResponsePostApiV1LocalAutomationWorkflows", "workflow"},
		{"ResponseGetApiV1LocalAutomationWorkflowsId", "workflow"},
		{"ResponsePatchApiV1LocalAutomationWorkflowsId", "workflow"},
	} {
		schema := spec.Components.Schemas[check.schema]
		data, ok := schema["properties"].(map[string]any)["data"].(map[string]any)
		if !ok {
			t.Errorf("schema %q has no data properties", check.schema)
			continue
		}
		properties, ok := data["properties"].(map[string]any)
		if !ok {
			t.Errorf("schema %q data has no properties", check.schema)
			continue
		}
		object, ok := properties[check.object].(map[string]any)
		if !ok {
			t.Errorf("schema %q data has no %q object", check.schema, check.object)
			continue
		}
		objectProperties, ok := object["properties"].(map[string]any)
		if !ok {
			t.Errorf("schema %q %s has no properties", check.schema, check.object)
			continue
		}
		if _, ok := objectProperties["account_id"]; !ok {
			t.Errorf("schema %q %s has no account_id property", check.schema, check.object)
		}
	}

	list := spec.Components.Schemas["ResponseGetApiV1LocalAutomationWebhooks"]
	listData, ok := list["properties"].(map[string]any)["data"].(map[string]any)
	if !ok {
		t.Fatal("webhook list response has no data properties")
	}
	listProperties, ok := listData["properties"].(map[string]any)
	if !ok {
		t.Fatal("webhook list response data has no properties")
	}
	webhooks, ok := listProperties["webhooks"].(map[string]any)
	if !ok {
		t.Fatal("webhook list response has no webhooks array")
	}
	items, ok := webhooks["items"].(map[string]any)
	if !ok {
		t.Fatal("webhook list items are not described")
	}
	itemProperties, ok := items["properties"].(map[string]any)
	if !ok {
		t.Fatal("webhook list item has no properties")
	}
	if _, ok := itemProperties["account_id"]; !ok {
		t.Error("webhook list item has no account_id property")
	}

	workflowList := spec.Components.Schemas["ResponseGetApiV1LocalAutomationWorkflows"]
	workflowListData, ok := workflowList["properties"].(map[string]any)["data"].(map[string]any)
	if !ok {
		t.Fatal("workflow list response has no data properties")
	}
	workflowListProperties, ok := workflowListData["properties"].(map[string]any)
	if !ok {
		t.Fatal("workflow list response data has no properties")
	}
	workflows, ok := workflowListProperties["workflows"].(map[string]any)
	if !ok {
		t.Fatal("workflow list response has no workflows array")
	}
	workflowItems, ok := workflows["items"].(map[string]any)
	if !ok {
		t.Fatal("workflow list items are not described")
	}
	workflowItemProperties, ok := workflowItems["properties"].(map[string]any)
	if !ok {
		t.Fatal("workflow list item has no properties")
	}
	if _, ok := workflowItemProperties["account_id"]; !ok {
		t.Error("workflow list item has no account_id property")
	}

	event := spec.Components.Schemas["WebhookEvent"]
	eventProperties, ok := event["properties"].(map[string]any)
	if !ok {
		t.Fatal("webhook event has no properties")
	}
	eventData, ok := eventProperties["data"].(map[string]any)
	if !ok {
		t.Fatal("webhook event has no data object")
	}
	eventDataProperties, ok := eventData["properties"].(map[string]any)
	if !ok {
		t.Fatal("webhook event data has no properties")
	}
	eventSource, ok := eventDataProperties["source"].(map[string]any)
	if !ok || eventSource["$ref"] != "#/components/schemas/WebhookEventSource" {
		t.Error("webhook event data.source does not use WebhookEventSource")
	}
}

func checkSchemaRef(t *testing.T, schemas map[string]map[string]any, operation string, schema map[string]any) {
	t.Helper()
	checkRefs(t, schemas, operation, schema)
}

func checkRefs(t *testing.T, schemas map[string]map[string]any, location string, value any) {
	t.Helper()
	switch value := value.(type) {
	case map[string]any:
		if ref, ok := value["$ref"].(string); ok {
			const prefix = "#/components/schemas/"
			if !strings.HasPrefix(ref, prefix) {
				t.Errorf("%s has unsupported schema ref %q", location, ref)
			} else if name := strings.TrimPrefix(ref, prefix); schemas[name] == nil {
				t.Errorf("%s references missing schema %q", location, name)
			}
		}
		for key, child := range value {
			checkRefs(t, schemas, location+"."+key, child)
		}
	case []any:
		for i, child := range value {
			checkRefs(t, schemas, fmt.Sprintf("%s[%d]", location, i), child)
		}
	}
}
