package publishing_test

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mirza/telesync/internal/automation/publishing"
	"github.com/mirza/telesync/internal/channelstore"
	"github.com/mirza/telesync/internal/rpc"
	"github.com/mirza/telesync/internal/wordpress"
)

// The idempotency record is what makes a retry safe, so it has to be written
// whatever happens to the caller. A request that ends before the record is
// kept leaves the key with no outcome, and a key with no outcome can never be
// used again: the publication is not repeated and not delivered.

// abandoningWorker is a destination whose send is cut short because the caller
// went away: the request context ends mid-send and the worker answers with it.
type abandoningWorker struct {
	*fakeWorker
	gone context.CancelFunc
}

func (w *abandoningWorker) SendMessage(ctx context.Context, req rpc.SendRequest) (rpc.SendResult, error) {
	w.sends = append(w.sends, req) // the send is attempted before the caller goes
	w.gone()
	return rpc.SendResult{}, ctx.Err()
}

// abandoningWorld publishes through a destination that takes the request
// context down with it.
func abandoningWorld(t *testing.T) (*world, *publishing.Service, context.Context, context.CancelFunc) {
	t.Helper()
	w := newWorld(t)
	w.grant(t, channelstore.PermissionContentPublish, channelstore.PermissionChannelsView)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return w, &publishing.Service{
		Workers:   registry{worker: &abandoningWorker{fakeWorker: w.worker, gone: cancel}},
		Channels:  w.store,
		Publishes: w.store,
		Actors:    w.store,
	}, ctx, cancel
}

func TestAnOutcomeIsStillRecordedWhenTheCallerGoesAway(t *testing.T) {
	w, service, ctx, _ := abandoningWorld(t)

	if _, err := service.Publish(ctx, w.request()); err == nil {
		t.Fatal("a send that never completed must not report success")
	}

	stored, found, err := w.store.GetPublishOperation(context.Background(), w.user.ID, w.request().IdempotencyKey)
	if err != nil || !found {
		t.Fatalf("the attempt must still be on record: found=%v err=%v", found, err)
	}
	if stored.Status == channelstore.PublishInFlight {
		t.Fatalf("the attempt was left %q: this key can never be used again", stored.Status)
	}
}

func TestASendCutShortByItsCallerIsNotOfferedForRetry(t *testing.T) {
	w, service, ctx, _ := abandoningWorld(t)

	if _, err := service.Publish(ctx, w.request()); err == nil {
		t.Fatal("a send that never completed must not report success")
	}

	stored, found, err := w.store.GetPublishOperation(context.Background(), w.user.ID, w.request().IdempotencyKey)
	if err != nil || !found {
		t.Fatalf("get: found=%v err=%v", found, err)
	}
	// The send was cut short, so the post may already be on the channel. A
	// recorded failure would hand the key back for a retry and could publish
	// the same thing twice; an uncertain outcome never does.
	if stored.Status != channelstore.PublishUnknown {
		t.Fatalf("status = %q, want %q", stored.Status, channelstore.PublishUnknown)
	}

	if _, err := service.Publish(context.Background(), w.request()); err == nil {
		t.Fatal("an uncertain outcome must not be run again behind the caller's back")
	} else if code := publishing.CodeOf(err); code != publishing.CodePublishUnknown {
		t.Fatalf("code = %q, want %q (err = %v)", code, publishing.CodePublishUnknown, err)
	}
	if len(w.worker.sends) != 1 {
		t.Fatalf("sends = %d, want 1 — the second attempt must not post again", len(w.worker.sends))
	}
}

// failingRecords keeps the reservation but refuses to record what came of it.
type failingRecords struct {
	publishing.PublishRecords
}

func (failingRecords) FinishPublishOperation(context.Context, channelstore.PublishOperation, channelstore.PublishStatus, string, string) error {
	return errors.New("the record store refused the outcome")
}

