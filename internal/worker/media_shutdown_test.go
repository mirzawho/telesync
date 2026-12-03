package worker_test

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/mirza/telesync/internal/appconfig"
	"github.com/mirza/telesync/internal/rpc"
	"github.com/mirza/telesync/internal/tgapi"
	"github.com/mirza/telesync/internal/worker"
)

type shutdownUploadTelegram struct {
	*fakeTelegram
	started  chan struct{}
	canceled chan struct{}
}

func (s *shutdownUploadTelegram) SendMessage(ctx context.Context, _ tgapi.ChannelRef, _ tgapi.SendRequest) (tgapi.SendResult, error) {
	close(s.started)
	<-ctx.Done()
	close(s.canceled)
	return tgapi.SendResult{}, ctx.Err()
}

func TestWorkerShutdownCancelsInFlightMedia(t *testing.T) {
	tg := &shutdownUploadTelegram{fakeTelegram: &fakeTelegram{status: readyStatus()},
		started: make(chan struct{}), canceled: make(chan struct{})}
	svc := worker.NewService(appconfig.Client{Key: "test", Type: appconfig.Official}, tg, worker.Options{})
	clientConn, serverConn := net.Pipe()
	ctx, stop := context.WithCancel(context.Background())
	serverDone := make(chan error, 1)
	go func() { serverDone <- worker.Serve(ctx, newOneShot(serverConn), rpc.NewHandler(svc)) }()
	client := rpc.NewClientWithDialer(func(context.Context, string, string) (net.Conn, error) { return clientConn, nil }, 3*time.Second)
	requestDone := make(chan error, 1)
	go func() {
		_, err := client.SendMessage(context.Background(), rpc.SendRequest{ChannelID: 1,
			Media: &rpc.SendMedia{Kind: "document", Name: "fixture", Data: []byte("fixture")},
		})
		requestDone <- err
	}()
	defer func() {
		stop()
		_ = clientConn.Close()
		client.Close()
		<-requestDone
		<-serverDone
	}()
	select {
	case <-tg.started:
	case <-time.After(time.Second):
		t.Fatal("media request did not start")
	}
	stop()
	select {
	case <-tg.canceled:
	case <-time.After(300 * time.Millisecond):
		t.Fatal("worker shutdown did not cancel the in-flight media request")
	}
}
