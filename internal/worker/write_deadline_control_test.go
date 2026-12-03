package worker_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"testing"
	"time"
)

// Serve hard-codes its deadlines; this independently demonstrates net/http
// write-deadline semantics using a short-lived real server, not worker.Serve.
func TestSocketWriteDeadlineDoesNotItselfCancelHandlerContext(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	entered := make(chan struct{})
	inspect := make(chan struct{})
	observed := make(chan error, 1)
	server := &http.Server{
		WriteTimeout: 40 * time.Millisecond,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			close(entered)
			<-inspect
			observed <- r.Context().Err()
			_, _ = w.Write([]byte("result"))
		}),
	}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	defer func() {
		_ = server.Close()
		if err := <-done; err != nil && !errors.Is(err, http.ErrServerClosed) {
			t.Errorf("Serve: %v", err)
		}
	}()
	result := make(chan error, 1)
	go func() {
		resp, err := http.Get("http://" + listener.Addr().String())
		if resp != nil {
			_ = resp.Body.Close()
		}
		result <- err
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("handler did not start")
	}
	timer := time.NewTimer(80 * time.Millisecond)
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-time.After(time.Second):
		t.Fatal("write timeout test did not advance")
	}
	close(inspect)
	select {
	case err := <-observed:
		if err != nil {
			t.Fatalf("handler context was canceled before response write: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("handler did not report context state")
	}
	select {
	case err := <-result:
		if err == nil || errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("client error=%v, want failed response after socket deadline", err)
		}
	case <-time.After(time.Second):
		t.Fatal("client did not finish")
	}
}
