package gotdclient

import (
	"context"
	"sync"
	"time"

	"github.com/gotd/td/telegram/uploader"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
	"github.com/mirza/telesync/internal/tgapi"
)

// ErrUploadInactivity identifies an upload that stopped before publication.
var ErrUploadInactivity = tgapi.ErrUploadInactivity

type uploadProgressGuard struct {
	mu       sync.Mutex
	parts    map[int]struct{}
	last     time.Time
	interval time.Duration
	cancel   context.CancelCauseFunc
	stop     chan struct{}
	done     chan struct{}
	once     sync.Once
	progress sendUploadProgress
}

func newUploadProgressGuard(parent context.Context, interval time.Duration) (*uploadProgressGuard, context.Context) {
	ctx, cancel := context.WithCancelCause(parent)
	g := &uploadProgressGuard{parts: make(map[int]struct{}), last: time.Now(), interval: interval,
		cancel: cancel, stop: make(chan struct{}), done: make(chan struct{})}
	go func() {
		defer close(g.done)
		timer := time.NewTimer(interval)
		defer timer.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-g.stop:
				return
			case <-timer.C:
				g.mu.Lock()
				remaining := g.interval - time.Since(g.last)
				if remaining <= 0 {
					g.cancel(ErrUploadInactivity)
					g.mu.Unlock()
					return
				}
				g.mu.Unlock()
				timer.Reset(remaining)
			}
		}
	}()
	return g, ctx
}

func (g *uploadProgressGuard) Chunk(ctx context.Context, state uploader.ProgressState) error {
	g.mu.Lock()
	if _, ok := g.parts[state.Part]; !ok {
		g.parts[state.Part] = struct{}{}
		g.last = time.Now()
	}
	g.mu.Unlock()
	return g.progress.Chunk(ctx, state)
}

func (g *uploadProgressGuard) Stop() {
	g.once.Do(func() { close(g.stop) })
	<-g.done
	g.cancel(context.Canceled)
}

func (g *uploadProgressGuard) Done() <-chan struct{} { return g.done }

type floodAwareUploadClient struct{ next uploader.Client }

func newFloodAwareUploadClient(next uploader.Client) uploader.Client {
	return floodAwareUploadClient{next: next}
}

func uploadFloodError(err error) error {
	if wait, ok := tgerr.AsFloodWait(err); ok {
		return tgapi.FloodWait{Seconds: int(wait / time.Second)}
	}
	return err
}

func (c floodAwareUploadClient) UploadSaveFilePart(ctx context.Context, req *tg.UploadSaveFilePartRequest) (bool, error) {
	ok, err := c.next.UploadSaveFilePart(ctx, req)
	return ok, uploadFloodError(err)
}

func (c floodAwareUploadClient) UploadSaveBigFilePart(ctx context.Context, req *tg.UploadSaveBigFilePartRequest) (bool, error) {
	ok, err := c.next.UploadSaveBigFilePart(ctx, req)
	return ok, uploadFloodError(err)
}
