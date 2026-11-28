package gateway_test

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/mirza/telesync/internal/channelstore"
	"github.com/mirza/telesync/internal/gateway"
)

func scopedWebhookBody(t *testing.T, accountID string, sourceIDs ...int64) string {
	t.Helper()
	return autoJSON(t, map[string]any{
		"account_id":         accountID,
		"name":               "Scoped receiver",
		"description":        "account-scoped source",
		"enabled":            true,
		"url":                autoWebhookURL,
		"method":             "POST",
		"auth_mode":          "hmac",
		"secret":             autoSecret,
		"timeout_ms":         5000,
		"max_attempts":       5,
		"source_channel_ids": sourceIDs,
	})
}

func TestWebhookRequiresAndReturnsItsExplicitAccount(t *testing.T) {
	e := newAutoEnv(t)
	owner := e.account(t, "webhook-explicit-account", channelstore.GlobalPermissions()...)
	accountID := e.sessionAccount(t, owner, "official", channelstore.NetworkTelegram, readyWorker())
	source := e.ownedChannelRow(t, accountID, "official", 2001)
	e.grantChannelView(t, owner, source.ID)

	rec := e.call(t, owner.token, http.MethodPost, autoAPI+"/webhooks",
		scopedWebhookBody(t, "", source.ID))
	autoFail(t, rec, http.StatusBadRequest, gateway.CodeInvalidInput)
	if !strings.Contains(rec.Body.String(), "account_id") {
		t.Fatalf("missing-account response = %s, want account_id validation", rec.Body.String())
	}

	rec = e.call(t, owner.token, http.MethodPost, autoAPI+"/webhooks",
		scopedWebhookBody(t, accountID, source.ID))
	autoCreated(t, rec)
	var created struct {
		Webhook struct {
			ID               int64   `json:"id"`
			AccountID        string  `json:"account_id"`
			SourceChannelIDs []int64 `json:"source_channel_ids"`
		} `json:"webhook"`
	}
	autoDecode(t, rec, &created)
	if created.Webhook.AccountID != accountID {
		t.Fatalf("webhook account_id = %q, want %q", created.Webhook.AccountID, accountID)
	}
	if len(created.Webhook.SourceChannelIDs) != 1 || created.Webhook.SourceChannelIDs[0] != source.ID {
		t.Fatalf("webhook sources = %v, want local channel %d", created.Webhook.SourceChannelIDs, source.ID)
	}
}

func TestWebhookRejectsSourcesOutsideItsSelectedAccount(t *testing.T) {
	e := newAutoEnv(t)
	owner := e.account(t, "webhook-source-account", channelstore.GlobalPermissions()...)
	accountA := e.sessionAccount(t, owner, "official", channelstore.NetworkTelegram, readyWorker())
	accountB := e.sessionAccount(t, owner, "official", channelstore.NetworkTelegram, readyWorker())
	sourceB := e.ownedChannelRow(t, accountB, "official", 2002)
	e.grantChannelView(t, owner, sourceB.ID)

	rec := e.call(t, owner.token, http.MethodPost, autoAPI+"/webhooks",
		scopedWebhookBody(t, accountA, sourceB.ID))
	autoFail(t, rec, http.StatusBadRequest, gateway.CodeInvalidInput)
	if !strings.Contains(strings.ToLower(rec.Body.String()), "account") {
		t.Fatalf("mismatched-source response = %s, want account-scoped validation", rec.Body.String())
	}

	page := e.call(t, owner.token, http.MethodGet, autoAPI+"/webhooks", "")
	autoOK(t, page)
	var listed struct {
		Webhooks []any `json:"webhooks"`
	}
	autoDecode(t, page, &listed)
	if len(listed.Webhooks) != 0 {
		t.Fatalf("mismatched account/source persisted %d webhook(s)", len(listed.Webhooks))
	}
}

