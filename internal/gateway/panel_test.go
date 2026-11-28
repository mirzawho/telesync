package gateway_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/mirza/telesync/internal/channelstore"
	"github.com/mirza/telesync/internal/gateway"
)

// The panel tree as `make panel` embeds it: one page whose links are absolute,
// under the mount prefix it was built for, and its assets.
var panelTree = fstest.MapFS{
	"index.html": {Data: []byte(`<!doctype html><html lang="fa" dir="rtl"><head>` +
		`<link rel="stylesheet" href="/admin/assets/app.css"></head>` +
		`<body><div id="root"></div><script type="module" src="/admin/assets/app.js"></script></body></html>`)},
	"assets/app.js":  {Data: []byte(`console.log("panel")`)},
	"assets/app.css": {Data: []byte(`body{color:red}`)},
	"favicon.svg":    {Data: []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`)},
}

// newPanelEnv is the gateway mounted at /admin with the panel beside its API,
// the way the daemon serves it.
func newPanelEnv(t *testing.T) *accountEnv {
	t.Helper()
	return newAccountEnv(t, registry{"official": readyWorker()}, func(c *gateway.Config) {
		c.AdminBasePath = "/admin"
		c.Panel = http.StripPrefix("/admin", http.FileServerFS(panelTree))
		c.Docs = pageSite{}
	})
}

// pageSite answers every documentation path with a page, so the docs routes
// are reachable without the generator's rendered tree.
type pageSite struct{}

func (pageSite) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte("DOCS-PAGE"))
}

// anonymous builds a request with no credential: send reserves "" for the
// suite's default caller, so this one is made directly.
func (env *accountEnv) anonymous(t *testing.T, method, path string) *http.Response {
	t.Helper()
	return env.doRaw(t, httptest.NewRequest(method, path, nil))
}

// The panel is embedded, not served from disk: every route of the app renders
// its one page, and the page's own links are what the mount expects.
func TestPanelPageAndAssetsAreServedUnderTheBasePath(t *testing.T) {
	env := newPanelEnv(t)

	for _, path := range []string{"/admin", "/admin/", "/admin/login", "/admin/categories"} {
		resp := env.anonymous(t, http.MethodGet, path)
		body := bodyOf(resp)
		if resp.StatusCode != http.StatusOK || !strings.Contains(body, `<div id="root">`) {
			t.Fatalf("GET %s = %d, want the panel page: %s", path, resp.StatusCode, body)
		}
		if !strings.Contains(body, `href="/admin/assets/app.css"`) ||
			!strings.Contains(body, `src="/admin/assets/app.js"`) {
			t.Fatalf("GET %s: the page's links are not under /admin: %s", path, body)
		}
	}

	// The files are requested the way a browser requests them: no credential,
	// and fetch metadata that says a script is wanted, not a page.
	files := map[string]string{
		"/admin/assets/app.js":  `console.log`,
		"/admin/assets/app.css": `color:red`,
		"/admin/favicon.svg":    `<svg`,
	}
	for path, want := range files {
		hreq := httptest.NewRequest(http.MethodGet, path, nil)
		hreq.Header.Set("Sec-Fetch-Dest", "script")
		resp := env.doRaw(t, hreq)
		if resp.StatusCode != http.StatusOK || !strings.Contains(bodyOf(resp), want) {
			t.Fatalf("GET %s = %d, want %q", path, resp.StatusCode, want)
		}
		head := httptest.NewRequest(http.MethodHead, path, nil)
		head.Header.Set("Sec-Fetch-Dest", "script")
		if resp := env.doRaw(t, head); resp.StatusCode != http.StatusOK {
			t.Fatalf("HEAD %s = %d, want 200", path, resp.StatusCode)
		}
	}

	// Nothing else is the panel: a missing asset is a 404, not the page.
	missing := httptest.NewRequest(http.MethodGet, "/admin/assets/missing.js", nil)
	missing.Header.Set("Sec-Fetch-Dest", "script")
	if resp := env.doRaw(t, missing); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("a missing asset = %d, want 404", resp.StatusCode)
	}
}

// The panel, documentation and health check are public; the root API requires
// authentication, independently of the panel mount.
func TestPagesNeedNoCredential(t *testing.T) {
	env := newPanelEnv(t)
	for _, path := range []string{"/admin", "/admin/login", "/admin/dashboard", "/healthz", "/docs"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Sec-Fetch-Mode", "navigate")
		if resp := env.doRaw(t, req); resp.StatusCode != http.StatusOK {
			t.Errorf("anonymous GET %s = %d", path, resp.StatusCode)
		}
	}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	if resp := env.doRaw(t, req); resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("anonymous root API me = %d, want 401", resp.StatusCode)
	}
}

// A page navigation (the browser asks for a document) that names no file is
// the app's own route; a fetch for data is not, and gets no page.
func TestPanelPageIsOnlyForNavigations(t *testing.T) {
	env := newPanelEnv(t)
	hreq := httptest.NewRequest(http.MethodGet, "/admin/categories", nil)
	hreq.Header.Set("Accept", "text/html,application/xhtml+xml")
	if resp := env.doRaw(t, hreq); resp.StatusCode != http.StatusOK {
		t.Fatalf("a navigation = %d, want the page", resp.StatusCode)
	}

	hreq = httptest.NewRequest(http.MethodGet, "/admin/data.json", nil)
	hreq.Header.Set("Accept", "application/json")
	if resp := env.doRaw(t, hreq); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("a data request for an unknown path = %d, want 404", resp.StatusCode)
	}
}

// The API stays at the origin root when the admin panel has its own mount.
func TestAPIAnswersAtTheOriginRoot(t *testing.T) {
	env := newPanelEnv(t)
	who := env.account(t, "alice", channelstore.PermissionUsersView)

	hreq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login",
		strings.NewReader(`{"username":"alice","password":"password-alice"}`))
	hreq.Header.Set("Content-Type", "application/json")
	resp := env.doRaw(t, hreq)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("root login = %d: %s", resp.StatusCode, bodyOf(resp))
	}
	token := decode[loginResponse](t, resp).AccessToken
	if token == "" {
		t.Fatal("root login issued no token")
	}

	if resp := env.send(t, token, http.MethodGet, "/api/v1/auth/me", ""); resp.StatusCode != http.StatusOK {
		t.Fatalf("root me = %d: %s", resp.StatusCode, bodyOf(resp))
	}
	if resp := env.send(t, who.token, http.MethodGet, "/api/v1/local/categories", ""); resp.StatusCode != http.StatusOK {
		t.Fatalf("root categories = %d: %s", resp.StatusCode, bodyOf(resp))
	}

	for _, path := range []string{
		"/admin/api/v1/auth/me",
		"/admin/api/v1/local/categories",
		"/admin/api/v1/telegram/accounts/test/channels",
	} {
		if resp := env.anonymous(t, http.MethodGet, path); resp.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, resp.StatusCode)
		}
	}
}

// A refused request names the login page at its mounted address, so the hint
// a caller reads is a URL that exists.
func TestUnauthenticatedRequestNamesTheMountedLogin(t *testing.T) {
	env := newPanelEnv(t)

	hreq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	hreq.Header.Set("Accept", "application/json")
	resp := env.doRaw(t, hreq)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("me without a token = %d, want 401", resp.StatusCode)
	}
	if body := bodyOf(resp); !strings.Contains(body, "/api/v1/auth/login") {
		t.Fatalf("the login hint does not name the root API login: %s", body)
	}
}

func TestAdminAndAPIRoutesAreIndependent(t *testing.T) {
	env := newPanelEnv(t)

	// The API remains at the origin root even while the panel lives at /admin.
	for _, path := range []string{
		"/api/v1/auth/me",
		"/api/v1/local/channels/10",
	} {
		resp := env.anonymous(t, http.MethodGet, path)
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("GET %s = %d, want API authentication response 401", path, resp.StatusCode)
		}
	}

	for _, request := range []struct{ method, path string }{
		{http.MethodPost, "/admin/api/v1/auth/login"},
		{http.MethodGet, "/admin/api/v1/auth/me"},
		{http.MethodGet, "/admin/api/v1/local/channels/10"},
		{http.MethodGet, "/admin/api/v1/telegram/accounts/test/channels"},
	} {
		resp := env.anonymous(t, request.method, request.path)
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("%s %s = %d, want 404 (not an API alias or SPA page)",
				request.method, request.path, resp.StatusCode)
		}
	}

	for _, path := range []string{"/admin", "/admin/", "/admin/channels/10"} {
		resp := env.anonymous(t, http.MethodGet, path)
		if resp.StatusCode != http.StatusOK ||
			!strings.Contains(bodyOf(resp), `<div id="root">`) {
			t.Errorf("GET %s = %d, want admin SPA document: %s",
				path, resp.StatusCode, bodyOf(resp))
		}
	}

	unknown := env.anonymous(t, http.MethodGet, "/api/v1/nonexistent")
	if unknown.StatusCode != http.StatusNotFound ||
		strings.Contains(bodyOf(unknown), `<div id="root">`) {
		t.Errorf("unknown API route = %d, want non-SPA 404: %s",
			unknown.StatusCode, bodyOf(unknown))
	}
}

func TestChangingAdminBasePathDoesNotMoveAPI(t *testing.T) {
	env := newAccountEnv(t, registry{"official": readyWorker()}, func(c *gateway.Config) {
		c.AdminBasePath = "/control-panel"
		c.Panel = http.StripPrefix("/control-panel", http.FileServerFS(panelTree))
	})

	if resp := env.anonymous(t, http.MethodGet, "/api/v1/auth/me"); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("root API = %d, want 401 regardless of admin mount", resp.StatusCode)
	}
	if resp := env.anonymous(t, http.MethodGet, "/control-panel/channels"); resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /control-panel/channels = %d, want panel page", resp.StatusCode)
	}
	if resp := env.anonymous(t, http.MethodGet, "/admin/api/v1/auth/me"); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("old admin-prefixed API = %d, want 404", resp.StatusCode)
	}
}
