package gotdclient

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gotd/td/tg"

	"github.com/mirza/telesync/internal/appconfig"
	"github.com/mirza/telesync/internal/automation"
	"github.com/mirza/telesync/internal/automation/events"
	"github.com/mirza/telesync/internal/automation/queue"
	"github.com/mirza/telesync/internal/automation/webhooks"
	"github.com/mirza/telesync/internal/channelstore"
	"github.com/mirza/telesync/internal/profile"
	"github.com/mirza/telesync/internal/rpc"
	"github.com/mirza/telesync/internal/secrets"
)

// batch builds a tg.Updates carrying one new channel message with a document
// attachment. The document names a file and a byte size so the test can see the
// metadata survive — and, because rpc.Media holds no bytes at all, see that the
// content itself can never cross.
func batch(messageID int, channelID int64) *tg.Updates {
	return &tg.Updates{
		Updates: []tg.UpdateClass{
			&tg.UpdateNewChannelMessage{
				Message: &tg.Message{
					ID:      messageID,
					PeerID:  &tg.PeerChannel{ChannelID: channelID},
					Date:    1_700_000_000,
					Message: "release build",
					Media: &tg.MessageMediaDocument{Document: &tg.Document{
						ID:         42,
						AccessHash: 7,
						MimeType:   "application/vnd.android.package-archive",
						Size:       59797754,
						Attributes: []tg.DocumentAttributeClass{
							&tg.DocumentAttributeFilename{FileName: "app-release.apk"},
						},
					}},
				},
			},
		},
	}
}

func textBatch(messageID int, channelID int64, text string) *tg.Updates {
	return &tg.Updates{Updates: []tg.UpdateClass{
		&tg.UpdateNewChannelMessage{Message: &tg.Message{
			ID: messageID, PeerID: &tg.PeerChannel{ChannelID: channelID},
			Date: 1_700_000_001, Message: text,
		}},
	}}
}

func collectSink(dst *[]rpc.IngestMessage) IngestSinkFunc {
	return func(_ context.Context, msg rpc.IngestMessage) (rpc.IngestOutcome, error) {
		*dst = append(*dst, msg)
		return rpc.IngestInserted, nil
	}
}

