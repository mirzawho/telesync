package gateway_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/mirza/telesync/internal/automation"
	"github.com/mirza/telesync/internal/automation/publishing"
	"github.com/mirza/telesync/internal/channelcopy"
	"github.com/mirza/telesync/internal/channelstore"
	"github.com/mirza/telesync/internal/gateway"
	"github.com/mirza/telesync/internal/rpc"
)

func channelCopyPath(sourceAccountID string, sourceChannelID int64) string {
	return fmt.Sprintf("/api/v1/telegram/accounts/%s/channels/%d/messages/copy",
		sourceAccountID, sourceChannelID)
}

func TestChannelCopyCollectionIsNotParsedAsMessageID(t *testing.T) {
	worker := &fakeWorker{}
	env := newAccountEnv(t, registry{})
	sourceAccountID := env.sessionAccount(t, env.defaults, "source-server", "official", worker)
	env.ownedChannelRow(t, sourceAccountID, "official", 501)

	resp := env.send(t, env.defaults.token, http.MethodGet, channelCopyPath(sourceAccountID, 501), "")
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("GET collection status = %d, want 405", resp.StatusCode)
	}
	if allow := resp.Header.Get("Allow"); allow != http.MethodPost {
		t.Errorf("Allow = %q, want POST", allow)
	}
	if code := errorCode(t, resp); code != "method_not_allowed" {
		t.Errorf("error code = %q, want method_not_allowed", code)
	}
}

func TestChannelCopyRequiresPublishPermission(t *testing.T) {
	worker := &fakeWorker{}
	env := newAccountEnv(t, registry{})
	viewer := env.account(t, "copy-viewer", channelstore.PermissionChannelsView)
	sourceAccountID := env.sessionAccount(t, viewer, "source-server", "official", worker)
	env.ownedChannelRow(t, sourceAccountID, "official", 501)

	body := `{
		"destination": {"account_id": "other-account", "channel_id": "902"},
		"range": {"kind": "message_ids", "start_id": 10, "end_id": 20}
	}`
	resp := env.send(t, viewer.token, http.MethodPost,
		channelCopyPath(sourceAccountID, 501), body)
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("status = %d, want 403 without content.publish", resp.StatusCode)
	}
	if code := errorCode(t, resp); code != "publish_forbidden" {
		t.Errorf("error code = %q, want publish_forbidden", code)
	}
	worker.mu.Lock()
	calls := worker.calls
	worker.mu.Unlock()
	if calls != 0 {
		t.Fatalf("source worker calls = %d, want 0 before publish permission is granted", calls)
	}
}

func TestChannelCopyRequiresDurableQueueService(t *testing.T) {
	worker := &fakeWorker{}
	env := newAccountEnv(t, registry{})
	sourceAccountID := env.sessionAccount(t, env.defaults, "source-server", "official", worker)
	env.ownedChannelRow(t, sourceAccountID, "official", 501)

	resp := env.send(t, env.defaults.token, http.MethodPost,
		channelCopyPath(sourceAccountID, 501), `{}`)
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("POST without copy service status = %d, want 503", resp.StatusCode)
	}
	if code := errorCode(t, resp); code != "worker_unavailable" {
		t.Errorf("error code = %q, want worker_unavailable", code)
	}
}

type routeCopyPublisher struct{}

func (routeCopyPublisher) PublishTelegram(context.Context, publishing.Actor, string,
	publishing.Request) (publishing.TelegramResult, error) {
	return publishing.TelegramResult{}, errors.New("copy route test publisher should not execute")
}

type routeCopyQueue struct {
	events []string
}

func (q *routeCopyQueue) EnqueueChannelCopy(_ context.Context, operationID string, run int,
	_ int64, _ automation.Owner) error {
	q.events = append(q.events, fmt.Sprintf("%s#run-%d", operationID, run))
	return nil
}

func newChannelCopyEnv(t *testing.T, workers registry) (*accountEnv, *routeCopyQueue) {
	t.Helper()
	queue := &routeCopyQueue{}
	env := newAccountEnv(t, workers, func(cfg *gateway.Config) {
		store, ok := cfg.Channels.(*channelstore.Store)
		if !ok {
			t.Fatalf("gateway channel store has type %T", cfg.Channels)
		}
		cfg.ChannelCopies = channelcopy.New(channelcopy.Config{
			Store: store,
			Workers: channelcopy.WorkerRegistryFunc(func(accountID string) (channelcopy.Worker, bool) {
				w, found := workers[accountID]
				if !found {
					return nil, false
				}
				return w, true
			}),
			Publisher:   routeCopyPublisher{},
			Authorizers: store,
			Enqueuer:    queue,
		})
	})
	return env, queue
}