func TestAnOutcomeThatCannotBeRecordedIsNotSwallowed(t *testing.T) {
	w := newWorld(t)
	w.grant(t, channelstore.PermissionContentPublish, channelstore.PermissionChannelsView)

	var logged []string
	service := &publishing.Service{
		Workers:   registry{worker: w.worker},
		Channels:  w.store,
		Publishes: failingRecords{w.store},
		Actors:    w.store,
		Logf:      func(format string, args ...any) { logged = append(logged, strings.TrimSpace(format)) },
	}

	if _, err := service.Publish(context.Background(), w.request()); err != nil {
		t.Fatalf("the publication itself succeeded: %v", err)
	}
	if len(logged) == 0 {
		t.Fatal("an outcome that could not be recorded was dropped in silence")
	}
}

// The post is out and the record is not. The answer keeps the result the caller
// needs — the message it just created — and says plainly that nothing is on
// record, because a caller who reads a clean success would expect a retry with
// this key to work, and might publish the same thing again under a new one.
func TestAnUnrecordedOutcomeIsNamedInTheAnswer(t *testing.T) {
	w := newWorld(t)
	w.grant(t, channelstore.PermissionContentPublish, channelstore.PermissionChannelsView)

	res, err := (&publishing.Service{
		Workers:   registry{worker: w.worker},
		Channels:  w.store,
		Publishes: failingRecords{w.store},
		Actors:    w.store,
	}).PublishTelegram(context.Background(), actorFor(t, w), "dest", requestFor(w))
	if err != nil {
		t.Fatalf("the post went out: %v", err)
	}
	body := decodePayload(t, res.Payload)
	if body["recorded"] != false {
		t.Fatalf("recorded = %v, want false", body["recorded"])
	}
	if body["record_error_code"] != publishing.CodePublishPartial {
		t.Fatalf("record_error_code = %v, want %q", body["record_error_code"], publishing.CodePublishPartial)
	}
	if body["destination"] == nil {
		t.Fatal("the answer lost the result the caller needs in order to not send it again")
	}
}

func TestARecordedOutcomeCarriesNoRecordedFlag(t *testing.T) {
	w := newWorld(t)
	w.grant(t, channelstore.PermissionContentPublish, channelstore.PermissionChannelsView)

	res, err := w.service.PublishTelegram(context.Background(), actorFor(t, w), "dest", requestFor(w))
	if err != nil {
		t.Fatalf("PublishTelegram: %v", err)
	}
	body := decodePayload(t, res.Payload)
	if _, flagged := body["recorded"]; flagged {
		t.Fatal("a normally recorded publish must not carry a recorded flag")
	}
	if body["destination"] == nil {
		t.Fatal("the answer lost its result")
	}
}

func decodePayload(t *testing.T, payload json.RawMessage) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(payload, &body); err != nil {
		t.Fatalf("payload is not a JSON object: %v", err)
	}
	return body
}

// timingOutSite is the one WordPress failure whose outcome is unknown: the
// request went out and no answer came back, so the post may already exist.
type timingOutSite struct {
	*fakeSiteClient
	calls int
}

func (c *timingOutSite) CreatePost(context.Context, string, string, string, wordpress.PostInput) (wordpress.PostResult, error) {
	c.calls++
	return wordpress.PostResult{}, wordpress.ErrTimeout
}

