package gateway_test

import (
	"net/http"
	"testing"

	"github.com/mirza/telesync/internal/accountauth"
	"github.com/mirza/telesync/internal/gateway"
)

func TestLoginStartNormalizesPersianPhoneDigits(t *testing.T) {
	env := newAccountsEnv(t)
	logins := &loginStartRecorder{}
	cfg := env.handlerConfig()
	cfg.Logins = logins
	cfg.Servers = []gateway.ServerInfo{{Key: "official", Type: "official", Enabled: true}}
	env.useConfig(cfg)

	env.wantOK(t, env.a.identity, http.MethodPost, "/api/v1/telegram/login-attempts",
		`{"server_key":"official","method":"phone","phone_number":"+۹۸۹۱۲۳۴۵۶۷۸۹"}`)

	if logins.calls != 1 ||
		logins.req.Method != accountauth.MethodPhone ||
		logins.req.Phone != "+989123456789" {
		t.Fatalf("login start calls=%d request=%+v; want phone +989123456789",
			logins.calls, logins.req)
	}
}
