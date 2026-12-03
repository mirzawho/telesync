package rpc_test

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gotd/td/telegram/uploader"
	"github.com/gotd/td/tg"
	"github.com/mirza/telesync/internal/rpc"
)

// This exercises the production multipart client and handler and the pinned
// uploader, but not the publishing service, worker adapter, or MTProto transport.
type progressingUploadBackend struct {
	*fakeBackend
	parts      atomic.Int64
	bigParts   atomic.Int64
	totalBytes atomic.Int64
	delay      time.Duration
	started    chan struct{}
	canceled   chan struct{}
	publish    atomic.Int64
}

type slowControlBackend struct{ *fakeBackend }

func (s *slowControlBackend) Health(ctx context.Context) rpc.Health {
	<-ctx.Done()
	return rpc.Health{}
}

func TestOrdinaryHealthRPCRetainsShortTimeout(t *testing.T) {
	client := rpcClient(t, &slowControlBackend{fakeBackend: &fakeBackend{}}, 50*time.Millisecond)
	started := time.Now()
	_, err := client.Health(context.Background())
	if !errors.Is(err, rpc.ErrTimeout) || time.Since(started) > time.Second {
		t.Fatalf("health error=%v elapsed=%v; want bounded RPC timeout", err, time.Since(started))
	}
}

type deadlinePolicyBackend struct {
	*fakeBackend
	calls atomic.Int64
}

type unresponsiveMediaBackend struct {
	*fakeBackend
	started chan struct{}
}

type stoppedUploadBackend struct {
	*fakeBackend
	finished chan struct{}
}

func (b *stoppedUploadBackend) SendMessage(ctx context.Context, _ rpc.SendRequest) (rpc.SendResult, error) {
	defer close(b.finished)
	uploadCtx, stop := context.WithCancel(ctx)
	if err := rpc.MediaUploadStarted(uploadCtx); err != nil {
		stop()
		return rpc.SendResult{}, err
	}
	stop() // Simulates the independently expired upload watchdog.
	<-ctx.Done()
	return rpc.SendResult{}, ctx.Err()
}

func TestUploadCancellationStopsWorkerHeartbeats(t *testing.T) {
	backend := &stoppedUploadBackend{fakeBackend: &fakeBackend{}, finished: make(chan struct{})}
	client := rpcClient(t, backend, 60*time.Millisecond)
	_, err := client.SendMessage(context.Background(), rpc.SendRequest{ChannelID: 7,
		Media: &rpc.SendMedia{Kind: "document", Name: "fixture", Data: []byte("fixture")},
	})
	if !errors.Is(err, rpc.ErrTimeout) {
		t.Fatalf("error=%v; want bounded liveness failure after upload cancellation", err)
	}
	select {
	case <-backend.finished:
	case <-time.After(time.Second):
		t.Fatal("canceled worker backend did not stop")
	}
}

type uncertainMediaBackend struct{ *fakeBackend }

func (b *uncertainMediaBackend) SendMessage(ctx context.Context, _ rpc.SendRequest) (rpc.SendResult, error) {
	if err := rpc.MediaUploadStarted(ctx); err != nil {
		return rpc.SendResult{}, err
	}
	if err := rpc.MediaPublicationStarted(ctx); err != nil {
		return rpc.SendResult{}, err
	}
	return rpc.SendResult{}, context.Canceled
}

func TestMediaErrorAfterPublicationStartIsUnknown(t *testing.T) {
	client := rpcClient(t, &uncertainMediaBackend{fakeBackend: &fakeBackend{}}, time.Second)
	_, err := client.SendMessage(context.Background(), rpc.SendRequest{ChannelID: 7,
		Media: &rpc.SendMedia{Kind: "document", Name: "fixture", Data: []byte("fixture")},
	})
	if !errors.Is(err, rpc.ErrSendOutcomeUnknown) {
		t.Fatalf("error=%v; want uncertain publication", err)
	}
}

func TestMediaMalformedFinalResultIsNotSuccess(t *testing.T) {
	for _, result := range []string{"null", "{}", `{"message":null}`, `{"message":{"id":0}}`} {
		t.Run(result, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.Copy(io.Discard, r.Body)
				w.Header().Set("Content-Type", "application/x-telesync-media-events")
				_, _ = fmt.Fprintf(w, "{\"type\":\"publication\"}\n{\"type\":\"result\",\"result\":%s}\n", result)
			}))
			defer server.Close()
			client := rpc.NewClientWithDialer(func(ctx context.Context, _, _ string) (net.Conn, error) {
				return (&net.Dialer{}).DialContext(ctx, "tcp", server.Listener.Addr().String())
			}, time.Second)
			defer client.Close()
			_, err := client.SendMessage(context.Background(), rpc.SendRequest{ChannelID: 7,
				Media: &rpc.SendMedia{Kind: "document", Name: "fixture", Data: []byte("fixture")},
			})
			if !errors.Is(err, rpc.ErrUnavailable) {
				t.Fatalf("result %s: error=%v; want uncertain outcome", result, err)
			}
		})
	}
}