// A WordPress post that was never confirmed must not be offered for a retry.
// The panel derives its key from the body, so the same body reuses the key —
// and a retry would put the same post on the site twice.
func TestAWordPressPostWhoseOutcomeIsUnknownIsNotRetried(t *testing.T) {
	w := newWorld(t)
	w.grant(t, channelstore.PermissionContentPublish, channelstore.PermissionChannelsView,
		channelstore.PermissionWordPressView)

	site := &timingOutSite{fakeSiteClient: &fakeSiteClient{}}
	service := &publishing.Service{
		Workers:   registry{worker: w.worker},
		Channels:  w.store,
		Publishes: w.store,
		Actors:    w.store,
		Sites: fakeSites{
			site: channelstore.WordPressSite{
				ID: 3, OwnerUserID: w.user.ID,
				URL: "https://site.example.com", Username: "editor",
			},
			have: true,
		},
		Secrets:    fakeSecrets{},
		SiteClient: site,
	}
	post := publishing.WordPressPost{
		Source:         publishing.RequestSource{LocalChannelID: w.source.ID, MessageID: 9},
		Post:           publishing.WPPost{Title: "Title", Content: "Body"},
		Media:          publishing.RequestMedia{Mode: publishing.MediaPreserveSource},
		IdempotencyKey: "wp-key-1",
	}

	_, err := service.PublishWordPress(context.Background(), actorFor(t, w), 3, post)
	if code := publishing.CodeOf(err); code != publishing.CodePublishWordPressTimeout {
		t.Fatalf("code = %q, want %q (err = %v)", code, publishing.CodePublishWordPressTimeout, err)
	}

	stored, found, err := w.store.GetPublishOperation(context.Background(), w.user.ID, post.IdempotencyKey)
	if err != nil || !found {
		t.Fatalf("get: found=%v err=%v", found, err)
	}
	if stored.Status != channelstore.PublishUnknown {
		t.Fatalf("status = %q, want %q — the site may already have the post",
			stored.Status, channelstore.PublishUnknown)
	}

	if _, err := service.PublishWordPress(context.Background(), actorFor(t, w), 3, post); err == nil {
		t.Fatal("an uncertain outcome must not be run again behind the caller's back")
	}
	if site.calls != 1 {
		t.Fatalf("the site was called %d times; the second attempt must not post again", site.calls)
	}
}

// bigIDWorker answers with a message whose media size is a real 64-bit id, the
// shape Telegram returns for a custom emoji's document.
type bigIDWorker struct {
	*fakeWorker
	result rpc.SendResult
}

func (w *bigIDWorker) SendMessage(_ context.Context, req rpc.SendRequest) (rpc.SendResult, error) {
	w.sends = append(w.sends, req)
	return w.result, nil
}

// Marking an answer must not touch a byte of the destination's own result. The
// obvious way to add a key — decode into a map and re-encode — turns every
// number into a float64, and an id past 2^53 does not survive that: the client
// would be handed a document id that never existed.
func TestAMarkedAnswerKeepsTheDestinationsOwnNumbers(t *testing.T) {
	const documentID = 5389472394572394572
	w := newWorld(t)
	w.grant(t, channelstore.PermissionContentPublish, channelstore.PermissionChannelsView)

	service := &publishing.Service{
		Workers: registry{worker: &bigIDWorker{fakeWorker: w.worker, result: rpc.SendResult{
			Message: &rpc.Message{
				ID: 4321, Text: "hello",
				Media: &rpc.Media{ID: "555:9", Size: documentID},
			},
			ChannelID: "777",
		}}},
		Channels: w.store,
		// The record store refuses the outcome, so the answer is the one that
		// gets marked.
		Publishes: failingRecords{w.store},
		Actors:    w.store,
	}

	res, err := service.PublishTelegram(context.Background(), actorFor(t, w), "dest", requestFor(w))
	if err != nil {
		t.Fatalf("the post went out: %v", err)
	}
	// Read the bytes, not the decoded map: decoding is the very thing under test.
	if !strings.Contains(string(res.Payload), strconv.FormatInt(documentID, 10)) {
		t.Fatalf("the destination's own id was rounded: %s", res.Payload)
	}
	if body := decodePayload(t, res.Payload); body["recorded"] != false {
		t.Fatalf("recorded = %v, want false", body["recorded"])
	}
}

