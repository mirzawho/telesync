package gotdclient_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgtest"
	"github.com/mirza/telesync/internal/appconfig"
	"github.com/mirza/telesync/internal/automation"
	"github.com/mirza/telesync/internal/automation/queue"
	"github.com/mirza/telesync/internal/channelstore"
	"github.com/mirza/telesync/internal/rpc"
	"github.com/mirza/telesync/internal/tgapi"
	"github.com/mirza/telesync/internal/worker"
)

type failingRenewStore struct {
	queue.Store
	fail atomic.Bool
}

type observedShutdownBackend struct {
	rpc.Backend
	finished chan struct{}
}

func (b *observedShutdownBackend) SendMessage(ctx context.Context, req rpc.SendRequest) (rpc.SendResult, error) {
	defer close(b.finished)
	return b.Backend.SendMessage(ctx, req)
}

func (s *failingRenewStore) RenewAutomationJob(context.Context, automation.ClaimIdentity, time.Duration) error {
	if s.fail.Load() {
		return channelstore.ErrAutomationJobNotClaimed
	}
	return nil
}

func TestQueueOwnershipLossCancelsConnectedWorkerUpload(t *testing.T) {
	var parts, publish atomic.Int64
	store := &failingRenewStore{}
	extra := func(d *tgtest.Dispatcher) {
		d.HandleFunc(tg.UploadSaveFilePartRequestTypeID, func(server *tgtest.Server, req *tgtest.Request) error {
			if parts.Add(1) == 3 {
				store.fail.Store(true)
				return nil
			}
			return server.SendResult(req, &tg.BoolTrue{})
		})
		d.HandleFunc(tg.MessagesSendMediaRequestTypeID, func(server *tgtest.Server, req *tgtest.Request) error {
			publish.Add(1)
			return server.SendResult(req, &tg.UpdateShortSentMessage{ID: 42})
		})
	}
	listener, key := startPanelServer(t, &tg.User{ID: 1}, &panelServer{}, extra)
	manager := managerFor(t, listener, key)
	waitForState(t, manager, tgapi.StateReady)
	svc := worker.NewService(appconfig.Client{Key: "test", Type: appconfig.Custom}, manager, worker.Options{})
	observed := &observedShutdownBackend{Backend: svc, finished: make(chan struct{})}
	server := httptest.NewServer(rpc.NewHandler(observed))
	t.Cleanup(server.Close)
	client := rpc.NewClientWithDialer(func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "tcp", server.Listener.Addr().String())
	}, 5*time.Second)
	t.Cleanup(client.Close)
	handlerDone := make(chan error, 1)
	runner := queue.New(store, automation.JobHandlers{
		automation.JobTelegramChannelCopy: func(ctx context.Context, _ automation.Job) error {
			_, err := client.SendMessage(ctx, rpc.SendRequest{ChannelID: 500,
				Media: &rpc.SendMedia{Kind: "document", Name: "fixture", Data: make([]byte, 4*128*1024)},
			})
			handlerDone <- err
			return err
		},
	}, queue.Config{Lease: 90 * time.Millisecond})
	result := make(chan error, 1)
	go func() {
		result <- runner.Execute(context.Background(), "test", channelstore.AutomationJob{
			Kind: automation.JobTelegramChannelCopy,
		})
	}()
	select {
	case err := <-result:
		if !errors.Is(err, channelstore.ErrAutomationJobNotClaimed) {
			t.Fatalf("runner error=%v, want lost ownership", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("runner did not cancel after failed renewal")
	}
	if err := <-handlerDone; err == nil || parts.Load() < 3 || publish.Load() != 0 {
		t.Fatalf("handler error=%v parts=%d publish=%d", err, parts.Load(), publish.Load())
	}
	select {
	case <-observed.finished:
	case <-time.After(time.Second):
		t.Fatal("worker backend did not stop after ownership loss")
	}
}

func TestWorkerShutdownCancelsConnectedGotdUpload(t *testing.T) {
	var parts, publish atomic.Int64
	stalled := make(chan struct{})
	extra := func(d *tgtest.Dispatcher) {
		d.HandleFunc(tg.UploadSaveFilePartRequestTypeID, func(server *tgtest.Server, req *tgtest.Request) error {
			if parts.Add(1) == 3 {
				close(stalled)
				// Keep the test server reading so gotd can send dropRPC.
				return nil
			}
			return server.SendResult(req, &tg.BoolTrue{})
		})
		d.HandleFunc(tg.MessagesSendMediaRequestTypeID, func(server *tgtest.Server, req *tgtest.Request) error {
			publish.Add(1)
			return server.SendResult(req, &tg.UpdateShortSentMessage{ID: 42})
		})
	}
	listener, key := startPanelServer(t, &tg.User{ID: 1}, &panelServer{}, extra)
	manager := managerFor(t, listener, key)
	waitForState(t, manager, tgapi.StateReady)
	svc := worker.NewService(appconfig.Client{Key: "test", Type: appconfig.Custom}, manager, worker.Options{})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	serverCtx, stop := context.WithCancel(context.Background())
	serverDone := make(chan error, 1)
	requestCanceled := make(chan struct{})
	observed := &observedShutdownBackend{Backend: svc, finished: make(chan struct{})}
	handler := rpc.NewHandler(observed)
	go func() {
		serverDone <- worker.Serve(serverCtx, ln, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			stopObserve := context.AfterFunc(r.Context(), func() { close(requestCanceled) })
			defer stopObserve()
			handler.ServeHTTP(w, r)
		}))
	}()
	client := rpc.NewClientWithDialer(func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "tcp", ln.Addr().String())
	}, 5*time.Second)
	requestCtx, cancelRequest := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := client.SendMessage(requestCtx, rpc.SendRequest{ChannelID: 500,
			Media: &rpc.SendMedia{Kind: "document", Name: "fixture", Data: make([]byte, 4*128*1024)},
		})
		done <- err
	}()
	defer func() {
		cancelRequest()
		stop()
		<-done
		<-serverDone
		client.Close()
	}()
	select {
	case <-stalled:
	case <-time.After(5 * time.Second):
		t.Fatal("upload did not reach controlled stalled part")
	}
	stop()
	select {
	case <-requestCanceled:
	case <-time.After(400 * time.Millisecond):
		t.Fatal("worker shutdown did not cancel the HTTP request context")
	}
	select {
	case err := <-done:
		done <- err
		if err == nil || publish.Load() != 0 {
			t.Fatalf("error=%v publish=%d", err, publish.Load())
		}
	case <-time.After(400 * time.Millisecond):
		select {
		case <-observed.finished:
			t.Fatal("worker backend returned but HTTP client did not receive its response")
		default:
			t.Fatal("HTTP request context canceled, but the connected worker backend did not return")
		}
	}
	select {
	case <-observed.finished:
	case <-time.After(400 * time.Millisecond):
		t.Fatal("worker backend did not stop after shutdown")
	}
}

