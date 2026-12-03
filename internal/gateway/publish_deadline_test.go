package gateway_test

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mirza/telesync/internal/gateway"
	"github.com/mirza/telesync/internal/rpc"
)

type deadlineTestRecorder struct{ *httptest.ResponseRecorder }

func (*deadlineTestRecorder) SetWriteDeadline(time.Time) error { return nil }

// Isolates the account route's parent deadline. Its test worker simulates a
// progressing upload; the connected gotd test covers actual acknowledgements.
func TestAccountManualCopyProgressOutlivesOrdinaryRequestBudget(t *testing.T) {
	env := newAccountsEnv(t, func(cfg *gateway.Config) { cfg.RequestTimeout = 60 * time.Millisecond })
	w := env.b.worker
	w.message = rpc.MessagePage{Messages: []rpc.Message{{ID: 9, Media: &rpc.Media{
		Type: "document", Filename: "fixture.apk", MimeType: "application/octet-stream", Size: 7,
	}}}}
	w.mediaBytes = []byte("fixture")
	w.mediaType = "application/octet-stream"
	w.channel = rpc.ChannelResult{Channel: rpc.ChannelInfo{ID: "7001", Permissions: rpc.Permissions{New: true}}}
	var progress atomic.Int64
	w.sendHook = func(ctx context.Context, req rpc.SendRequest) (rpc.SendResult, error) {
		if req.Media == nil || string(req.Media.Data) != "fixture" {
			return rpc.SendResult{}, errors.New("media missing")
		}
		ticker := time.NewTicker(25 * time.Millisecond)
		defer ticker.Stop()
		for progress.Load() < 5 {
			select {
			case <-ctx.Done():
				return rpc.SendResult{}, ctx.Err()
			case <-ticker.C:
				progress.Add(1)
			}
		}
		return rpc.SendResult{Message: &rpc.Message{ID: 4321}, ChannelID: "7001"}, nil
	}
	payload := `{"source":{"local_channel_id":` + strconv.FormatInt(env.channel.ID, 10) +
		`,"message_id":9},"destination":{"channel_id":"7001"},"content":{"text":""},"media":{"mode":"preserve_source"}}`
	resp := env.send(t, env.b.token, http.MethodPost, "/api/v1/telegram/accounts/"+env.b.account.ID+"/messages/copy", payload)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d progress=%d body=%s", resp.StatusCode, progress.Load(), readAll(t, resp))
	}
	if progress.Load() != 5 || !strings.Contains(readAll(t, resp), `"id":4321`) {
		t.Fatalf("progress=%d, want completed publication", progress.Load())
	}
}

func TestAccountManualCopyOutlivesGatewayWriteDeadline(t *testing.T) {
	env := newAccountsEnv(t)
	w := env.b.worker
	w.message = rpc.MessagePage{Messages: []rpc.Message{{ID: 9, Media: &rpc.Media{
		Type: "document", Filename: "fixture.apk", MimeType: "application/octet-stream", Size: 7,
	}}}}
	w.mediaBytes = []byte("fixture")
	w.channel = rpc.ChannelResult{Channel: rpc.ChannelInfo{ID: "7001", Permissions: rpc.Permissions{New: true}}}
	w.sendHook = func(ctx context.Context, _ rpc.SendRequest) (rpc.SendResult, error) {
		select {
		case <-ctx.Done():
			return rpc.SendResult{}, ctx.Err()
		case <-time.After(120 * time.Millisecond):
			return rpc.SendResult{Message: &rpc.Message{ID: 4321}, ChannelID: "7001"}, nil
		}
	}
	server := httptest.NewUnstartedServer(env.handler)
	server.Config.WriteTimeout = 40 * time.Millisecond
	server.Start()
	defer server.Close()
	payload := `{"source":{"local_channel_id":` + strconv.FormatInt(env.channel.ID, 10) +
		`,"message_id":9},"destination":{"channel_id":"7001"},"content":{"text":""},"media":{"mode":"preserve_source"}}`
	req, err := http.NewRequest(http.MethodPost, server.URL+"/api/v1/telegram/accounts/"+env.b.account.ID+"/messages/copy", strings.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+env.b.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d body=%s", resp.StatusCode, readAll(t, resp))
	}
}