func TestMediaMalformedFinalErrorIsUnknown(t *testing.T) {
	for _, frame := range []string{
		`{"type":"result","error":{}}`,
		`{"type":"result","error":{"code":"send_unsupported"},"result":{"message":{"id":42}}}`,
	} {
		t.Run(frame, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.Copy(io.Discard, r.Body)
				w.Header().Set("Content-Type", "application/x-telesync-media-events")
				_, _ = fmt.Fprintln(w, frame)
			}))
			defer server.Close()
			client := rpc.NewClientWithDialer(func(ctx context.Context, _, _ string) (net.Conn, error) {
				return (&net.Dialer{}).DialContext(ctx, "tcp", server.Listener.Addr().String())
			}, time.Second)
			defer client.Close()
			_, err := client.SendMessage(context.Background(), rpc.SendRequest{ChannelID: 7,
				Media: &rpc.SendMedia{Kind: "document", Name: "fixture", Data: []byte("fixture")},
			})
			if !errors.Is(err, rpc.ErrUnavailable) {
				t.Fatalf("frame %s: error=%v; want uncertain outcome", frame, err)
			}
		})
	}
}

func (b *unresponsiveMediaBackend) SendMessage(ctx context.Context, _ rpc.SendRequest) (rpc.SendResult, error) {
	close(b.started)
	<-ctx.Done()
	return rpc.SendResult{}, ctx.Err()
}

// This is a bounded-wait compatibility control, not proof that the current
// timeout distinguishes stalled worker execution from healthy upload progress.
func TestUnresponsiveMediaWorkerDoesNotHangIndefinitely(t *testing.T) {
	backend := &unresponsiveMediaBackend{fakeBackend: &fakeBackend{}, started: make(chan struct{})}
	client := rpcClient(t, backend, 60*time.Millisecond)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	started := time.Now()
	_, err := client.SendMessage(ctx, rpc.SendRequest{ChannelID: 7,
		Media: &rpc.SendMedia{Kind: "document", Name: "fixture", Data: []byte("fixture")},
	})
	select {
	case <-backend.started:
	default:
		t.Fatal("worker never received the request")
	}
	if err == nil || ctx.Err() != nil || time.Since(started) >= time.Second {
		t.Fatalf("error=%v parent=%v elapsed=%v; stalled worker must be bounded before parent deadline", err, ctx.Err(), time.Since(started))
	}
}

// Replacing the short client timeout must not leave the multipart body write
// unbounded if the worker stops reading its socket.
func TestMediaRPCStalledBodyWriteRemainsBounded(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	done := make(chan struct{})
	release := make(chan struct{})
	go func() {
		defer close(done)
		reader := bufio.NewReader(serverConn)
		for {
			line, err := reader.ReadString('\n')
			if err != nil || line == "\r\n" {
				break
			}
		}
		<-release
	}()
	defer func() { close(release); _ = serverConn.Close(); <-done }()
	client := rpc.NewClientWithDialer(func(context.Context, string, string) (net.Conn, error) {
		return clientConn, nil
	}, 60*time.Millisecond)
	defer client.Close()
	// Stop socket reads after the headers. The server side will be closed in
	// cleanup after the client's write is canceled.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	start := time.Now()
	_, err := client.SendMessage(ctx, rpc.SendRequest{ChannelID: 7,
		Media: &rpc.SendMedia{Kind: "document", Name: "fixture", Data: make([]byte, 3<<20)},
	})
	if err == nil || ctx.Err() != nil || time.Since(start) >= time.Second {
		t.Fatalf("error=%v parent=%v elapsed=%v; stalled body must be bounded", err, ctx.Err(), time.Since(start))
	}
}