// A take-over is not an ordinary retry. The attempt it replaced never reported
// an outcome, so the content may already be on the channel: the answer says so
// rather than leaving a caller to assume this post is the only one.
func TestATakeoverIsNamedInTheAnswer(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	w := newWorld(t, func(o *channelstore.Options) {
		o.Now = func() time.Time { return now }
	})
	w.grant(t, channelstore.PermissionContentPublish, channelstore.PermissionChannelsView)

	// The first attempt's outcome is refused by the record store, so its key is
	// left with no answer at all — the state a take-over exists to recover from.
	stranded := &publishing.Service{
		Workers: registry{worker: w.worker}, Channels: w.store,
		Publishes: failingRecords{w.store}, Actors: w.store,
	}
	if _, err := stranded.PublishTelegram(context.Background(), actorFor(t, w), "dest", requestFor(w)); err != nil {
		t.Fatalf("the first attempt: %v", err)
	}

	now = now.Add(2 * channelstore.AbandonedAttemptAfter)
	res, err := w.service.PublishTelegram(context.Background(), actorFor(t, w), "dest", requestFor(w))
	if err != nil {
		t.Fatalf("the take-over: %v", err)
	}
	if body := decodePayload(t, res.Payload); body["reclaimed"] != true {
		t.Fatalf("reclaimed = %v, want true", body["reclaimed"])
	}

	// The marker is part of the stored result as well: a later replay of this
	// key says the same thing about where its first finished attempt came from.
	replay, err := w.service.PublishTelegram(context.Background(), actorFor(t, w), "dest", requestFor(w))
	if err != nil {
		t.Fatalf("the replay: %v", err)
	}
	if !replay.Replayed {
		t.Fatal("the third attempt must replay, not publish again")
	}
	if body := decodePayload(t, replay.Payload); body["reclaimed"] != true {
		t.Fatalf("replay reclaimed = %v, want true", body["reclaimed"])
	}
}

func TestAnOrdinaryAttemptIsNotMarkedAsATakeover(t *testing.T) {
	w := newWorld(t)
	w.grant(t, channelstore.PermissionContentPublish, channelstore.PermissionChannelsView)

	res, err := w.service.PublishTelegram(context.Background(), actorFor(t, w), "dest", requestFor(w))
	if err != nil {
		t.Fatalf("PublishTelegram: %v", err)
	}
	if _, marked := decodePayload(t, res.Payload)["reclaimed"]; marked {
		t.Fatal("a first attempt must not be marked as a take-over")
	}
}

// A background workflow never sees the HTTP answer, so the same fact has to
// reach it as a value: a run that thinks its outcome is on record will let its
// next attempt believe a retry is safe when it is not.
func TestAWorkflowResultNamesAnOutcomeThatWasNotRecorded(t *testing.T) {
	w := newWorld(t)
	w.grant(t, channelstore.PermissionContentPublish, channelstore.PermissionChannelsView)

	res, err := (&publishing.Service{
		Workers:   registry{worker: w.worker},
		Channels:  w.store,
		Publishes: failingRecords{w.store},
		Actors:    w.store,
	}).Publish(context.Background(), w.request())
	if err != nil {
		t.Fatalf("the post went out: %v", err)
	}
	if res.Recorded {
		t.Fatal("a workflow must see that nothing is on record")
	}
	if res.RecordErrorCode != publishing.CodePublishPartial {
		t.Fatalf("RecordErrorCode = %q, want %q", res.RecordErrorCode, publishing.CodePublishPartial)
	}
}

func TestAWorkflowResultSaysTheOutcomeIsRecorded(t *testing.T) {
	w := newWorld(t)
	w.grant(t, channelstore.PermissionContentPublish, channelstore.PermissionChannelsView)

	res, err := w.service.Publish(context.Background(), w.request())
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if !res.Recorded {
		t.Fatal("a recorded outcome must report itself recorded")
	}
	if res.RecordErrorCode != "" {
		t.Fatalf("RecordErrorCode = %q, want empty", res.RecordErrorCode)
	}
}
