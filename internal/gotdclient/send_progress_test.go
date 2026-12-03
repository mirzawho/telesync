package gotdclient

import (
	"context"
	"testing"

	"github.com/gotd/td/telegram/uploader"
)

func TestSendUploadProgressCountsAcknowledgedParts(t *testing.T) {
	p := &sendUploadProgress{}
	for _, state := range []uploader.ProgressState{
		{Part: 1, Uploaded: 128},
		{Part: 1, Uploaded: 128},
		{Part: 2, Uploaded: 135},
	} {
		if err := p.Chunk(context.Background(), state); err != nil {
			t.Fatal(err)
		}
	}
	if got := p.bytes(); got != 135 {
		t.Fatalf("acknowledged bytes = %d, want 135", got)
	}
}