func TestChannelCopyAcceptsOnlyAfterBothAccountsAndSendCapabilityAreValidated(t *testing.T) {
	sourceWorker := &fakeWorker{
		messages: rpc.MessagePage{Messages: []rpc.Message{{ID: 120}}},
	}
	destinationWorker := &fakeWorker{
		channel: rpc.ChannelResult{Channel: rpc.ChannelInfo{
			ID: "902", Permissions: rpc.Permissions{New: true},
		}},
	}
	workers := registry{}
	env, queue := newChannelCopyEnv(t, workers)
	sourceAccount := env.sessionAccount(t, env.defaults, "copy-source", channelstore.NetworkTelegram, sourceWorker)
	destinationAccount := env.sessionAccount(t, env.defaults, "copy-destination", channelstore.NetworkTelegram, destinationWorker)
	sourceRow := env.ownedChannelRow(t, sourceAccount, "copy-source", 501)
	env.ownedChannelRow(t, destinationAccount, "copy-destination", 902)

	body := `{
		"destination": {"account_id": "` + destinationAccount + `", "channel_id": "902"},
		"range": {"kind": "message_ids", "start_id": 100}
	}`
	resp := env.send(t, env.defaults.token, http.MethodPost,
		channelCopyPath(sourceAccount, sourceRow.ChannelID), body)
	respBody := readAll(t, resp)
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("POST create status = %d, want 202; body: %s", resp.StatusCode, respBody)
	}
	var answer struct {
		Data struct {
			OperationID          string `json:"operation_id"`
			StatusURL            string `json:"status_url"`
			Status               string `json:"status"`
			SnapshotMaxMessageID int    `json:"snapshot_max_message_id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(strings.NewReader(respBody)).Decode(&answer); err != nil {
		t.Fatalf("decode accepted response: %v", err)
	}
	if answer.Data.OperationID == "" || answer.Data.Status != "queued" ||
		answer.Data.SnapshotMaxMessageID != 120 ||
		!strings.HasSuffix(answer.Data.StatusURL, "/messages/copy/"+answer.Data.OperationID) {
		t.Fatalf("accepted response = %#v", answer.Data)
	}
	if len(queue.events) != 1 || !strings.HasSuffix(queue.events[0], "#run-1") {
		t.Fatalf("queued events = %v, want one run", queue.events)
	}
	sourceWorker.mu.Lock()
	sourceChannel, sourceCalls := sourceWorker.lastChan, sourceWorker.calls
	sourceWorker.mu.Unlock()
	destinationWorker.mu.Lock()
	destinationRef, destinationCalls := destinationWorker.lastRef, destinationWorker.calls
	destinationWorker.mu.Unlock()
	if sourceChannel != sourceRow.ChannelID || sourceCalls != 1 {
		t.Errorf("source snapshot used channel %d in %d calls; want %d in one call",
			sourceChannel, sourceCalls, sourceRow.ChannelID)
	}
	if destinationRef.ChannelID != 902 || destinationCalls != 1 {
		t.Errorf("destination capability used channel %d in %d calls; want 902 in one call",
			destinationRef.ChannelID, destinationCalls)
	}
}

func TestChannelCopyControlsAndStatusAreOwnerBound(t *testing.T) {
	sourceWorker := &fakeWorker{messages: rpc.MessagePage{Messages: []rpc.Message{{ID: 120}}}}
	destinationWorker := &fakeWorker{channel: rpc.ChannelResult{Channel: rpc.ChannelInfo{
		ID: "902", Permissions: rpc.Permissions{New: true},
	}}}
	env, _ := newChannelCopyEnv(t, registry{})
	sourceAccount := env.sessionAccount(t, env.defaults, "copy-source", channelstore.NetworkTelegram, sourceWorker)
	destinationAccount := env.sessionAccount(t, env.defaults, "copy-destination", channelstore.NetworkTelegram, destinationWorker)
	sourceRow := env.ownedChannelRow(t, sourceAccount, "copy-source", 501)
	env.ownedChannelRow(t, destinationAccount, "copy-destination", 902)
	other := env.account(t, "copy-outsider", channelstore.PermissionChannelsView, channelstore.PermissionContentPublish)

	body := `{"destination":{"account_id":"` + destinationAccount + `","channel_id":"902"},"range":{"kind":"message_ids","start_id":100}}`
	created := env.send(t, env.defaults.token, http.MethodPost,
		channelCopyPath(sourceAccount, sourceRow.ChannelID), body)
	createdBody := readAll(t, created)
	if created.StatusCode != http.StatusAccepted {
		t.Fatalf("create status = %d; body: %s", created.StatusCode, createdBody)
	}
	var accepted struct {
		Data struct {
			OperationID string `json:"operation_id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(strings.NewReader(createdBody)).Decode(&accepted); err != nil {
		t.Fatal(err)
	}
	statusURL := channelCopyPath(sourceAccount, sourceRow.ChannelID) + "/" + accepted.Data.OperationID
	queueList := env.send(t, env.defaults.token, http.MethodGet, "/api/v1/copy-jobs?page=1&per_page=10", "")
	queueListBody := readAll(t, queueList)
	if queueList.StatusCode != http.StatusOK || !strings.Contains(queueListBody, accepted.Data.OperationID) {
		t.Fatalf("copy queue list = %d; body: %s", queueList.StatusCode, queueListBody)
	}
	queueSummary := env.send(t, env.defaults.token, http.MethodGet, "/api/v1/copy-jobs/summary", "")
	queueSummaryBody := readAll(t, queueSummary)
	if queueSummary.StatusCode != http.StatusOK || !strings.Contains(queueSummaryBody, `"total":1`) {
		t.Fatalf("copy queue summary = %d; body: %s", queueSummary.StatusCode, queueSummaryBody)
	}
	queueDetail := env.send(t, env.defaults.token, http.MethodGet, "/api/v1/copy-jobs/"+accepted.Data.OperationID, "")
	queueDetailBody := readAll(t, queueDetail)
	if queueDetail.StatusCode != http.StatusOK || !strings.Contains(queueDetailBody, `"operation_id":"`+accepted.Data.OperationID+`"`) {
		t.Fatalf("copy queue detail = %d; body: %s", queueDetail.StatusCode, queueDetailBody)
	}
	invalidRetry := env.send(t, env.defaults.token, http.MethodPost, "/api/v1/copy-jobs/"+accepted.Data.OperationID+"/retry", "")
	if invalidRetry.StatusCode != http.StatusConflict {
		t.Errorf("retrying a queued copy status = %d, want 409", invalidRetry.StatusCode)
	}
	foreignList := env.send(t, other.token, http.MethodGet, "/api/v1/copy-jobs", "")
	foreignListBody := readAll(t, foreignList)
	if foreignList.StatusCode != http.StatusOK || strings.Contains(foreignListBody, accepted.Data.OperationID) {
		t.Fatalf("other owner's copy queue = %d; body: %s", foreignList.StatusCode, foreignListBody)
	}
	status := env.send(t, env.defaults.token, http.MethodGet, statusURL, "")
	statusBody := readAll(t, status)
	if status.StatusCode != http.StatusOK {
		t.Fatalf("status GET = %d; body: %s", status.StatusCode, statusBody)
	}
	outside := env.send(t, other.token, http.MethodGet, statusURL, "")
	if outside.StatusCode != http.StatusNotFound {
		t.Errorf("other owner's status = %d, want 404", outside.StatusCode)
	}
	pause := env.send(t, env.defaults.token, http.MethodPost, statusURL+"/pause", "")
	pauseBody := readAll(t, pause)
	if pause.StatusCode != http.StatusOK || !strings.Contains(pauseBody, `"status":"paused"`) {
		t.Fatalf("pause = %d; body: %s", pause.StatusCode, pauseBody)
	}
	resume := env.send(t, env.defaults.token, http.MethodPost, statusURL+"/resume", "")
	resumeBody := readAll(t, resume)
	if resume.StatusCode != http.StatusOK || !strings.Contains(resumeBody, `"status":"queued"`) {
		t.Fatalf("resume = %d; body: %s", resume.StatusCode, resumeBody)
	}
	cancel := env.send(t, env.defaults.token, http.MethodPost, statusURL+"/cancel", "")
	cancelBody := readAll(t, cancel)
	if cancel.StatusCode != http.StatusOK || !strings.Contains(cancelBody, `"status":"canceled"`) {
		t.Fatalf("cancel = %d; body: %s", cancel.StatusCode, cancelBody)
	}
	archive := env.send(t, env.defaults.token, http.MethodPost, "/api/v1/copy-jobs/"+accepted.Data.OperationID+"/archive", "")
	archiveBody := readAll(t, archive)
	if archive.StatusCode != http.StatusOK || !strings.Contains(archiveBody, `"archived_at"`) {
		t.Fatalf("archive = %d; body: %s", archive.StatusCode, archiveBody)
	}
	archivedList := env.send(t, env.defaults.token, http.MethodGet, "/api/v1/copy-jobs", "")
	if archivedList.StatusCode != http.StatusOK || strings.Contains(readAll(t, archivedList), accepted.Data.OperationID) {
		t.Fatalf("archived copy remains in list: %d", archivedList.StatusCode)
	}
}