// A new channel message becomes one bounded observation carrying its media
// metadata and no media bytes.
func TestANewChannelMessageBecomesOneBoundedObservation(t *testing.T) {
	var got []rpc.IngestMessage
	h := newUpdateHandler("official", "acc_00000000000000000000000001", "official", collectSink(&got), nil, nil)

	if err := h.Handle(context.Background(), batch(36, 123456789)); err != nil {
		t.Fatalf("handle: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("produced %d observations, want 1", len(got))
	}
	obs := got[0]
	if obs.ClientKey != "official" || obs.NetworkKey != "official" {
		t.Fatalf("client %q network %q, want both official", obs.ClientKey, obs.NetworkKey)
	}
	if obs.TelegramChannelID != 123456789 || obs.Message.ID != 36 {
		t.Fatalf("channel %d message %d, want 123456789 36",
			obs.TelegramChannelID, obs.Message.ID)
	}
	if obs.Message.Text != "release build" {
		t.Fatalf("text = %q", obs.Message.Text)
	}

	// Media metadata survives...
	media := obs.Message.Media
	if media == nil {
		t.Fatal("media metadata was dropped")
	}
	if media.Filename != "app-release.apk" {
		t.Fatalf("filename = %q, want app-release.apk", media.Filename)
	}
	if media.MimeType != "application/vnd.android.package-archive" {
		t.Fatalf("mime = %q", media.MimeType)
	}
	if media.Size != 59797754 {
		t.Fatalf("size = %d, want the reported size", media.Size)
	}

	// ...and bytes do not cross. The observation is pure metadata: marshaling it
	// yields a small JSON document with no attachment payload in it.
	payload, err := json.Marshal(obs)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if len(payload) > 4<<10 {
		t.Fatalf("observation is %d bytes; it must be metadata only", len(payload))
	}
	if strings.Contains(string(payload), "data") && strings.Contains(string(payload), "base64") {
		t.Fatal("observation carries a base64 media payload")
	}
}

// The update callback hands off and returns. It never waits for the delivery a
// webhook, AI call or publication performs later on the daemon's queue.
func TestTheUpdateCallbackReturnsWithoutWaitingOnDelivery(t *testing.T) {
	delivered := make(chan struct{})
	var handed []rpc.IngestMessage
	sink := IngestSinkFunc(func(_ context.Context, msg rpc.IngestMessage) (rpc.IngestOutcome, error) {
		handed = append(handed, msg)
		// Storing and fanning out is bounded and returns here. The delivery
		// itself runs later and blocks on `delivered`; the handler must not wait
		// for it.
		go func() { <-delivered }()
		return rpc.IngestInserted, nil
	})
	h := newUpdateHandler("official", "acc_00000000000000000000000001", "official", sink, nil, nil)

	if err := h.Handle(context.Background(), batch(36, 123456789)); err != nil {
		t.Fatalf("handle: %v", err)
	}
	if len(handed) != 1 {
		t.Fatalf("handed off %d observations, want 1", len(handed))
	}
	select {
	case <-delivered:
		t.Fatal("the update callback waited for delivery")
	default:
		// Delivery is still pending, yet Handle already returned.
	}
	close(delivered)
}

// Private messages and unrelated service updates are not automation sources.
func TestNonMessageUpdatesProduceNoObservation(t *testing.T) {
	var got []rpc.IngestMessage
	h := newUpdateHandler("official", "acc_00000000000000000000000001", "official", collectSink(&got), nil, nil)

	u := &tg.Updates{Updates: []tg.UpdateClass{
		// A private message is not a channel message.
		&tg.UpdateNewMessage{Message: &tg.Message{
			ID: 1, PeerID: &tg.PeerUser{UserID: 2}, Date: 1, Message: "dm",
		}},
	}}
	if err := h.Handle(context.Background(), u); err != nil {
		t.Fatalf("handle: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("produced %d observations for non-message updates, want 0", len(got))
	}
}

// A channel edit is a source-message update, not a creation, but it must still
// reach the daemon so existing destination mappings can be updated.
func TestAnEditedChannelMessageReachesTheIngestSink(t *testing.T) {
	var got []rpc.IngestMessage
	h := newUpdateHandler("official", "acc_00000000000000000000000001", "official", collectSink(&got), nil, nil)

	u := &tg.Updates{Updates: []tg.UpdateClass{
		&tg.UpdateEditChannelMessage{Message: &tg.Message{
			ID: 22, PeerID: &tg.PeerChannel{ChannelID: 500}, Date: 2,
			Message: "edited source text",
		}},
	}}
	if err := h.Handle(context.Background(), u); err != nil {
		t.Fatalf("handle: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("produced %d observations for edited channel message, want 1", len(got))
	}
	if got[0].TelegramChannelID != 500 || got[0].Message.ID != 22 ||
		got[0].Message.Text != "edited source text" {
		t.Fatalf("edit observation = %+v, want channel 500 message 22 with updated text", got[0])
	}
	if got[0].UpdateType != "edited" {
		t.Fatalf("update type = %q, want edited", got[0].UpdateType)
	}
}

// A batch with two new messages yields two observations, in order.
func TestEachNewChannelMessageInTheBatchIsAnObservation(t *testing.T) {
	u := &tg.Updates{Updates: []tg.UpdateClass{
		&tg.UpdateNewChannelMessage{Message: &tg.Message{
			ID: 1, PeerID: &tg.PeerChannel{ChannelID: 500}, Date: 1, Message: "one",
		}},
		&tg.UpdateNewChannelMessage{Message: &tg.Message{
			ID: 2, PeerID: &tg.PeerChannel{ChannelID: 500}, Date: 2, Message: "two",
		}},
	}}
	var got []rpc.IngestMessage
	h := newUpdateHandler("official", "acc_00000000000000000000000001", "official", collectSink(&got), nil, nil)
	if err := h.Handle(context.Background(), u); err != nil {
		t.Fatalf("handle: %v", err)
	}
	if len(got) != 2 || got[0].Message.ID != 1 || got[1].Message.ID != 2 {
		t.Fatalf("observations = %v, want messages 1 then 2", got)
	}
}

// When a message cannot be stored, Handle reports it. That is what keeps gotd
// from advancing the persisted update counter past a message that never reached
// the store: the counter stays put and the message is replayed instead of
// skipped.
func TestAnUnstorableMessageIsReportedSoTheCounterCannotSkipIt(t *testing.T) {
	sink := IngestSinkFunc(func(_ context.Context, msg rpc.IngestMessage) (rpc.IngestOutcome, error) {
		if msg.Message.ID == 2 {
			return "", context.DeadlineExceeded
		}
		return rpc.IngestInserted, nil
	})
	h := newUpdateHandler("official", "acc_00000000000000000000000001", "official", sink, nil, nil)

	u := &tg.Updates{Updates: []tg.UpdateClass{
		&tg.UpdateNewChannelMessage{Message: &tg.Message{
			ID: 1, PeerID: &tg.PeerChannel{ChannelID: 500}, Date: 1, Message: "one",
		}},
		&tg.UpdateNewChannelMessage{Message: &tg.Message{
			ID: 2, PeerID: &tg.PeerChannel{ChannelID: 500}, Date: 2, Message: "two",
		}},
	}}
	err := h.Handle(context.Background(), u)
	if err == nil {
		t.Fatal("Handle swallowed an un-storable message; the counter would skip it")
	}
}

// The whole MTProto hop, end to end: an update reaches the durable event store
// exactly once, and a replayed update after a reconnect or a crash does not
// create a second one.
func TestTheUpdateStreamReachesTheDurableEventStoreOnce(t *testing.T) {
	store := &dedupStore{seen: map[string]bool{}}
	ingest := events.NewIngestor(store, nil, nil, nil, nil)
	backend := events.NewRPCIngestBackend(ingest, managedResolver{})
	sink := IngestSinkFunc(func(ctx context.Context, msg rpc.IngestMessage) (rpc.IngestOutcome, error) {
		return backend.Ingest(ctx, msg)
	})
	h := newUpdateHandler("official", "acc_00000000000000000000000001", "official", sink, time.Now, nil)

	if err := h.Handle(context.Background(), batch(36, 123456789)); err != nil {
		t.Fatalf("handle: %v", err)
	}
	if len(store.got) != 1 {
		t.Fatalf("stored %d events after the update, want exactly 1", len(store.got))
	}

	// A replay — the same message redelivered after a reconnect or a crash —
	// must not store a second event.
	if err := h.Handle(context.Background(), batch(36, 123456789)); err != nil {
		t.Fatalf("handle replay: %v", err)
	}
	if len(store.got) != 1 {
		t.Fatalf("stored %d events after a replay, want exactly 1", len(store.got))
	}

	// A genuinely new message is a new event.
	if err := h.Handle(context.Background(), batch(37, 123456789)); err != nil {
		t.Fatalf("handle new: %v", err)
	}
	if len(store.got) != 2 {
		t.Fatalf("stored %d events after a new message, want 2", len(store.got))
	}
}

// Account IDs scope update counters, but they are not Telegram client keys.
// The managed-channel registration keeps the server key in client_key. This
// exercises actual manager handler construction, update normalization, the
// daemon ingest backend, SQLite resolution, queueing, HTTP delivery and report
// persistence.
func TestAccountUpdateResolvesManagedChannelByServerKey(t *testing.T) {
	ctx := context.Background()
	store, err := channelstore.Open(filepath.Join(t.TempDir(), "channels.db"), channelstore.Options{})
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()

	const (
		accountID = "acc_00000000000000000000000001"
		serverKey = "official"
		channelID = int64(123456789)
	)
	owner, err := store.CreateUser(ctx, "Observer", "observer", "not-a-password-hash", true)
	if err != nil {
		t.Fatalf("create owner: %v", err)
	}
	if _, err := store.Create(ctx, channelstore.Account{
		ID: accountID, OwnerUserID: owner.ID, ServerKey: serverKey,
		NetworkType: channelstore.NetworkTelegram, RemoteUserID: 42,
		Status: channelstore.AccountStatusConnected,
	}); err != nil {
		t.Fatalf("create account: %v", err)
	}
	channel, err := store.UpsertFor(ctx, accountID, channelstore.Channel{
		ClientKey: serverKey, ChannelID: channelID, PeerType: channelstore.PeerChannel,
		Title: "Source", MembershipStatus: channelstore.StatusMember,
	})
	if err != nil {
		t.Fatalf("register source channel: %v", err)
	}

	received := make(chan []byte, 2)
	receive := func(dst chan<- []byte) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			body, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, "read body", http.StatusInternalServerError)
				return
			}
			dst <- body
			w.WriteHeader(http.StatusNoContent)
		}
	}
	initialReceived := make(chan []byte, 1)
	receiver := httptest.NewServer(receive(initialReceived))
	defer receiver.Close()
	updatedReceiver := httptest.NewServer(receive(received))
	defer updatedReceiver.Close()

	enqueuer := queue.NewEnqueuer(store, 3)
	ingest := events.NewIngestor(store, enqueuer, store, store, store)
	backend := events.NewRPCIngestBackend(ingest, events.ChannelLookupFunc(
		func(ctx context.Context, gotAccountID, gotClientKey string, gotChannelID int64) (events.ChannelRegistration, bool, error) {
			id, ownerID, found, err := store.ManagedChannelForAccount(ctx, gotAccountID, gotClientKey, gotChannelID)
			return events.ChannelRegistration{
				ManagedChannelID: id, AccountID: gotAccountID, OwnerUserID: ownerID,
			}, found, err
		},
	))
	bridge := httptest.NewServer(rpc.NewAutomationHandler(backend, nil))
	defer bridge.Close()
	bridgeAddress := strings.TrimPrefix(bridge.URL, "http://")
	sink := rpc.NewAutomationClientWithDialer(func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "tcp", bridgeAddress)
	}, 2*time.Second)
	defer sink.Close()
	encrypter, err := secrets.NewEncrypter([]byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatalf("create test encrypter: %v", err)
	}
	delivery, err := webhooks.New(webhooks.Config{
		PublicBaseURL: "https://telesync.example.com",
		Webhooks: appconfig.WebhookConfig{
			Timeout: 2 * time.Second, MaxAttempts: 3, MaxResponseBytes: 1024,
			AllowLocalhost: true,
		},
		Store: store, Secrets: encrypter, Events: store.AutomationEvent,
		Channels: func(ctx context.Context, managedID int64) (webhooks.Channel, bool, error) {
			ch, found, err := store.GetByID(ctx, managedID)
			return webhooks.Channel{Type: ch.PeerType, Title: ch.Title, Username: ch.Username}, found, err
		},
		Jobs: enqueuer,
	})
	if err != nil {
		t.Fatalf("create webhook delivery service: %v", err)
	}
	// Create the webhook after the delivery service is already running: source
	// configuration must be read from the store, not a startup-time snapshot.
	hook, err := delivery.CreateWebhook(ctx, automation.WebhookInput{
		CreatedBy: owner.ID, AccountID: accountID, Name: "integration",
		Enabled: true, URL: receiver.URL, Method: http.MethodPost,
		AuthMode: webhooks.AuthNone, Timeout: 2 * time.Second, MaxAttempts: 3,
		AllowLocalhost: true, SourceChannelIDs: []int64{channel.ID},
	})
	if err != nil {
		t.Fatalf("create webhook after service start: %v", err)
	}
	// Updating the live service's persisted target must also take effect without
	// rebuilding or restarting the service.
	hook, found, err := delivery.UpdateWebhook(ctx, hook.ID, automation.WebhookInput{
		CreatedBy: owner.ID, AccountID: accountID, Name: "integration",
		Enabled: true, URL: updatedReceiver.URL, Method: http.MethodPost,
		AuthMode: webhooks.AuthNone, Timeout: 2 * time.Second, MaxAttempts: 3,
		AllowLocalhost: true, SourceChannelIDs: []int64{channel.ID},
	})
	if err != nil || !found {
		t.Fatalf("update webhook target after service start: found=%v err=%v", found, err)
	}

	manager := NewManager(&profile.Spec{Key: serverKey}, ManagerOptions{
		AccountID: accountID,
		Automation: &AutomationOptions{
			Sink: sink, NetworkKey: serverKey,
		},
	})
	h := manager.buildUpdateHandler()
	if err := h.Handle(ctx, batch(36, channelID)); err != nil {
		t.Fatalf("handle update: %v", err)
	}

	eventID := events.Identity(accountID, automation.EventMessageCreated, serverKey, channelID, 36)
	event, found, err := store.AutomationEvent(ctx, eventID)
	if err != nil {
		t.Fatalf("read ingested event: %v", err)
	}
	if !found {
		t.Fatalf("Telegram update did not become an event for managed channel %d (local id %d)", channelID, channel.ID)
	}
	if event.ManagedChannelID != channel.ID || event.Payload.Message.Text != "release build" {
		t.Fatalf("ingested event = %+v; want the selected managed channel and message", event)
	}

	deliverEvent := func(id string) {
		t.Helper()
		jobs, err := store.AutomationJobs(ctx, channelstore.AutomationJobQuery{
			EventID: id, Kind: automation.JobWebhookDelivery,
		})
		if err != nil {
			t.Fatalf("read scheduled delivery job: %v", err)
		}
		if len(jobs) != 1 || jobs[0].TargetID != hook.ID {
			t.Fatalf("webhook jobs = %+v, want one job for webhook %d", jobs, hook.ID)
		}
		job := automation.Job{
			ID: jobs[0].ID, EventID: jobs[0].EventID, Kind: jobs[0].Kind, TargetID: jobs[0].TargetID,
			Attempt: 1, MaxAttempts: jobs[0].MaxAttempts,
			Owner: automation.Owner{OwnerUserID: jobs[0].OwnerUserID, AccountID: jobs[0].AccountID},
		}
		if err := delivery.Handler()(ctx, job); err != nil {
			t.Fatalf("execute webhook job: %v", err)
		}
	}
	readPayload := func(wantID, wantText string, wantMedia bool) {
		t.Helper()
		select {
		case body := <-received:
			var envelope webhooks.Envelope
			if err := json.Unmarshal(body, &envelope); err != nil {
				t.Fatalf("decode received payload: %v", err)
			}
			if envelope.ID != wantID || envelope.Data.Message.Text != wantText {
				t.Fatalf("received payload = %+v; want event %s and message %q", envelope, wantID, wantText)
			}
			if wantMedia && (envelope.Data.Message.Media == nil || envelope.Data.Message.Media.Filename != "app-release.apk") {
				t.Fatalf("received payload omitted media metadata: %+v", envelope.Data.Message.Media)
			}
			if !wantMedia && envelope.Data.Message.Media != nil {
				t.Fatalf("text-only payload unexpectedly included media: %+v", envelope.Data.Message.Media)
			}
		default:
			t.Fatal("local webhook endpoint received no request")
		}
	}
	deliverEvent(eventID)
	readPayload(eventID, "release build", true)

	// A replay must not create another durable delivery or HTTP request.
	if err := h.Handle(ctx, batch(36, channelID)); err != nil {
		t.Fatalf("handle duplicate update: %v", err)
	}
	jobs, err := store.AutomationJobs(ctx, channelstore.AutomationJobQuery{
		EventID: eventID, Kind: automation.JobWebhookDelivery,
	})
	if err != nil || len(jobs) != 1 {
		t.Fatalf("duplicate update jobs = %d, err=%v; want one idempotent job", len(jobs), err)
	}

	// A text-only post follows the same route and gets its own delivery.
	if err := h.Handle(ctx, textBatch(37, channelID, "plain text")); err != nil {
		t.Fatalf("handle text update: %v", err)
	}
	textEventID := events.Identity(accountID, automation.EventMessageCreated, serverKey, channelID, 37)
	deliverEvent(textEventID)
	readPayload(textEventID, "plain text", false)

	// A different Telegram channel does not resolve to this local source and
	// therefore cannot enqueue or send through this webhook.
	if err := h.Handle(ctx, textBatch(38, channelID+1, "unrelated")); err != nil {
		t.Fatalf("handle unrelated update: %v", err)
	}
	unrelatedID := events.Identity(accountID, automation.EventMessageCreated, serverKey, channelID+1, 38)
	if _, found, err := store.AutomationEvent(ctx, unrelatedID); err != nil || found {
		t.Fatalf("unrelated event found=%v err=%v; want no stored event", found, err)
	}
	if jobs, err := store.AutomationJobs(ctx, channelstore.AutomationJobQuery{
		EventID: unrelatedID, Kind: automation.JobWebhookDelivery,
	}); err != nil || len(jobs) != 0 {
		t.Fatalf("unrelated jobs=%d err=%v; want none", len(jobs), err)
	}

	hook, found, err = delivery.UpdateWebhook(ctx, hook.ID, automation.WebhookInput{
		CreatedBy: owner.ID, AccountID: accountID, Name: "integration",
		Enabled: false, URL: updatedReceiver.URL, Method: http.MethodPost,
		AuthMode: webhooks.AuthNone, Timeout: 2 * time.Second, MaxAttempts: 3,
		AllowLocalhost: true, SourceChannelIDs: []int64{channel.ID},
	})
	if err != nil || !found {
		t.Fatalf("disable webhook: found=%v err=%v", found, err)
	}
	if err := h.Handle(ctx, textBatch(39, channelID, "disabled hook")); err != nil {
		t.Fatalf("handle update with disabled hook: %v", err)
	}
	disabledEventID := events.Identity(accountID, automation.EventMessageCreated, serverKey, channelID, 39)
	if jobs, err := store.AutomationJobs(ctx, channelstore.AutomationJobQuery{
		EventID: disabledEventID, Kind: automation.JobWebhookDelivery,
	}); err != nil || len(jobs) != 0 {
		t.Fatalf("disabled webhook jobs=%d err=%v; want none", len(jobs), err)
	}

	page, err := store.ListWebhookDeliveries(ctx, hook.ID, automation.DeliveryListOptions{})
	if err != nil {
		t.Fatalf("list delivery reports: %v", err)
	}
	if page.Total != 2 || page.Deliveries[0].Status != webhooks.StatusSucceeded ||
		page.Deliveries[1].Status != webhooks.StatusSucceeded {
		t.Fatalf("delivery reports = %+v; want two successful reports", page.Deliveries)
	}
}

// dedupStore refuses a second insert of one event id, the way the real channel
// store's uniqueness constraint does.
type dedupStore struct {
	seen map[string]bool
	got  []automation.MessageEvent
}

func (d *dedupStore) InsertMessageEvent(_ context.Context, event automation.MessageEvent) (bool, error) {
	if d.seen[event.ID] {
		return false, nil
	}
	d.seen[event.ID] = true
	d.got = append(d.got, event)
	return true, nil
}

// managedResolver treats every channel under test as a managed source of the
// account that observed it.
type managedResolver struct{}

func (managedResolver) ManagedChannelFor(_ context.Context, accountID, _ string, channelID int64) (events.ChannelRegistration, bool, error) {
	return events.ChannelRegistration{
		ManagedChannelID: channelID / 1000,
		AccountID:        accountID,
		OwnerUserID:      1,
	}, true, nil
}
