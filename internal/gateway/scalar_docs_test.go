package gateway_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	apidocs "github.com/mirza/telesync/docs"
	"github.com/mirza/telesync/internal/apiref"
	"github.com/mirza/telesync/internal/gateway"
)

func TestScalarDocsAndOpenAPIArePublicWithoutOpeningTheAPI(t *testing.T) {
	env := newEnv(t, registry{"official": readyWorker()}, func(c *gateway.Config) {
		c.Docs = apiref.NewHandler(apidocs.OpenAPISpec())
		c.Operator = "operator-token"
	})

	anonymousGet := func(path string) *http.Response {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		env.handler.ServeHTTP(rec, req)
		return rec.Result()
	}

	docs := anonymousGet("/docs")
	if docs.StatusCode != http.StatusOK {
		t.Fatalf("GET /docs without credentials: status = %d", docs.StatusCode)
	}
	defer docs.Body.Close()
	if contentType := docs.Header.Get("Content-Type"); contentType != "text/html; charset=utf-8" {
		t.Fatalf("GET /docs content type = %q", contentType)
	}
	docsBody, err := io.ReadAll(docs.Body)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Scalar",
		`id="api-reference" data-url="/docs/openapi.yaml"`,
		"https://cdn.jsdelivr.net/npm/@scalar/api-reference@1.83.0/dist/browser/standalone.js",
	} {
		if !strings.Contains(string(docsBody), want) {
			t.Errorf("GET /docs body does not initialize Scalar from %q", want)
		}
	}

	for _, path := range []string{"/docs/", "/docs/openapi.yaml"} {
		response := anonymousGet(path)
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			t.Errorf("GET %s without credentials: status = %d", path, response.StatusCode)
		}
		if path == "/docs/openapi.yaml" {
			if contentType := response.Header.Get("Content-Type"); !strings.Contains(contentType, "yaml") {
				t.Errorf("GET %s content type = %q, want YAML", path, contentType)
			}
			spec, err := io.ReadAll(response.Body)
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"openapi: 3.", "BearerAuth"} {
				if !strings.Contains(string(spec), want) {
					t.Errorf("OpenAPI response does not contain %q", want)
				}
			}
		}
	}

	protected := anonymousGet("/api/v1/telegram/official/health")
	defer protected.Body.Close()
	if protected.StatusCode != http.StatusUnauthorized {
		t.Fatalf("GET protected API without credentials: status = %d, want 401", protected.StatusCode)
	}
}

func TestScalarDocsStayAtTheOriginRootWithAdminMounted(t *testing.T) {
	env := newEnv(t, registry{"official": readyWorker()}, func(c *gateway.Config) {
		c.Docs = apiref.NewHandler(apidocs.OpenAPISpec())
		c.AdminBasePath = "/admin"
	})

	for _, path := range []string{"/docs", "/docs/", "/docs/openapi.yaml"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		env.handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("GET %s: status = %d", path, rec.Code)
		}
		if strings.HasSuffix(path, "/docs") && !strings.Contains(rec.Body.String(), `data-url="/docs/openapi.yaml"`) {
			t.Errorf("GET %s did not use the root OpenAPI URL", path)
		}
		if strings.HasSuffix(path, "/docs/") && !strings.Contains(rec.Body.String(), `data-url="/docs/openapi.yaml"`) {
			t.Errorf("GET %s did not use the root OpenAPI URL", path)
		}
	}
	for _, path := range []string{"/admin/docs", "/admin/docs/openapi.yaml"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		env.handler.ServeHTTP(rec, req)
		if rec.Code == http.StatusOK || strings.Contains(rec.Header().Get("Content-Type"), "yaml") {
			t.Errorf("GET %s was served as documentation: status=%d content-type=%q",
				path, rec.Code, rec.Header().Get("Content-Type"))
		}
	}
}