func TestQueueShutdownCancelsConnectedWorkerUpload(t *testing.T) {
	var parts, publish atomic.Int64
	stalled := make(chan struct{})
	extra := func(d *tgtest.Dispatcher) {
		d.HandleFunc(tg.UploadSaveFilePartRequestTypeID, func(server *tgtest.Server, req *tgtest.Request) error {
			if parts.Add(1) == 3 {
				close(stalled)
				return nil
			}
			return server.SendResult(req, &tg.BoolTrue{})
		})
		d.HandleFunc(tg.MessagesSendMediaRequestTypeID, func(server *tgtest.Server, req *tgtest.Request) error {
			publish.Add(1)
			return server.SendResult(req, &tg.UpdateShortSentMessage{ID: 42})
		})
	}
	listener, key := startPanelServer(t, &tg.User{ID: 1}, &panelServer{}, extra)
	manager := managerFor(t, listener, key)
	waitForState(t, manager, tgapi.StateReady)
	svc := worker.NewService(appconfig.Client{Key: "test", Type: appconfig.Custom}, manager, worker.Options{})
	observed := &observedShutdownBackend{Backend: svc, finished: make(chan struct{})}
	server := httptest.NewServer(rpc.NewHandler(observed))
	t.Cleanup(server.Close)
	client := rpc.NewClientWithDialer(func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "tcp", server.Listener.Addr().String())
	}, 5*time.Second)
	t.Cleanup(client.Close)
	store := &failingRenewStore{}
	runner := queue.New(store, automation.JobHandlers{
		automation.JobTelegramChannelCopy: func(ctx context.Context, _ automation.Job) error {
			_, err := client.SendMessage(ctx, rpc.SendRequest{ChannelID: 500,
				Media: &rpc.SendMedia{Kind: "document", Name: "fixture", Data: make([]byte, 4*128*1024)},
			})
			return err
		},
	}, queue.Config{Lease: 90 * time.Millisecond})
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	done := make(chan error, 1)
	go func() {
		done <- runner.Execute(ctx, "test", channelstore.AutomationJob{Kind: automation.JobTelegramChannelCopy})
	}()
	select {
	case <-stalled:
	case <-time.After(5 * time.Second):
		t.Fatal("upload did not reach controlled stalled part")
	}
	stop()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) || publish.Load() != 0 {
			t.Fatalf("error=%v publish=%d; want canceled with no send", err, publish.Load())
		}
	case <-time.After(2 * time.Second):
		t.Fatal("queue shutdown did not cancel connected upload")
	}
	select {
	case <-observed.finished:
	case <-time.After(time.Second):
		t.Fatal("worker backend did not stop after queue shutdown")
	}
}
