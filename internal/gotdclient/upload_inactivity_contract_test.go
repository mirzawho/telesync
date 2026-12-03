package gotdclient

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gotd/td/telegram/uploader"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
	"github.com/mirza/telesync/internal/tgapi"
)

type contractPartClient struct {
	calls atomic.Int64
	stall bool
	delay time.Duration
}

type floodContractClient struct{ calls atomic.Int64 }

func (c *floodContractClient) UploadSaveFilePart(context.Context, *tg.UploadSaveFilePartRequest) (bool, error) {
	c.calls.Add(1)
	return false, tgerr.New(420, "FLOOD_WAIT_3")
}

func (c *floodContractClient) UploadSaveBigFilePart(context.Context, *tg.UploadSaveBigFilePartRequest) (bool, error) {
	c.calls.Add(1)
	return false, tgerr.New(420, "FLOOD_WAIT_3")
}

func TestFloodAwareUploaderReturnsWaitWithoutInternalRetry(t *testing.T) {
	for _, size := range []int{1024, (10 << 20) + 1} {
		base := &floodContractClient{}
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		_, err := uploader.NewUploader(newFloodAwareUploadClient(base)).FromBytes(ctx, "fixture", make([]byte, size))
		cancel()
		var wait tgapi.FloodWait
		if !errors.As(err, &wait) || wait.Seconds != 3 || base.calls.Load() != 1 {
			t.Fatalf("size=%d err=%v calls=%d; want one pre-publication FLOOD_WAIT_3", size, err, base.calls.Load())
		}
	}
}

func (c *contractPartClient) part(ctx context.Context) (bool, error) {
	n := c.calls.Add(1)
	if c.stall && n > 2 {
		<-ctx.Done()
		return false, ctx.Err()
	}
	timer := time.NewTimer(c.delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false, ctx.Err()
	case <-timer.C:
		return true, nil
	}
}

func (c *contractPartClient) UploadSaveFilePart(ctx context.Context, _ *tg.UploadSaveFilePartRequest) (bool, error) {
	return c.part(ctx)
}

func (c *contractPartClient) UploadSaveBigFilePart(ctx context.Context, _ *tg.UploadSaveBigFilePartRequest) (bool, error) {
	return c.part(ctx)
}

func TestUploadInactivityGuardStopsStallBeforePublication(t *testing.T) {
	const inactivity = 70 * time.Millisecond
	guard, uploadCtx := newUploadProgressGuard(context.Background(), inactivity)
	client := &contractPartClient{stall: true, delay: 10 * time.Millisecond}
	_, err := uploader.NewUploader(client).WithProgress(guard).FromBytes(uploadCtx, "fixture", make([]byte, 4*128*1024))
	guard.Stop()
	if err == nil || !errors.Is(context.Cause(uploadCtx), ErrUploadInactivity) || client.calls.Load() != 3 {
		t.Fatalf("error=%v cause=%v calls=%d", err, context.Cause(uploadCtx), client.calls.Load())
	}
	select {
	case <-guard.Done():
	case <-time.After(time.Second):
		t.Fatal("inactivity watchdog leaked")
	}
	// Uploader returned an error before caller could invoke MessagesSendMedia.
}

func TestUploadProgressAcrossSeveralInactivityIntervals(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const inactivity = 70 * time.Millisecond
		guard, uploadCtx := newUploadProgressGuard(context.Background(), inactivity)
		client := &contractPartClient{delay: 25 * time.Millisecond}
		started := time.Now()
		_, err := uploader.NewUploader(client).WithProgress(guard).FromBytes(uploadCtx, "fixture", make([]byte, 8*128*1024))
		guard.Stop()
		if err != nil || client.calls.Load() != 8 || time.Since(started) < 2*inactivity {
			t.Fatalf("err=%v calls=%d elapsed=%v", err, client.calls.Load(), time.Since(started))
		}
		select {
		case <-guard.Done():
		case <-time.After(time.Second):
			t.Fatal("completed upload leaked its watchdog")
		}
	})
}

func TestUploadGuardStopsOnParentCancellation(t *testing.T) {
	parent, cancel := context.WithCancel(context.Background())
	guard, uploadCtx := newUploadProgressGuard(parent, time.Second)
	cancel()
	select {
	case <-uploadCtx.Done():
	case <-time.After(time.Second):
		t.Fatal("upload did not observe parent cancellation")
	}
	guard.Stop()
	select {
	case <-guard.Done():
	case <-time.After(time.Second):
		t.Fatal("canceled upload leaked its watchdog")
	}
}

func TestDuplicateAcknowledgementDoesNotResetInactivity(t *testing.T) {
	guard, uploadCtx := newUploadProgressGuard(context.Background(), 80*time.Millisecond)
	defer guard.Stop()
	state := uploader.ProgressState{ID: 1, Part: 1, Uploaded: 128, Total: 256}
	if err := guard.Chunk(uploadCtx, state); err != nil {
		t.Fatal(err)
	}
	ticker := time.NewTicker(15 * time.Millisecond)
	defer ticker.Stop()
	deadline := time.NewTimer(300 * time.Millisecond)
	defer deadline.Stop()
	for {
		select {
		case <-uploadCtx.Done():
			if !errors.Is(context.Cause(uploadCtx), ErrUploadInactivity) {
				t.Fatalf("cause=%v", context.Cause(uploadCtx))
			}
			return
		case <-ticker.C:
			_ = guard.Chunk(uploadCtx, state)
		case <-deadline.C:
			t.Fatal("duplicate acknowledgement incorrectly kept upload alive")
		}
	}
}
