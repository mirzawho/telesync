package rpc

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

const mediaExecutionHeader = "X-Telesync-Media-Execution"

// A worker's ordinary ReadTimeout is absolute. Media body reads instead use
// an inactivity deadline, retaining the existing 15-second stalled-read limit.
type mediaBodyReader struct {
	io.ReadCloser
	controller *http.ResponseController
}

func (r *mediaBodyReader) Read(p []byte) (int, error) {
	if err := r.controller.SetReadDeadline(time.Now().Add(15 * time.Second)); err != nil {
		return 0, err
	}
	return r.ReadCloser.Read(p)
}

type mediaFrame struct {
	Type   string          `json:"type"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *Error          `json:"error,omitempty"`
}

type mediaExecutionKey struct{}

// MediaUploadStarted marks the point at which the worker's upload watchdog
// owns inactivity. It is not evidence that any part or publication succeeded.
func MediaUploadStarted(ctx context.Context) error {
	if f, ok := ctx.Value(mediaExecutionKey{}).(func(string, context.Context) error); ok {
		return f("upload", ctx)
	}
	return nil
}

// MediaPublicationStarted stops liveness heartbeats before the final send.
// Losing the result from this point is an uncertain publication.
func MediaPublicationStarted(ctx context.Context) error {
	if f, ok := ctx.Value(mediaExecutionKey{}).(func(string, context.Context) error); ok {
		return f("publication", ctx)
	}
	return nil
}

// MediaPublicationRejected records a directly received, classified Telegram
// rejection of sendMedia, not a transport failure or a readback failure.
func MediaPublicationRejected(ctx context.Context) {
	if f, ok := ctx.Value(mediaExecutionKey{}).(func(string, context.Context) error); ok {
		_ = f("rejected", ctx)
	}
}

type mediaWriter struct {
	mu      sync.Mutex
	w       http.ResponseWriter
	timeout time.Duration
	cancel  context.CancelFunc
	phase   string
	upload  context.Context
	err     error
}

func (s *mediaWriter) write(frame mediaFrame) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return s.err
	}
	if frame.Type == "heartbeat" && s.phase != "upload" {
		return nil
	}
	if frame.Type == "heartbeat" && s.upload != nil && s.upload.Err() != nil {
		return nil
	}
	if frame.Type == "upload" || frame.Type == "publication" {
		s.phase = frame.Type
	}
	controller := http.NewResponseController(s.w)
	if err := controller.SetWriteDeadline(time.Now().Add(s.timeout)); err != nil {
		s.err = err
	} else if err := json.NewEncoder(s.w).Encode(frame); err != nil {
		s.err = err
	} else if err := controller.Flush(); err != nil {
		s.err = err
	}
	if s.err != nil {
		s.cancel()
	}
	return s.err
}

func (h *handler) serveMediaExecution(w http.ResponseWriter, r *http.Request, req SendRequest) {
	timeoutMS, _ := strconv.ParseInt(r.Header.Get(mediaExecutionHeader), 10, 64)
	timeout := time.Duration(timeoutMS) * time.Millisecond
	if timeout < 10*time.Millisecond {
		timeout = 10 * time.Millisecond
	}
	if timeout > 30*time.Second {
		timeout = 30 * time.Second
	}
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	writer := &mediaWriter{w: w, timeout: timeout, cancel: cancel}
	w.Header().Set("Content-Type", "application/x-telesync-media-events")
	if err := writer.write(mediaFrame{Type: "accepted"}); err != nil {
		return
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(timeout / 3)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if writer.write(mediaFrame{Type: "heartbeat"}) != nil {
					return
				}
			}
		}
	}()
	operationCtx := context.WithValue(ctx, mediaExecutionKey{}, func(phase string, phaseCtx context.Context) error {
		if phase == "rejected" {
			writer.mu.Lock()
			if writer.phase == "publication" {
				writer.phase = "rejected"
			}
			writer.mu.Unlock()
			return nil
		}
		if phase == "upload" {
			writer.mu.Lock()
			writer.upload = phaseCtx
			writer.mu.Unlock()
		}
		return writer.write(mediaFrame{Type: phase})
	})
	out, err := h.backend.SendMessage(operationCtx, req)
	cancel()
	<-done
	if err != nil {
		coded, _ := classify(err)
		writer.mu.Lock()
		publishing := writer.phase == "publication"
		writer.mu.Unlock()
		if publishing {
			// Once the final Telegram call may have begun, even a worker
			// error cannot establish that publication did not happen.
			coded = NewError(CodeSendOutcomeUnknown, "The destination send result could not be verified.", 0)
		}
		_ = writer.write(mediaFrame{Type: "result", Error: coded})
		return
	}
	result, err := json.Marshal(out)
	if err != nil {
		_ = writer.write(mediaFrame{Type: "result", Error: NewError(CodeInternal, "The worker failed to encode the result.", 0)})
		return
	}
	_ = writer.write(mediaFrame{Type: "result", Result: result})
}

// mediaWriteConn bounds each socket write without imposing a total transfer
// duration. This connection belongs exclusively to a media request.
type mediaWriteConn struct {
	net.Conn
	timeout time.Duration
}

type mediaResponseWatch struct {
	mu       sync.Mutex
	timer    *time.Timer
	deadline time.Time
	timeout  time.Duration
	cancel   context.CancelFunc
	expired  bool
	stopped  bool
}

func newMediaResponseWatch(timeout time.Duration, cancel context.CancelFunc) *mediaResponseWatch {
	w := &mediaResponseWatch{timeout: timeout, cancel: cancel, deadline: time.Now().Add(timeout)}
	w.mu.Lock()
	w.timer = time.AfterFunc(timeout, w.check)
	w.mu.Unlock()
	return w
}

func (w *mediaResponseWatch) check() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.stopped {
		return
	}
	if remaining := time.Until(w.deadline); remaining > 0 {
		w.timer.Reset(remaining)
		return
	}
	w.expired = true
	w.cancel()
}

func (w *mediaResponseWatch) reset() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.stopped && !w.expired {
		w.deadline = time.Now().Add(w.timeout)
		w.timer.Reset(w.timeout)
	}
}

func (w *mediaResponseWatch) stop() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.stopped = true
	w.timer.Stop()
}

func (w *mediaResponseWatch) timedOut() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.expired
}

func (c *mediaWriteConn) Write(p []byte) (int, error) {
	if err := c.Conn.SetWriteDeadline(time.Now().Add(c.timeout)); err != nil {
		return 0, err
	}
	n, err := c.Conn.Write(p)
	_ = c.Conn.SetWriteDeadline(time.Time{})
	return n, err
}

func (c *Client) doMedia(req *http.Request, dst any) error {
	ctx, cancel := context.WithCancel(req.Context())
	defer cancel()
	req = req.WithContext(ctx)
	req.Header.Set(mediaExecutionHeader, strconv.FormatInt(c.timeout.Milliseconds(), 10))
	resp, err := c.media.Do(req)
	if err != nil {
		return requestError(req.Context(), err)
	}
	defer resp.Body.Close()
	watch := newMediaResponseWatch(c.timeout, cancel)
	defer watch.stop()
	if resp.StatusCode != http.StatusOK {
		var body json.RawMessage
		if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&body); err != nil {
			if watch.timedOut() {
				return fmt.Errorf("%w: media worker stopped responding", ErrTimeout)
			}
			return fmt.Errorf("%w: %w", ErrUnavailable, err)
		}
		return decodeErrorBody(resp.StatusCode, body)
	}
	if resp.Header.Get("Content-Type") != "application/x-telesync-media-events" {
		return fmt.Errorf("%w: invalid media execution response", ErrUnavailable)
	}
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 4096), 64<<20)
	publication := false
	for {
		var frame mediaFrame
		if !scanner.Scan() {
			if watch.timedOut() {
				return fmt.Errorf("%w: media worker stopped responding", ErrTimeout)
			}
			if req.Context().Err() != nil {
				return requestError(req.Context(), req.Context().Err())
			}
			return fmt.Errorf("%w: media worker response ended: %v", ErrUnavailable, scanner.Err())
		}
		if err := json.Unmarshal(scanner.Bytes(), &frame); err != nil {
			return fmt.Errorf("%w: invalid media execution event: %v", ErrUnavailable, err)
		}
		switch frame.Type {
		case "accepted", "upload", "heartbeat":
			if !publication {
				watch.reset()
			}
		case "publication":
			publication = true
			watch.reset()
		case "result":
			if frame.Error != nil {
				if frame.Error.Code == "" || len(frame.Result) != 0 {
					return fmt.Errorf("%w: malformed media error result", ErrUnavailable)
				}
				return frame.Error.wire()
			}
			if len(frame.Result) == 0 {
				return fmt.Errorf("%w: missing media result", ErrUnavailable)
			}
			if err := json.Unmarshal(frame.Result, dst); err != nil {
				return fmt.Errorf("%w: invalid media result: %v", ErrUnavailable, err)
			}
			if result, ok := dst.(*SendResult); !ok || result.Message == nil || result.Message.ID <= 0 {
				return fmt.Errorf("%w: media result has no confirmed message id", ErrUnavailable)
			}
			return nil
		default:
			return fmt.Errorf("%w: invalid media execution event", ErrUnavailable)
		}
	}
}
