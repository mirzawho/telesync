// Package apiref serves Scalar and the embedded OpenAPI document.
package apiref

import (
	"fmt"
	"html/template"
	"net/http"
)

const (
	docsPath = "/docs"
	specPath = "/docs/openapi.yaml"
)

// NewHandler serves only the root-mounted Scalar page and OpenAPI document.
func NewHandler(spec []byte) http.Handler {
	return handler{spec: append([]byte(nil), spec...)}
}

type handler struct {
	spec []byte
}

func (h handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	switch r.URL.Path {
	case docsPath, docsPath + "/":
		h.serveScalar(w, r)
	case specPath:
		h.serveSpec(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (h handler) serveScalar(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy",
		"default-src 'none'; script-src https://cdn.jsdelivr.net; connect-src 'self'; "+
			"style-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net; img-src 'self' data: https:; "+
			"font-src 'self' data: https://cdn.jsdelivr.net; worker-src blob:; base-uri 'none'; "+
			"form-action 'none'; frame-ancestors 'none'")
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodHead {
		return
	}
	_, _ = fmt.Fprintf(w, scalarHTML, template.HTMLEscapeString(specPath))
}

func (h handler) serveSpec(w http.ResponseWriter, r *http.Request) {
	if len(h.spec) == 0 {
		http.Error(w, "OpenAPI document unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(h.spec)
	}
}

const scalarHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>telesync Scalar API reference</title>
</head>
<body>
  <script id="api-reference" data-url="%s"></script>
  <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference@1.83.0/dist/browser/standalone.js"></script>
</body>
</html>
`
