package gateway_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mirza/telesync/internal/gateway"
)

func TestCORSPreflightIsGlobalAndUnauthenticated(t *testing.T) {
	env := newEnv(t, nil, func(c *gateway.Config) {
		c.AdminBasePath = "/admin"
	})

	for _, path := range []string{
		"/api/v1/auth/login",
		"/api/v1/local/channels",
		"/admin/assets/app.js",
	} {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodOptions, path, strings.NewReader("not-json"))
			req.Header.Set("Origin", "https://unlisted.example:9443")
			req.Header.Set("Access-Control-Request-Method", http.MethodPatch)
			req.Header.Set("Access-Control-Request-Headers", "authorization, content-type, idempotency-key, x-client-trace")

			rec := httptest.NewRecorder()
			env.handler.ServeHTTP(rec, req)
			resp := rec.Result()
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusNoContent {
				t.Fatalf("status = %d, want 204", resp.StatusCode)
			}
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatalf("read body: %v", err)
			}
			if len(body) != 0 {
				t.Fatalf("preflight body = %q, want empty", body)
			}
			assertCORSHeaders(t, resp.Header)

			for _, method := range []string{
				http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch,
				http.MethodDelete, http.MethodHead, http.MethodOptions,
			} {
				if !headerTokenContains(resp.Header.Get("Access-Control-Allow-Methods"), method) {
					t.Errorf("Access-Control-Allow-Methods %q does not include %s",
						resp.Header.Get("Access-Control-Allow-Methods"), method)
				}
			}
			for _, header := range []string{
				"Authorization", "Content-Type", "Idempotency-Key", "X-Client-Trace",
			} {
				if !headerTokenContains(resp.Header.Get("Access-Control-Allow-Headers"), header) {
					t.Errorf("Access-Control-Allow-Headers %q does not include %s",
						resp.Header.Get("Access-Control-Allow-Headers"), header)
				}
			}
			if got := resp.Header.Get("Access-Control-Max-Age"); got != "86400" {
				t.Errorf("Access-Control-Max-Age = %q, want 86400", got)
			}
		})
	}
}

func TestCORSHeadersCoverSuccessAndErrorsWithoutChangingAuthorization(t *testing.T) {
	env := newEnv(t, nil)

	tests := []struct {
		name       string
		method     string
		path       string
		authorized bool
		wantStatus int
	}{
		{name: "success with bearer token", method: http.MethodGet, path: "/api/v1/telegram", authorized: true, wantStatus: http.StatusOK},
		{name: "protected request remains unauthorized", method: http.MethodGet, path: "/api/v1/telegram", wantStatus: http.StatusUnauthorized},
		{name: "bad request", method: http.MethodGet, path: "/api/v1/telegram?unexpected=value", authorized: true, wantStatus: http.StatusBadRequest},
		{name: "not found", method: http.MethodGet, path: "/not-a-route", wantStatus: http.StatusNotFound},
		{name: "method not allowed", method: http.MethodPost, path: "/api/v1/telegram", authorized: true, wantStatus: http.StatusMethodNotAllowed},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			req.Header.Set("Origin", "custom-scheme://arbitrary-host:1234")
			req.Header.Set("X-Client-Trace", "cors-test")
			if tc.authorized {
				req.Header.Set("Authorization", "Bearer "+env.session)
			}
			rec := httptest.NewRecorder()
			env.handler.ServeHTTP(rec, req)

			resp := rec.Result()
			defer resp.Body.Close()
			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("status = %d, want %d", resp.StatusCode, tc.wantStatus)
			}
			assertCORSHeaders(t, resp.Header)
			if !headerTokenContains(resp.Header.Get("Access-Control-Allow-Headers"), "Authorization") {
				t.Errorf("Authorization is not explicitly allowed")
			}
		})
	}
}

func TestCORSHeadersCoverMediaStreamingResponse(t *testing.T) {
	payload := "streamed media"
	env, worker := streamEnv(t)
	worker.mediaSize = int64(len(payload))
	worker.mediaBody = func(context.Context) io.ReadCloser {
		return io.NopCloser(strings.NewReader(payload))
	}

	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/telegram/cat/channels/6/messages/24/media", nil)
	req.Header.Set("Origin", "https://arbitrary-client.invalid")
	req.Header.Set("Authorization", "Bearer "+env.session)
	rec := httptest.NewRecorder()
	env.handler.ServeHTTP(rec, req)

	resp := rec.Result()
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read media body: %v", err)
	}
	if string(body) != payload {
		t.Fatalf("media body = %q, want %q", body, payload)
	}
	assertCORSHeaders(t, resp.Header)
}

func TestCORSHeadersCoverPanelDocsAndServerErrors(t *testing.T) {
	env := newEnv(t, nil, func(c *gateway.Config) {
		c.AdminBasePath = "/admin"
		c.Panel = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/admin/denied":
				http.Error(w, "forbidden", http.StatusForbidden)
			case "/admin/limited":
				http.Error(w, "rate limited", http.StatusTooManyRequests)
			case "/admin/failure":
				http.Error(w, "internal error", http.StatusInternalServerError)
			default:
				w.WriteHeader(http.StatusOK)
			}
		})
		c.Docs = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		})
	})

	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{name: "panel asset", path: "/admin/assets/app.js", wantStatus: http.StatusOK},
		{name: "documentation", path: "/docs", wantStatus: http.StatusOK},
		{name: "forbidden", path: "/admin/denied", wantStatus: http.StatusForbidden},
		{name: "rate limited", path: "/admin/limited", wantStatus: http.StatusTooManyRequests},
		{name: "internal server error", path: "/admin/failure", wantStatus: http.StatusInternalServerError},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			req.Header.Set("Origin", "https://random-origin.example")
			req.Header.Set("Accept", "application/javascript")
			rec := httptest.NewRecorder()
			env.handler.ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			assertCORSHeaders(t, rec.Header())
		})
	}
}

func assertCORSHeaders(t *testing.T, headers http.Header) {
	t.Helper()
	if got := headers.Get("Access-Control-Allow-Origin"); got != "*" {
		t.Errorf("Access-Control-Allow-Origin = %q, want *", got)
	}
	if headers.Get("Access-Control-Allow-Credentials") != "" {
		t.Errorf("Access-Control-Allow-Credentials = %q, want absent",
			headers.Get("Access-Control-Allow-Credentials"))
	}
	for _, name := range []string{
		"X-Request-Id", "Content-Disposition", "Content-Range",
		"Idempotent-Replay", "Idempotent-Outcome", "Retry-After",
	} {
		if !headerTokenContains(headers.Get("Access-Control-Expose-Headers"), name) {
			t.Errorf("Access-Control-Expose-Headers %q does not include %s",
				headers.Get("Access-Control-Expose-Headers"), name)
		}
	}
}

func headerTokenContains(value, token string) bool {
	for _, part := range strings.Split(value, ",") {
		if strings.EqualFold(strings.TrimSpace(part), token) {
			return true
		}
	}
	return false
}