func TestAccountManualCopyRejectsUnsupportedDeadlineBeforeSend(t *testing.T) {
	env := newAccountsEnv(t)
	var calls atomic.Int64
	env.b.worker.sendHook = func(context.Context, rpc.SendRequest) (rpc.SendResult, error) {
		calls.Add(1)
		return rpc.SendResult{}, nil
	}
	payload := `{"source":{"local_channel_id":` + strconv.FormatInt(env.channel.ID, 10) +
		`,"message_id":9},"destination":{"channel_id":"7001"},"content":{"text":""},"media":{"mode":"preserve_source"}}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/telegram/accounts/"+env.b.account.ID+"/messages/copy", strings.NewReader(payload))
	req.Header.Set("Authorization", "Bearer "+env.b.token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	env.handler.ServeHTTP(rec, req)
	if rec.Code < 400 || calls.Load() != 0 {
		t.Fatalf("status=%d send calls=%d; deadline failure must precede publication", rec.Code, calls.Load())
	}
}

func TestAccountManualCopyDisconnectCancelsWorker(t *testing.T) {
	env := newAccountsEnv(t)
	w := env.b.worker
	w.message = rpc.MessagePage{Messages: []rpc.Message{{ID: 9, Media: &rpc.Media{
		Type: "document", Filename: "fixture.apk", MimeType: "application/octet-stream", Size: 7,
	}}}}
	w.mediaBytes = []byte("fixture")
	w.channel = rpc.ChannelResult{Channel: rpc.ChannelInfo{ID: "7001", Permissions: rpc.Permissions{New: true}}}
	started, canceled := make(chan struct{}), make(chan struct{})
	w.sendHook = func(ctx context.Context, _ rpc.SendRequest) (rpc.SendResult, error) {
		close(started)
		<-ctx.Done()
		close(canceled)
		return rpc.SendResult{}, ctx.Err()
	}
	payload := `{"source":{"local_channel_id":` + strconv.FormatInt(env.channel.ID, 10) +
		`,"message_id":9},"destination":{"channel_id":"7001"},"content":{"text":""},"media":{"mode":"preserve_source"}}`
	ctx, cancel := context.WithCancel(context.Background())
	req := httptest.NewRequest(http.MethodPost, "/api/v1/telegram/accounts/"+env.b.account.ID+"/messages/copy", strings.NewReader(payload)).WithContext(ctx)
	req.Header.Set("Authorization", "Bearer "+env.b.token)
	req.Header.Set("Content-Type", "application/json")
	done := make(chan struct{})
	go func() { env.handler.ServeHTTP(&deadlineTestRecorder{httptest.NewRecorder()}, req); close(done) }()
	defer cancel()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("send did not start")
	}
	cancel()
	select {
	case <-canceled:
	case <-time.After(time.Second):
		t.Fatal("disconnect did not cancel worker")
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("route did not stop after disconnect")
	}
}

// Documents current synchronous behavior before any durable acceptance exists;
// it is not an acceptance test for request-independent background execution.
func TestCurrentManualCopySocketDisconnectBeforeDurableAcceptanceCancelsWorker(t *testing.T) {
	env := newAccountsEnv(t)
	w := env.b.worker
	w.message = rpc.MessagePage{Messages: []rpc.Message{{ID: 9, Media: &rpc.Media{
		Type: "document", Filename: "fixture.apk", MimeType: "application/octet-stream", Size: 7,
	}}}}
	w.mediaBytes = []byte("fixture")
	w.channel = rpc.ChannelResult{Channel: rpc.ChannelInfo{ID: "7001", Permissions: rpc.Permissions{New: true}}}
	started, canceled := make(chan struct{}), make(chan struct{})
	w.sendHook = func(ctx context.Context, _ rpc.SendRequest) (rpc.SendResult, error) {
		close(started)
		<-ctx.Done()
		close(canceled)
		return rpc.SendResult{}, ctx.Err()
	}
	server := httptest.NewServer(env.handler)
	defer server.Close()
	conn, err := net.Dial("tcp", server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	payload := `{"source":{"local_channel_id":` + strconv.FormatInt(env.channel.ID, 10) +
		`,"message_id":9},"destination":{"channel_id":"7001"},"content":{"text":""},"media":{"mode":"preserve_source"}}`
	_, err = fmt.Fprintf(conn, "POST /api/v1/telegram/accounts/%s/messages/copy HTTP/1.1\r\nHost: test\r\nAuthorization: Bearer %s\r\nContent-Type: application/json\r\nContent-Length: %d\r\n\r\n%s",
		env.b.account.ID, env.b.token, len(payload), payload)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("send did not start")
	}
	_ = conn.Close()
	select {
	case <-canceled:
	case <-time.After(2 * time.Second):
		t.Fatal("current pre-acceptance operation did not observe disconnect")
	}
}