func TestWebhookUpdateCanMoveBetweenOwnedAccountsWithNewSources(t *testing.T) {
	e := newAutoEnv(t)
	owner := e.account(t, "webhook-account-move", channelstore.GlobalPermissions()...)
	accountA := e.sessionAccount(t, owner, "official", channelstore.NetworkTelegram, readyWorker())
	accountB := e.sessionAccount(t, owner, "official", channelstore.NetworkTelegram, readyWorker())
	sourceA := e.ownedChannelRow(t, accountA, "official", 2003)
	sourceB := e.ownedChannelRow(t, accountB, "official", 2004)
	e.grantChannelView(t, owner, sourceA.ID, sourceB.ID)

	rec := e.call(t, owner.token, http.MethodPost, autoAPI+"/webhooks",
		scopedWebhookBody(t, accountA, sourceA.ID))
	autoCreated(t, rec)
	var created struct {
		Webhook struct {
			ID int64 `json:"id"`
		} `json:"webhook"`
	}
	autoDecode(t, rec, &created)

	// Older PATCH clients do not know account_id. Omitting it must preserve the
	// webhook's saved binding rather than unbinding it or picking another one.
	rec = e.call(t, owner.token, http.MethodPatch,
		autoAPI+"/webhooks/"+strconv.FormatInt(created.Webhook.ID, 10),
		autoJSON(t, map[string]any{"name": "Still account A"}))
	autoOK(t, rec)
	var unchanged struct {
		Webhook struct {
			AccountID string `json:"account_id"`
		} `json:"webhook"`
	}
	autoDecode(t, rec, &unchanged)
	if unchanged.Webhook.AccountID != accountA {
		t.Fatalf("omitted account_id changed binding to %q, want %q", unchanged.Webhook.AccountID, accountA)
	}

	rec = e.call(t, owner.token, http.MethodPatch,
		autoAPI+"/webhooks/"+strconv.FormatInt(created.Webhook.ID, 10),
		autoJSON(t, map[string]any{"account_id": ""}))
	autoFail(t, rec, http.StatusBadRequest, gateway.CodeInvalidInput)

	rec = e.call(t, owner.token, http.MethodPatch,
		autoAPI+"/webhooks/"+strconv.FormatInt(created.Webhook.ID, 10),
		scopedWebhookBody(t, accountB, sourceB.ID))
	autoOK(t, rec)
	var updated struct {
		Webhook struct {
			AccountID        string  `json:"account_id"`
			SourceChannelIDs []int64 `json:"source_channel_ids"`
		} `json:"webhook"`
	}
	autoDecode(t, rec, &updated)
	if updated.Webhook.AccountID != accountB {
		t.Fatalf("updated account_id = %q, want %q", updated.Webhook.AccountID, accountB)
	}
	if len(updated.Webhook.SourceChannelIDs) != 1 || updated.Webhook.SourceChannelIDs[0] != sourceB.ID {
		t.Fatalf("updated sources = %v, want local channel %d", updated.Webhook.SourceChannelIDs, sourceB.ID)
	}
}

func TestWebhookAccountMustBelongToTheAuthenticatedOwner(t *testing.T) {
	e := newAutoEnv(t)
	owner := e.account(t, "webhook-account-owner", channelstore.GlobalPermissions()...)
	other := e.account(t, "webhook-account-other", channelstore.GlobalPermissions()...)
	accountID := e.sessionAccount(t, owner, "official", channelstore.NetworkTelegram, readyWorker())
	foreignAccountID := e.sessionAccount(t, other, "official", channelstore.NetworkTelegram, readyWorker())
	source := e.ownedChannelRow(t, accountID, "official", 2006)
	e.grantChannelView(t, owner, source.ID)

	rec := e.call(t, owner.token, http.MethodPost, autoAPI+"/webhooks",
		scopedWebhookBody(t, foreignAccountID, source.ID))
	autoFail(t, rec, http.StatusNotFound, gateway.CodeNotFound)

	page := e.call(t, owner.token, http.MethodGet, autoAPI+"/webhooks", "")
	autoOK(t, page)
	var listed struct {
		Webhooks []any `json:"webhooks"`
	}
	autoDecode(t, page, &listed)
	if len(listed.Webhooks) != 0 {
		t.Fatalf("foreign account request persisted %d webhook(s)", len(listed.Webhooks))
	}
}

func TestWorkflowSourceAccountClaimMustMatchItsManagedChannel(t *testing.T) {
	e := newAutoEnv(t)
	token := e.workflowOwnerToken(t)
	source := e.channelWithID(t, 2005)

	body := func(accountID string) string {
		return autoJSON(t, map[string]any{
			"managed_channel_id": source,
			"account_id":         accountID,
			"enabled":            false,
			"destinations":       []any{},
		})
	}

	rec := e.call(t, token, http.MethodPost, autoAPI+"/workflows", body("acc_not_the_source"))
	autoFail(t, rec, http.StatusBadRequest, gateway.CodeInvalidInput)
	if !strings.Contains(strings.ToLower(rec.Body.String()), "account") {
		t.Fatalf("mismatched-source response = %s, want account claim validation", rec.Body.String())
	}

	rec = e.call(t, token, http.MethodPost, autoAPI+"/workflows", body(e.accountID))
	autoCreated(t, rec)
	var created struct {
		Workflow struct {
			AccountID string `json:"account_id"`
			Channel   *struct {
				ID                int64  `json:"id"`
				ClientKey         string `json:"client_key"`
				TelegramChannelID int64  `json:"telegram_channel_id"`
			} `json:"channel"`
		} `json:"workflow"`
	}
	autoDecode(t, rec, &created)
	if created.Workflow.AccountID != e.accountID {
		t.Fatalf("workflow account_id = %q, want %q", created.Workflow.AccountID, e.accountID)
	}
	if created.Workflow.Channel == nil ||
		created.Workflow.Channel.ID != source ||
		created.Workflow.Channel.ClientKey != "official" ||
		created.Workflow.Channel.TelegramChannelID != 2005 {
		t.Fatalf("source channel identity = %+v", created.Workflow.Channel)
	}
}
