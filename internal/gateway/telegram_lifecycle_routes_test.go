package gateway_test

import (
	"net/http"
	"testing"
)

func TestTelegramLifecycleUsesCanonicalResourceRoutes(t *testing.T) {
	env := newAccountsEnv(t)

	t.Run("account collection", func(t *testing.T) {
		raw := env.wantOK(t, env.a.identity, http.MethodGet, "/api/v1/telegram/accounts", "")
		ids := accountIDsOf(t, raw)
		if len(ids) != 1 || ids[0] != env.a.account.ID {
			t.Fatalf("A's accounts = %v, want only %s", ids, env.a.account.ID)
		}
	})

	t.Run("owned account detail", func(t *testing.T) {
		env.wantOK(t, env.a.identity, http.MethodGet,
			"/api/v1/telegram/accounts/"+env.a.account.ID, "")
	})

	t.Run("login attempt resource", func(t *testing.T) {
		env.wantCode(t, env.a.identity, http.MethodGet,
			"/api/v1/telegram/login-attempts/lga_unknown", "",
			http.StatusNotFound, "login_attempt_invalid")
	})

	t.Run("all legacy routes are absent", func(t *testing.T) {
		old := []struct {
			method, path, payload string
		}{
			{http.MethodGet, "/api/v1/me/telegram-accounts", ""},
			{http.MethodPost, "/api/v1/me/telegram-accounts/login/start",
				`{"server_key":"official","method":"phone","phone_number":"+15551234567"}`},
			{http.MethodGet, "/api/v1/me/telegram-accounts/login/lga_old", ""},
			{http.MethodPost, "/api/v1/me/telegram-accounts/login/lga_old/code", `{"code":"12345"}`},
			{http.MethodPost, "/api/v1/me/telegram-accounts/login/lga_old/password", `{"password":"secret"}`},
			{http.MethodPost, "/api/v1/me/telegram-accounts/login/lga_old/cancel", ""},
			{http.MethodGet, "/api/v1/me/telegram-accounts/" + env.a.account.ID, ""},
			{http.MethodDelete, "/api/v1/me/telegram-accounts/" + env.a.account.ID, ""},
			{http.MethodPost, "/api/v1/me/telegram-accounts/" + env.a.account.ID + "/disconnect", ""},
			{http.MethodPost, "/api/v1/me/telegram-accounts/" + env.a.account.ID + "/logout", ""},
		}
		for _, route := range old {
			env.wantCode(t, env.a.identity, route.method, route.path, route.payload,
				http.StatusNotFound, "not_found")
		}
	})
}
