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

type slowMediaTelegram struct{ *fakeTelegram }

type slowControlTelegram struct{ *fakeTelegram }

func (s *slowControlTelegram) Status(ctx context.Context) tgapi.Status {
	timer := time.NewTimer(120 * time.Millisecond)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return tgapi.Status{}
	case <-timer.C:
		return readyStatus()
	}
}

func (s *slowMediaTelegram) SendMessage(ctx context.Context, _ tgapi.ChannelRef, _ tgapi.SendRequest) (tgapi.SendResult, error) {
	timer := time.NewTimer(120 * time.Millisecond)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return tgapi.SendResult{}, ctx.Err()
	case <-timer.C:
		return tgapi.SendResult{ChannelID: 1, Message: &tgapi.Message{ID: 42}}, nil
	}
}

func TestWorkerServeOrdinaryControlRetainsWriteDeadline(t *testing.T) {
	tg := &slowControlTelegram{fakeTelegram: &fakeTelegram{status: readyStatus()}}
	svc := worker.NewService(appconfig.Client{Key: "test", Type: appconfig.Official}, tg, worker.Options{})
	clientConn, serverConn := net.Pipe()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- worker.ServeWithOptions(ctx, newOneShot(serverConn), rpc.NewHandler(svc), worker.ServerTimeouts{
			ReadHeader: time.Second, Read: time.Second, Write: 40 * time.Millisecond, Idle: time.Second,
		})
	}()
	client := rpc.NewClientWithDialer(func(context.Context, string, string) (net.Conn, error) { return clientConn, nil }, time.Second)
	defer client.Close()
	defer func() { cancel(); <-done }()
	start := time.Now()
	_, err := client.Health(context.Background())
	if err == nil || time.Since(start) > 500*time.Millisecond {
		t.Fatalf("health error=%v elapsed=%v; control response must remain bounded", err, time.Since(start))
	}
}

func TestWorkerServeMediaOutlivesSocketWriteDeadline(t *testing.T) {
	tg := &slowMediaTelegram{fakeTelegram: &fakeTelegram{status: readyStatus()}}
	svc := worker.NewService(appconfig.Client{Key: "test", Type: appconfig.Official}, tg, worker.Options{})
	clientConn, serverConn := net.Pipe()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- worker.ServeWithOptions(ctx, newOneShot(serverConn), rpc.NewHandler(svc), worker.ServerTimeouts{
			ReadHeader: time.Second, Read: time.Second, Write: 40 * time.Millisecond, Idle: time.Second,
		})
	}()
	client := rpc.NewClientWithDialer(func(context.Context, string, string) (net.Conn, error) { return clientConn, nil }, time.Second)
	defer client.Close()
	defer func() { cancel(); <-done }()
	result, err := client.SendMessage(context.Background(), rpc.SendRequest{ChannelID: 1,
		Media: &rpc.SendMedia{Kind: "document", Name: "fixture", Data: []byte("fixture")},
	})
	if err != nil || result.Message == nil || result.Message.ID != 42 {
		t.Fatalf("result=%+v err=%v; media must outlive the socket write budget", result, err)
	}
}