func TestMediaRPCProgressingBodyOutlivesOrdinaryBudget(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	done := make(chan error, 1)
	go func() {
		defer serverConn.Close()
		req, err := http.ReadRequest(bufio.NewReader(serverConn))
		if err != nil {
			done <- err
			return
		}
		buf := make([]byte, 32<<10)
		for {
			_, err = req.Body.Read(buf)
			if err == io.EOF {
				break
			}
			if err != nil {
				done <- err
				return
			}
			time.Sleep(15 * time.Millisecond)
		}
		body := "{\"type\":\"result\",\"result\":{\"message\":{\"id\":42}}}\n"
		_, err = fmt.Fprintf(serverConn, "HTTP/1.1 200 OK\r\nContent-Type: application/x-telesync-media-events\r\nContent-Length: %d\r\n\r\n%s", len(body), body)
		done <- err
	}()
	client := rpc.NewClientWithDialer(func(context.Context, string, string) (net.Conn, error) {
		return clientConn, nil
	}, 100*time.Millisecond)
	defer client.Close()
	start := time.Now()
	result, err := client.SendMessage(context.Background(), rpc.SendRequest{ChannelID: 7,
		Media: &rpc.SendMedia{Kind: "document", Name: "fixture", Data: make([]byte, 256<<10)},
	})
	serverErr := <-done
	if err != nil || result.Message == nil || result.Message.ID != 42 || time.Since(start) <= 100*time.Millisecond {
		t.Fatalf("result=%+v err=%v elapsed=%v; progressing body must outlive ordinary budget", result, err, time.Since(start))
	}
	if serverErr != nil {
		t.Fatal(serverErr)
	}
}

func (b *deadlinePolicyBackend) SendMessage(context.Context, rpc.SendRequest) (rpc.SendResult, error) {
	b.calls.Add(1)
	return rpc.SendResult{Message: &rpc.Message{ID: 42}}, nil
}

func TestMediaDeadlinePolicyFailureDoesNotInvokeWorker(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormField("request")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write([]byte(`{"channel_id":7,"media":{"kind":"document","name":"fixture"}}`))
	part, err = writer.CreateFormFile("media", "fixture")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write([]byte("fixture"))
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/messages", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	recorder := httptest.NewRecorder() // Does not implement SetWriteDeadline.
	backend := &deadlinePolicyBackend{fakeBackend: &fakeBackend{}}
	rpc.NewHandler(backend).ServeHTTP(recorder, request)
	if backend.calls.Load() != 0 || recorder.Code < 400 {
		t.Fatalf("status=%d send calls=%d; unsupported deadline policy must fail before publication", recorder.Code, backend.calls.Load())
	}
}

func (b *progressingUploadBackend) SendMessage(ctx context.Context, req rpc.SendRequest) (rpc.SendResult, error) {
	if err := rpc.MediaUploadStarted(ctx); err != nil {
		return rpc.SendResult{}, err
	}
	_, err := uploader.NewUploader(b).FromBytes(ctx, req.Media.Name, req.Media.Data)
	if err != nil {
		return rpc.SendResult{}, err
	}
	if err := rpc.MediaPublicationStarted(ctx); err != nil {
		return rpc.SendResult{}, err
	}
	b.publish.Add(1)
	return rpc.SendResult{Message: &rpc.Message{ID: 42}}, nil
}

func (b *progressingUploadBackend) acknowledge(ctx context.Context, data []byte) (bool, error) {
	if b.started != nil {
		select {
		case b.started <- struct{}{}:
		default:
		}
	}
	timer := time.NewTimer(b.delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		if b.canceled != nil {
			select {
			case b.canceled <- struct{}{}:
			default:
			}
		}
		return false, ctx.Err()
	case <-timer.C:
	}
	if !bytes.Equal(data, bytes.Repeat([]byte{0x5a}, len(data))) {
		return false, context.Canceled
	}
	b.parts.Add(1)
	b.totalBytes.Add(int64(len(data)))
	return true, nil
}

func TestMultipartUploadExplicitCancellationReachesWorker(t *testing.T) {
	backend := &progressingUploadBackend{
		fakeBackend: &fakeBackend{}, delay: time.Second,
		started: make(chan struct{}, 1), canceled: make(chan struct{}, 1),
	}
	client := rpcClient(t, backend, 3*time.Second)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := client.SendMessage(ctx, rpc.SendRequest{ChannelID: 7,
			Media: &rpc.SendMedia{Kind: "document", Name: "fixture.bin", Data: []byte("fixture")},
		})
		done <- err
	}()
	select {
	case <-backend.started:
	case <-time.After(time.Second):
		t.Fatal("worker never started an upload part")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("client error=%v, want cancellation", err)
		}
	case <-time.After(time.Second):
		t.Fatal("client did not stop after cancellation")
	}
	select {
	case <-backend.canceled:
	case <-time.After(time.Second):
		t.Fatal("worker upload context was not canceled")
	}
	if backend.publish.Load() != 0 {
		t.Fatal("publication invoked after canceled upload")
	}
}

