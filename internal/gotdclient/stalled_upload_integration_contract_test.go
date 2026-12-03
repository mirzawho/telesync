package gotdclient_test

import (
	"context"
	"errors"
	"net"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgtest"
	"github.com/mirza/telesync/internal/appconfig"
	"github.com/mirza/telesync/internal/gotdclient"
	"github.com/mirza/telesync/internal/rpc"
	"github.com/mirza/telesync/internal/tgapi"
	"github.com/mirza/telesync/internal/worker"
)

func TestWorkerGotdStalledUploadReturnsPrePublicationCause(t *testing.T) {
	var parts, publish atomic.Int64
	extra := func(d *tgtest.Dispatcher) {
		d.HandleFunc(tg.UploadSaveFilePartRequestTypeID, func(server *tgtest.Server, req *tgtest.Request) error {
			if parts.Add(1) > 2 {
				// Withhold the result but keep reading the connection: gotd
				// sends dropRPC on cancellation over this same net.Pipe.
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
	rec := &recordedDial{l: listener}
	spec := specForCustom(t, listener, rec, key)
	manager := gotdclient.NewManager(spec, gotdclient.ManagerOptions{
		Log: os.Stderr, UploadInactivityTimeout: 80 * time.Millisecond,
	})
	managerCtx, cancelManager := context.WithCancel(context.Background())
	manager.Start(managerCtx)
	t.Cleanup(func() {
		cancelManager()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = manager.Wait(ctx)
	})
	waitForState(t, manager, tgapi.StateReady)
	svc := worker.NewService(appconfig.Client{Key: "test", Type: appconfig.Custom}, manager, worker.Options{})
	server := httptest.NewServer(rpc.NewHandler(svc))
	t.Cleanup(server.Close)
	client := rpc.NewClientWithDialer(func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "tcp", server.Listener.Addr().String())
	}, 2*time.Second)
	t.Cleanup(client.Close)
	_, err := client.SendMessage(context.Background(), rpc.SendRequest{ChannelID: 500,
		Media: &rpc.SendMedia{Kind: "document", Name: "fixture", Data: make([]byte, 4*128*1024)},
	})
	if !errors.Is(err, rpc.ErrUploadInactivity) || parts.Load() < 3 || publish.Load() != 0 {
		t.Fatalf("error=%v parts=%d publish=%d; want positively identified pre-publication inactivity", err, parts.Load(), publish.Load())
	}
}
