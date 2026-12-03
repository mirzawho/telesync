package channelcopy_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mirza/telesync/internal/automation"
	"github.com/mirza/telesync/internal/automation/publishing"
	"github.com/mirza/telesync/internal/channelcopy"
	"github.com/mirza/telesync/internal/rpc"
)

type progressingCopyPublisher struct {
	progress atomic.Int64
	started  chan struct{}
}

func (p *progressingCopyPublisher) PublishTelegram(ctx context.Context, _ publishing.Actor, _ string, req publishing.Request) (publishing.TelegramResult, error) {
	if req.Media.Mode != publishing.MediaPreserveSource {
		return publishing.TelegramResult{}, errors.New("source media was not preserved")
	}
	close(p.started)
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()
	for p.progress.Load() < 5 {
		select {
		case <-ctx.Done():
			return publishing.TelegramResult{}, ctx.Err()
		case <-ticker.C:
			p.progress.Add(1)
		}
	}
	return publishing.TelegramResult{Message: &rpc.Message{ID: 4321}}, nil
}

func TestBulkCopyHandlerKeepsJobContextForProgressAndCancellation(t *testing.T) {
	for _, cancelJob := range []bool{false, true} {
		name := "progress"
		if cancelJob {
			name = "job_canceled"
		}
		t.Run(name, func(t *testing.T) {
			msg := message(12, "")
			msg.Media = &rpc.Media{Type: "document", Size: 42}
			f := newCopyFixture(t, map[int]rpc.MessagePage{1: {Messages: []rpc.Message{msg}}})
			publisher := &progressingCopyPublisher{started: make(chan struct{})}
			svc := channelcopy.New(channelcopy.Config{
				Store: f.store, Workers: copyWorkers{f.sourceAccount.ID: f.worker},
				Publisher: publisher, Authorizers: f.store, Enqueuer: f.enqueuer,
			})
			end := 12
			op, created, err := svc.Accept(context.Background(), channelcopy.AcceptInput{
				UserID: f.owner.ID, SourceAccountID: f.sourceAccount.ID,
				SourceLocalChannelID: f.sourceChannel.ID, SourceChannelID: f.sourceChannel.ChannelID,
				DestinationAccountID: f.destination.ID, DestinationLocalChannelID: f.destinationChan.ID,
				DestinationChannelID: f.destinationChan.ChannelID,
				Range:                channelcopy.Range{Kind: channelcopy.RangeMessageIDs, StartID: 12, EndID: &end},
				SourceWorker:         f.worker,
			})
			if err != nil || !created {
				t.Fatalf("accept created=%t err=%v", created, err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			done := make(chan error, 1)
			go func() {
				done <- svc.Execute(ctx, automation.Job{
					EventID: op.PublicID + "#run-1", Kind: automation.JobTelegramChannelCopy,
					TargetID: f.destinationChan.ChannelID,
					Owner:    automation.Owner{OwnerUserID: f.owner.ID, AccountID: f.destination.ID},
				})
			}()
			select {
			case <-publisher.started:
			case <-time.After(2 * time.Second):
				t.Fatal("publisher was not invoked")
			}
			if cancelJob {
				cancel()
			}
			select {
			case err := <-done:
				if cancelJob {
					if ctx.Err() == nil || publisher.progress.Load() >= 5 {
						t.Fatalf("cancellation failed: err=%v progress=%d", err, publisher.progress.Load())
					}
				} else if err != nil || publisher.progress.Load() != 5 {
					t.Fatalf("execute err=%v progress=%d", err, publisher.progress.Load())
				}
			case <-time.After(2 * time.Second):
				t.Fatal("bulk handler did not return")
			}
		})
	}
}