// Isolates net/http's response-header timeout from the total HTTP timeout.
// The production constructor sets both to the same configured value, so this
// is a transport control, not a separately configured production RPC client.
func TestResponseHeaderTimeoutIndependentOfTotalBudget(t *testing.T) {
	received := make(chan struct{})
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		close(received)
		<-release
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	defer close(release)
	transport := &http.Transport{
		DialContext:           (&net.Dialer{}).DialContext,
		ResponseHeaderTimeout: 40 * time.Millisecond,
	}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: time.Second}
	_, err := client.Post(server.URL, "application/octet-stream", strings.NewReader("file"))
	select {
	case <-received:
	default:
		t.Fatal("server did not receive complete request body")
	}
	if err == nil || !strings.Contains(err.Error(), "timeout awaiting response headers") {
		t.Fatalf("err=%v, want response header timeout", err)
	}
}

func (b *progressingUploadBackend) UploadSaveFilePart(ctx context.Context, req *tg.UploadSaveFilePartRequest) (bool, error) {
	return b.acknowledge(ctx, req.Bytes)
}

func (b *progressingUploadBackend) UploadSaveBigFilePart(ctx context.Context, req *tg.UploadSaveBigFilePartRequest) (bool, error) {
	ok, err := b.acknowledge(ctx, req.Bytes)
	if ok {
		b.bigParts.Add(1)
	}
	return ok, err
}

func TestProgressingMediaUploadOutlivesOrdinaryRPCBudget(t *testing.T) {
	backend := &progressingUploadBackend{fakeBackend: &fakeBackend{}, delay: 10 * time.Millisecond}
	client := rpcClient(t, backend, 100*time.Millisecond)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	result, err := client.SendMessage(ctx, rpc.SendRequest{
		ChannelID: 7,
		Media: &rpc.SendMedia{
			Kind: "document", Name: "fixture.bin", MimeType: "application/octet-stream",
			Data: bytes.Repeat([]byte{0x5a}, 3<<20),
		},
	})
	if err != nil {
		t.Fatalf("progressing upload failed after %d acknowledged parts: %v", backend.parts.Load(), err)
	}
	if result.Message == nil || result.Message.ID != 42 || backend.parts.Load() != 24 {
		t.Fatalf("result=%+v acknowledged parts=%d, want message 42 and 24 parts", result, backend.parts.Load())
	}
}

// This control uses the same bytes and part responder as the acceptance test;
// its longer budget is for diagnosis only, not the proposed production fix.
func TestProgressingMediaUploadControl(t *testing.T) {
	backend := &progressingUploadBackend{fakeBackend: &fakeBackend{}, delay: 10 * time.Millisecond}
	client := rpcClient(t, backend, time.Second)
	result, err := client.SendMessage(context.Background(), rpc.SendRequest{
		ChannelID: 7,
		Media: &rpc.SendMedia{
			Kind: "document", Name: "fixture.bin", MimeType: "application/octet-stream",
			Data: bytes.Repeat([]byte{0x5a}, 3<<20),
		},
	})
	if err != nil || result.Message == nil || result.Message.ID != 42 || backend.parts.Load() != 24 {
		t.Fatalf("result=%+v err=%v acknowledged=%d, want message 42 and 24 parts", result, err, backend.parts.Load())
	}
}

func TestPinnedUploaderDocumentSizesAndNames(t *testing.T) {
	for _, tc := range []struct {
		name  string
		size  int
		parts int64
		big   bool
	}{
		{"small.bin", 1024, 1, false},
		{"threshold.bin", 10 << 20, 80, false},
		{"above.bin", (10 << 20) + 1, 81, true},
		{"fixture.apk", 28023134, 214, true},
		{"fixture.bin", 28023134, 214, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			backend := &progressingUploadBackend{fakeBackend: &fakeBackend{}}
			file, err := uploader.NewUploader(backend).FromBytes(context.Background(), tc.name, bytes.Repeat([]byte{0x5a}, tc.size))
			if err != nil {
				t.Fatal(err)
			}
			if backend.parts.Load() != tc.parts || backend.totalBytes.Load() != int64(tc.size) {
				t.Fatalf("parts=%d bytes=%d; want parts=%d bytes=%d", backend.parts.Load(), backend.totalBytes.Load(), tc.parts, tc.size)
			}
			_, isBig := file.(*tg.InputFileBig)
			if isBig != tc.big || (backend.bigParts.Load() > 0) != tc.big {
				t.Fatalf("big file=%t big parts=%d, want big=%t", isBig, backend.bigParts.Load(), tc.big)
			}
		})
	}
}
