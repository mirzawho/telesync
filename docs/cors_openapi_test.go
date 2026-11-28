package docs_test

import (
	"strings"
	"testing"

	apidocs "github.com/mirza/telesync/docs"
)

func TestOpenAPIDocDescribesGlobalCORSBehavior(t *testing.T) {
	spec := strings.Join(strings.Fields(string(apidocs.OpenAPISpec())), " ")
	for _, required := range []string{
		"Access-Control-Allow-Origin: *",
		"Access-Control-Allow-Credentials",
		"GET, POST, PUT, PATCH, DELETE, HEAD, and OPTIONS",
		"Authorization",
		"Idempotency-Key",
		"X-Request-Id",
		"Content-Disposition",
		"Content-Range",
		"Idempotent-Replay",
		"Retry-After",
		"204",
		"86400",
	} {
		if !strings.Contains(spec, required) {
			t.Errorf("OpenAPI description does not document %q", required)
		}
	}
}
