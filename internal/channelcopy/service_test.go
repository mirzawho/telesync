package channelcopy_test

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mirza/telesync/internal/accountid"
	"github.com/mirza/telesync/internal/automation"
	"github.com/mirza/telesync/internal/automation/publishing"
	"github.com/mirza/telesync/internal/channelcopy"
	"github.com/mirza/telesync/internal/channelstore"
	"github.com/mirza/telesync/internal/editing"
	"github.com/mirza/telesync/internal/rpc"
)

type copyWorker struct {
	pages       map[int]rpc.MessagePage
	cursorPages map[int]rpc.MessagePage
	snapshot    rpc.MessagePage
	reads       []int
	beforeReads []int
}

func (w *copyWorker) Messages(_ context.Context, channelID int64, page, _ int) (rpc.MessagePage, error) {
	if channelID != 101 {
		return rpc.MessagePage{}, errors.New("history read used the wrong source channel")
	}
	w.reads = append(w.reads, page)
	if page == 1 && len(w.reads) == 1 && w.snapshot.Messages != nil {
		return w.snapshot, nil
	}
	return w.pages[page], nil
}

func (w *copyWorker) MessagesBefore(_ context.Context, channelID int64, beforeID int, limit int) (rpc.MessagePage, error) {
	if channelID != 101 {
		return rpc.MessagePage{}, errors.New("history read used the wrong source channel")
	}
	w.beforeReads = append(w.beforeReads, beforeID)
	if w.cursorPages != nil {
		return w.cursorPages[beforeID], nil
	}
	if len(w.beforeReads) == 1 && w.snapshot.Messages != nil {
		return w.snapshot, nil
	}
	if beforeID == 0 {
		return w.pages[1], nil
	}
	return w.pages[len(w.beforeReads)-1], nil
}

func (w *copyWorker) Message(context.Context, int64, int) (rpc.MessagePage, error) {
	return rpc.MessagePage{}, nil
}

func (w *copyWorker) Media(context.Context, int64, int, int, rpc.MediaSlice) (rpc.MediaStream, error) {
	return rpc.MediaStream{}, nil
}

func (w *copyWorker) Channel(context.Context, rpc.ChannelRef) (rpc.ChannelResult, error) {
	return rpc.ChannelResult{}, nil
}

func (w *copyWorker) SendMessage(context.Context, rpc.SendRequest) (rpc.SendResult, error) {
	return rpc.SendResult{}, nil
}

type copyWorkers map[string]*copyWorker

func (r copyWorkers) Worker(accountID string) (channelcopy.Worker, bool) {
	w, ok := r[accountID]
	return w, ok
}

type copyPublisher struct {
	requests []publishing.Request
	traceIDs []string
	err      error
	errors   map[int]error
}

func (p *copyPublisher) PublishTelegram(ctx context.Context, _ publishing.Actor, _ string,
	req publishing.Request) (publishing.TelegramResult, error) {
	p.requests = append(p.requests, req)
	p.traceIDs = append(p.traceIDs, rpc.PublishingTraceID(ctx))
	if err := p.errors[req.Source.MessageID]; err != nil {
		return publishing.TelegramResult{}, err
	}
	if p.err != nil {
		return publishing.TelegramResult{}, p.err
	}
	if len(req.Source.MessageIDs) > 0 {
		messages := make([]rpc.Message, len(req.Source.MessageIDs))
		for i, id := range req.Source.MessageIDs {
			messages[i] = rpc.Message{ID: id + 1000}
		}
		return publishing.TelegramResult{Messages: messages, GroupedID: "destination-album"}, nil
	}
	return publishing.TelegramResult{Message: &rpc.Message{ID: req.Source.MessageID + 1000}}, nil
}

type copyEnqueuer struct {
	ids []string
}

func (e *copyEnqueuer) EnqueueChannelCopy(_ context.Context, id string, _ int, _ int64, _ automation.Owner) error {
	e.ids = append(e.ids, id)
	return nil
}

type copyEditAcceptor struct {
	actors []publishing.Actor
	inputs []editing.AcceptInput
	err    error
}

func (a *copyEditAcceptor) Accept(_ context.Context, actor publishing.Actor, in editing.AcceptInput) (editing.Accepted, error) {
	a.actors = append(a.actors, actor)
	a.inputs = append(a.inputs, in)
	return editing.Accepted{}, a.err
}

type copyFixture struct {
	store           *channelstore.Store
	owner           channelstore.User
	sourceAccount   channelstore.Account
	destination     channelstore.Account
	sourceChannel   channelstore.Channel
	destinationChan channelstore.Channel
	worker          *copyWorker
	publisher       *copyPublisher
	enqueuer        *copyEnqueuer
	service         *channelcopy.Service
}

func newCopyFixture(t *testing.T, pages map[int]rpc.MessagePage) copyFixture {
	t.Helper()
	store, err := channelstore.Open(filepath.Join(t.TempDir(), "state.db"), channelstore.Options{})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	ctx := context.Background()
	owner, err := store.CreateUser(ctx, "Copy Owner", "copy-owner", "encoded-hash", true)
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if err := store.GrantGlobal(ctx, owner.ID, channelstore.PermissionChannelsView, channelstore.PermissionContentPublish); err != nil {
		t.Fatalf("GrantGlobal: %v", err)
	}
	newAccount := func(remoteUserID int64) channelstore.Account {
		t.Helper()
		id, err := accountid.New()
		if err != nil {
			t.Fatal(err)
		}
		account, err := store.Create(ctx, channelstore.Account{
			ID: id, OwnerUserID: owner.ID, ServerKey: "official",
			NetworkType: channelstore.NetworkTelegram, RemoteUserID: remoteUserID,
			Status: channelstore.AccountStatusConnected,
		})
		if err != nil {
			t.Fatalf("Create account: %v", err)
		}
		return account
	}
	sourceAccount := newAccount(501)
	destinationAccount := newAccount(902)
	sourceChannel, err := store.RegisterForAccount(ctx, channelstore.Channel{
		AccountID: sourceAccount.ID, ClientKey: "official", ChannelID: 101,
		PeerType: channelstore.PeerChannel, MembershipStatus: channelstore.StatusMember,
	}, channelstore.WithOwner(owner.ID))
	if err != nil {
		t.Fatalf("Register source: %v", err)
	}
	destinationChannel, err := store.RegisterForAccount(ctx, channelstore.Channel{
		AccountID: destinationAccount.ID, ClientKey: "official", ChannelID: 202,
		PeerType: channelstore.PeerChannel, MembershipStatus: channelstore.StatusMember,
	}, channelstore.WithOwner(owner.ID))
	if err != nil {
		t.Fatalf("Register destination: %v", err)
	}
	worker := &copyWorker{pages: pages}
	publisher := &copyPublisher{}
	enqueuer := &copyEnqueuer{}
	service := channelcopy.New(channelcopy.Config{
		Store: store, Workers: copyWorkers{sourceAccount.ID: worker},
		Publisher: publisher, Authorizers: store, Enqueuer: enqueuer,
		Now: func() time.Time { return time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC) },
	})
	return copyFixture{
		store: store, owner: owner, sourceAccount: sourceAccount, destination: destinationAccount,
		sourceChannel: sourceChannel, destinationChan: destinationChannel,
		worker: worker, publisher: publisher, enqueuer: enqueuer, service: service,
	}
}

func message(id int, groupedID string) rpc.Message {
	return rpc.Message{
		ID: id, Date: time.Date(2026, 11, 26, 10, 0, 0, 0, time.UTC),
		Text: "message-" + string(rune('0'+id%10)), GroupedID: groupedID,
	}
}

func TestCopyExecutionPersistsAscendingMappingsAndPreservesAlbumOrder(t *testing.T) {
	pages := map[int]rpc.MessagePage{
		1: {Messages: []rpc.Message{message(12, ""), message(11, "")}, Page: rpc.PageInfo{Page: 1, HasMore: true}},
		2: {Messages: []rpc.Message{message(10, ""), message(9, "")}, Page: rpc.PageInfo{Page: 2, HasMore: true}},
	}
	f := newCopyFixture(t, pages)
	ctx := context.Background()
	end := 12
	op, created, err := f.service.Accept(ctx, channelcopy.AcceptInput{
		UserID: f.owner.ID, SourceAccountID: f.sourceAccount.ID,
		SourceLocalChannelID: f.sourceChannel.ID, SourceChannelID: f.sourceChannel.ChannelID,
		DestinationAccountID: f.destination.ID, DestinationLocalChannelID: f.destinationChan.ID,
		DestinationChannelID: f.destinationChan.ChannelID,
		Range:                channelcopy.Range{Kind: channelcopy.RangeMessageIDs, StartID: 10, EndID: &end},
		SourceWorker:         f.worker,
	})
	if err != nil || !created {
		t.Fatalf("Accept = created %v, err %v", created, err)
	}
	if op.SnapshotMaxMessageID != 12 || len(f.enqueuer.ids) != 1 {
		t.Fatalf("accepted snapshot/queue = %d / %v", op.SnapshotMaxMessageID, f.enqueuer.ids)
	}

	err = f.service.Execute(ctx, automation.Job{
		EventID: op.PublicID + "#run-1", Kind: automation.JobTelegramChannelCopy,
		TargetID: f.destinationChan.ChannelID,
		Owner:    automation.Owner{OwnerUserID: f.owner.ID, AccountID: f.destination.ID},
	})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	saved, found, err := f.store.ChannelCopyOperation(ctx, op.PublicID)
	if err != nil || !found {
		t.Fatalf("ChannelCopyOperation: found=%v err=%v", found, err)
	}
	if saved.Status != channelstore.ChannelCopyCompleted || saved.TotalItems != 3 || saved.CompletedItems != 3 {
		t.Fatalf("completed operation = %#v", saved)
	}
	items, err := f.store.ChannelCopyItems(ctx, op.ID)
	if err != nil {
		t.Fatalf("ChannelCopyItems: %v", err)
	}
	if len(items) != 3 {
		t.Fatalf("items = %#v, want 3", items)
	}
	for i, sourceID := range []int{10, 11, 12} {
		if items[i].SourceMessageID != sourceID || items[i].DestinationMessageID != sourceID+1000 {
			t.Errorf("mapping[%d] = source %d -> destination %d", i, items[i].SourceMessageID, items[i].DestinationMessageID)
		}
	}
	if len(f.publisher.requests) != 3 {
		t.Fatalf("publish requests = %d, want one per source message", len(f.publisher.requests))
	}
	for i, sourceID := range []int{10, 11, 12} {
		req := f.publisher.requests[i]
		if req.Source.MessageID != sourceID || req.Destination.AccountID != f.destination.ID ||
			req.Destination.ChannelID != "202" || req.Content.Text == "" ||
			req.RandomID != items[i].RandomID {
			t.Errorf("request[%d] = %#v", i, req)
		}
	}

	edits := &copyEditAcceptor{}
	f.service.SetEditAcceptor(edits)
	event := automation.MessageEvent{
		ID: "edit-revision-1", AccountID: f.sourceAccount.ID,
		TelegramChannelID: f.sourceChannel.ChannelID, MessageID: 11,
		Payload: automation.MessagePayload{Message: rpc.Message{
			ID: 11, Text: "revised caption", Entities: []rpc.Entity{{Type: "bold", Offset: 0, Length: 7}},
			Media: &rpc.Media{Type: "photo"},
		}},
	}
	if err := f.service.PropagateSourceEdit(ctx, event); err != nil {
		t.Fatalf("PropagateSourceEdit: %v", err)
	}
	if len(edits.inputs) != 1 {
		t.Fatalf("edit accept calls = %d, want 1", len(edits.inputs))
	}
	edit := edits.inputs[0]
	if edits.actors[0].UserID != f.owner.ID || edits.actors[0].AccountID != f.destination.ID ||
		edit.ClientKey != f.destination.ID || edit.DestinationChannelID != f.destinationChan.ChannelID ||
		edit.TargetMessageID != 1011 || !edit.KeepMedia || edit.Request.Text != "revised caption" ||
		len(edit.Request.Entities) != 1 || edit.IdempotencyKey == "" {
		t.Fatalf("propagated edit actor/input = %+v / %+v", edits.actors[0], edit)
	}
}

func TestCopyUsesAcceptanceHighWaterWhenNewerMessagesAppearBeforeDiscovery(t *testing.T) {
	pages := map[int]rpc.MessagePage{
		1: {Messages: []rpc.Message{message(13, ""), message(12, ""), message(11, "")}, Page: rpc.PageInfo{Page: 1, HasMore: true}},
		2: {Messages: []rpc.Message{message(10, ""), message(9, "")}, Page: rpc.PageInfo{Page: 2, HasMore: true}},
	}
	f := newCopyFixture(t, pages)
	f.worker.snapshot = rpc.MessagePage{
		Messages: []rpc.Message{message(12, ""), message(11, "")},
		Page:     rpc.PageInfo{Page: 1, HasMore: true},
	}
	op, _, err := f.service.Accept(context.Background(), channelcopy.AcceptInput{
		UserID: f.owner.ID, SourceAccountID: f.sourceAccount.ID,
		SourceLocalChannelID: f.sourceChannel.ID, SourceChannelID: f.sourceChannel.ChannelID,
		DestinationAccountID: f.destination.ID, DestinationLocalChannelID: f.destinationChan.ID,
		DestinationChannelID: f.destinationChan.ChannelID,
		Range:                channelcopy.Range{Kind: channelcopy.RangeMessageIDs, StartID: 10},
		SourceWorker:         f.worker,
	})
	if err != nil {
		t.Fatalf("Accept: %v", err)
	}
	if op.SnapshotMaxMessageID != 12 {
		t.Fatalf("snapshot max ID = %d, want 12", op.SnapshotMaxMessageID)
	}
	if err := f.service.Execute(context.Background(), automation.Job{
		EventID: op.PublicID + "#run-1", Kind: automation.JobTelegramChannelCopy,
		TargetID: f.destinationChan.ChannelID,
		Owner:    automation.Owner{OwnerUserID: f.owner.ID, AccountID: f.destination.ID},
	}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	items, err := f.store.ChannelCopyItems(context.Background(), op.ID)
	if err != nil {
		t.Fatalf("ChannelCopyItems: %v", err)
	}
	if len(items) != 3 || items[2].SourceMessageID != 12 {
		t.Fatalf("discovered messages include post-acceptance message: %#v", items)
	}
}

func TestCopyDiscoveryDoesNotCompleteAfterRepeatedHistoryPage(t *testing.T) {
	first := rpc.MessagePage{
		Messages: []rpc.Message{message(3, ""), message(2, "")},
		Page:     rpc.PageInfo{Page: 1, HasMore: true},
	}
	f := newCopyFixture(t, map[int]rpc.MessagePage{
		// A page-number request can repeat the newest page after the worker's
		// in-memory cursor has been reset. An empty response after that is not
		// proof that the history below the repeated page was exhausted.
		1: first,
		2: first,
		3: {Page: rpc.PageInfo{Page: 3, HasMore: false}},
	})
	op, _, err := f.service.Accept(context.Background(), channelcopy.AcceptInput{
		UserID: f.owner.ID, SourceAccountID: f.sourceAccount.ID,
		SourceLocalChannelID: f.sourceChannel.ID, SourceChannelID: f.sourceChannel.ChannelID,
		DestinationAccountID: f.destination.ID, DestinationLocalChannelID: f.destinationChan.ID,
		DestinationChannelID: f.destinationChan.ChannelID,
		Range:                channelcopy.Range{Kind: channelcopy.RangeMessageIDs, StartID: 1},
		SourceWorker:         f.worker,
	})
	if err != nil {
		t.Fatalf("Accept: %v", err)
	}

	err = f.service.Execute(context.Background(), automation.Job{
		EventID: op.PublicID + "#run-1", Kind: automation.JobTelegramChannelCopy,
		TargetID: f.destinationChan.ChannelID,
		Owner:    automation.Owner{OwnerUserID: f.owner.ID, AccountID: f.destination.ID},
	})
	saved, found, readErr := f.store.ChannelCopyOperation(context.Background(), op.PublicID)
	if readErr != nil || !found {
		t.Fatalf("ChannelCopyOperation: found=%v err=%v", found, readErr)
	}
	if saved.Status == channelstore.ChannelCopyCompleted {
		t.Fatalf("repeated page followed by an empty page was reported completed: total=%d copied=%d execute_err=%v",
			saved.TotalItems, saved.CompletedItems, err)
	}
}

func TestCopyDiscoveryUsesExplicitMessageIDCursorAcrossSparseHistory(t *testing.T) {
	f := newCopyFixture(t, map[int]rpc.MessagePage{
		1: {Messages: []rpc.Message{message(12, ""), message(10, "")}},
	})
	f.worker.cursorPages = map[int]rpc.MessagePage{
		0:  {Messages: []rpc.Message{message(12, ""), message(10, "")}, Page: rpc.PageInfo{HasMore: true}},
		10: {Messages: []rpc.Message{message(7, ""), message(3, "")}, Page: rpc.PageInfo{HasMore: true}},
		3:  {Page: rpc.PageInfo{HasMore: false}},
	}
	end := 12
	op, _, err := f.service.Accept(context.Background(), channelcopy.AcceptInput{
		UserID: f.owner.ID, SourceAccountID: f.sourceAccount.ID,
		SourceLocalChannelID: f.sourceChannel.ID, SourceChannelID: f.sourceChannel.ChannelID,
		DestinationAccountID: f.destination.ID, DestinationLocalChannelID: f.destinationChan.ID,
		DestinationChannelID: f.destinationChan.ChannelID,
		Range:                channelcopy.Range{Kind: channelcopy.RangeMessageIDs, StartID: 3, EndID: &end},
		SourceWorker:         f.worker,
	})
	if err != nil {
		t.Fatalf("Accept: %v", err)
	}
	err = f.service.Execute(context.Background(), automation.Job{
		EventID: op.PublicID + "#run-1", Kind: automation.JobTelegramChannelCopy,
		TargetID: f.destinationChan.ChannelID,
		Owner:    automation.Owner{OwnerUserID: f.owner.ID, AccountID: f.destination.ID},
	})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if len(f.worker.beforeReads) != 4 ||
		f.worker.beforeReads[0] != 0 || f.worker.beforeReads[1] != 0 ||
		f.worker.beforeReads[2] != 10 || f.worker.beforeReads[3] != 3 {
		t.Fatalf("explicit history cursors = %v, want [0 0 10 3] (snapshot, then discovery)", f.worker.beforeReads)
	}
	items, err := f.store.ChannelCopyItems(context.Background(), op.ID)
	if err != nil {
		t.Fatalf("ChannelCopyItems: %v", err)
	}
	if len(items) != 4 || items[0].SourceMessageID != 3 || items[1].SourceMessageID != 7 ||
		items[2].SourceMessageID != 10 || items[3].SourceMessageID != 12 {
		t.Fatalf("sparse history discovery = %#v", items)
	}
}

func TestCopyQueueStoreQueriesAndArchiveAreOwnerScoped(t *testing.T) {
	f := newCopyFixture(t, map[int]rpc.MessagePage{
		1: {Messages: []rpc.Message{message(12, "")}},
	})
	op, _, err := f.service.Accept(context.Background(), channelcopy.AcceptInput{
		UserID: f.owner.ID, SourceAccountID: f.sourceAccount.ID,
		SourceLocalChannelID: f.sourceChannel.ID, SourceChannelID: f.sourceChannel.ChannelID,
		DestinationAccountID: f.destination.ID, DestinationLocalChannelID: f.destinationChan.ID,
		DestinationChannelID: f.destinationChan.ChannelID,
		Range:                channelcopy.Range{Kind: channelcopy.RangeMessageIDs, StartID: 1},
		SourceWorker:         f.worker,
	})
	if err != nil {
		t.Fatalf("Accept: %v", err)
	}
	operations, total, err := f.store.ListChannelCopyOperations(context.Background(), f.owner.ID,
		channelstore.ChannelCopyListFilter{Limit: 10})
	if err != nil || total != 1 || len(operations) != 1 || operations[0].PublicID != op.PublicID {
		t.Fatalf("owner list = %#v total=%d err=%v", operations, total, err)
	}
	foreign, total, err := f.store.ListChannelCopyOperations(context.Background(), f.owner.ID+1,
		channelstore.ChannelCopyListFilter{Limit: 10})
	if err != nil || total != 0 || len(foreign) != 0 {
		t.Fatalf("foreign owner list = %#v total=%d err=%v", foreign, total, err)
	}
	summary, err := f.store.ChannelCopyOperationsSummary(context.Background(), f.owner.ID)
	if err != nil || summary.Total != 1 || summary.Pending != 1 {
		t.Fatalf("summary = %#v err=%v", summary, err)
	}
	items, itemTotal, err := f.store.ChannelCopyItemsPage(context.Background(), op.ID, "", 1, 0)
	if err != nil || itemTotal != 0 || len(items) != 0 {
		t.Fatalf("empty bounded item page = %#v total=%d err=%v", items, itemTotal, err)
	}
	canceled, found, err := f.service.Cancel(context.Background(), f.owner.ID, op.PublicID)
	if err != nil || !found || canceled.Status != channelstore.ChannelCopyCanceled {
		t.Fatalf("Cancel: %#v found=%v err=%v", canceled, found, err)
	}
	archived, found, err := f.service.Archive(context.Background(), f.owner.ID, op.PublicID)
	if err != nil || !found || archived.ArchivedAt == nil {
		t.Fatalf("Archive: %#v found=%v err=%v", archived, found, err)
	}
	operations, total, err = f.store.ListChannelCopyOperations(context.Background(), f.owner.ID,
		channelstore.ChannelCopyListFilter{Limit: 10})
	if err != nil || total != 0 || len(operations) != 0 {
		t.Fatalf("archived row remains in queue list = %#v total=%d err=%v", operations, total, err)
	}
}

func TestCopyRetryResetsConfirmedFailuresButPreservesUnknownDeliveries(t *testing.T) {
	f := newCopyFixture(t, map[int]rpc.MessagePage{
		1: {Messages: []rpc.Message{message(12, "")}},
	})
	op, _, err := f.service.Accept(context.Background(), channelcopy.AcceptInput{
		UserID: f.owner.ID, SourceAccountID: f.sourceAccount.ID,
		SourceLocalChannelID: f.sourceChannel.ID, SourceChannelID: f.sourceChannel.ChannelID,
		DestinationAccountID: f.destination.ID, DestinationLocalChannelID: f.destinationChan.ID,
		DestinationChannelID: f.destinationChan.ChannelID,
		Range:                channelcopy.Range{Kind: channelcopy.RangeMessageIDs, StartID: 1},
		SourceWorker:         f.worker,
	})
	if err != nil {
		t.Fatalf("Accept: %v", err)
	}
	if err := f.store.AddChannelCopyItems(context.Background(), op.ID, []channelstore.ChannelCopyItem{
		{SourceMessageID: 20, RandomID: 2000, SourcePayload: `{"id":20}`},
		{SourceMessageID: 21, RandomID: 2100, SourcePayload: `{"id":21}`},
	}); err != nil {
		t.Fatalf("AddChannelCopyItems: %v", err)
	}
	if err := f.store.MarkChannelCopyDiscoveryComplete(context.Background(), op.ID); err != nil {
		t.Fatalf("MarkChannelCopyDiscoveryComplete: %v", err)
	}
	if _, err := f.store.StartChannelCopyOperation(context.Background(), op.ID); err != nil {
		t.Fatalf("StartChannelCopyOperation: %v", err)
	}
	if err := f.store.SetChannelCopyItemOutcomes(context.Background(), op.ID, []channelstore.ChannelCopyItemOutcome{
		{SourceMessageID: 20, Status: channelstore.ChannelCopyItemFailed, ErrorCode: "send_failed"},
		{SourceMessageID: 21, Status: channelstore.ChannelCopyItemUnknown, ErrorCode: "publish_unknown"},
	}); err != nil {
		t.Fatalf("SetChannelCopyItemOutcomes: %v", err)
	}
	if err := f.store.SetChannelCopyOperationState(context.Background(), op.ID,
		channelstore.ChannelCopyPartialFailure, "copy_items_failed", "Some items failed.", nil); err != nil {
		t.Fatalf("SetChannelCopyOperationState: %v", err)
	}
	retried, found, err := f.service.RetryFailures(context.Background(), f.owner.ID, op.PublicID)
	if err != nil || !found || retried.Status != channelstore.ChannelCopyQueued ||
		retried.RunNumber != 2 || retried.FailedItems != 0 || retried.UnknownItems != 1 {
		t.Fatalf("RetryFailures = %#v found=%v err=%v", retried, found, err)
	}
	items, total, err := f.store.ChannelCopyItemsPage(context.Background(), op.ID, "", 10, 0)
	if err != nil || total != 2 || items[0].Status != channelstore.ChannelCopyItemPending ||
		items[1].Status != channelstore.ChannelCopyItemUnknown {
		t.Fatalf("retry outcomes = %#v total=%d err=%v", items, total, err)
	}
	if got := len(f.enqueuer.ids); got != 2 {
		t.Fatalf("enqueued retry runs = %d, want initial acceptance plus one retry", got)
	}
	if err := f.store.RestoreFailedChannelCopyRetry(context.Background(), op.ID, retried.RunNumber); err != nil {
		t.Fatalf("RestoreFailedChannelCopyRetry: %v", err)
	}
	restored, found, err := f.store.ChannelCopyOperation(context.Background(), op.PublicID)
	if err != nil || !found || restored.Status != channelstore.ChannelCopyPartialFailure ||
		restored.FailedItems != 1 || restored.UnknownItems != 1 {
		t.Fatalf("restored retry = %#v found=%v err=%v", restored, found, err)
	}
	items, total, err = f.store.ChannelCopyItemsPage(context.Background(), op.ID, "", 10, 0)
	if err != nil || total != 2 || items[0].Status != channelstore.ChannelCopyItemFailed ||
		items[1].Status != channelstore.ChannelCopyItemUnknown {
		t.Fatalf("restored item outcomes = %#v total=%d err=%v", items, total, err)
	}
}

func TestCopySendsAnAlbumAsOneOrderedNativeGroup(t *testing.T) {
	first := message(20, "album-1")
	first.Media = &rpc.Media{ID: "101:20", Type: "photo"}
	second := message(21, "album-1")
	second.Media = &rpc.Media{ID: "101:21", Type: "photo"}
	pages := map[int]rpc.MessagePage{
		1: {Messages: []rpc.Message{second, first}, Page: rpc.PageInfo{Page: 1}},
	}
	f := newCopyFixture(t, pages)
	op, _, err := f.service.Accept(context.Background(), channelcopy.AcceptInput{
		UserID: f.owner.ID, SourceAccountID: f.sourceAccount.ID,
		SourceLocalChannelID: f.sourceChannel.ID, SourceChannelID: f.sourceChannel.ChannelID,
		DestinationAccountID: f.destination.ID, DestinationLocalChannelID: f.destinationChan.ID,
		DestinationChannelID: f.destinationChan.ChannelID,
		Range:                channelcopy.Range{Kind: channelcopy.RangeMessageIDs, StartID: 20},
		SourceWorker:         f.worker,
	})
	if err != nil {
		t.Fatalf("Accept: %v", err)
	}
	if err := f.service.Execute(context.Background(), automation.Job{
		EventID: op.PublicID + "#run-1", Kind: automation.JobTelegramChannelCopy,
		TargetID: f.destinationChan.ChannelID,
		Owner:    automation.Owner{OwnerUserID: f.owner.ID, AccountID: f.destination.ID},
	}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if len(f.publisher.requests) != 1 {
		t.Fatalf("publisher requests = %d, want one native group", len(f.publisher.requests))
	}
	req := f.publisher.requests[0]
	if req.Source.MessageID != 20 || len(req.Source.MessageIDs) != 2 ||
		req.Source.MessageIDs[0] != 20 || req.Source.MessageIDs[1] != 21 {
		t.Fatalf("album source order = %#v", req.Source)
	}
	items, err := f.store.ChannelCopyItems(context.Background(), op.ID)
	if err != nil {
		t.Fatalf("ChannelCopyItems: %v", err)
	}
	if len(items) != 2 || items[0].DestinationMessageID != 1020 || items[1].DestinationMessageID != 1021 {
		t.Fatalf("album mappings = %#v", items)
	}
	if req.RandomID != items[0].RandomID || req.RandomIDs[20] != items[0].RandomID ||
		req.RandomIDs[21] != items[1].RandomID {
		t.Fatalf("album random ids = (%d, %v), want persisted ids from %#v", req.RandomID, req.RandomIDs, items)
	}
}

func TestCopyUnknownDeliveryIsTerminalAndNotAutomaticallyRetried(t *testing.T) {
	pages := map[int]rpc.MessagePage{
		1: {Messages: []rpc.Message{message(1, "")}, Page: rpc.PageInfo{Page: 1}},
	}
	f := newCopyFixture(t, pages)
	f.publisher.err = &publishing.Error{
		Status: 409, Code: publishing.CodePublishUnknown,
		Message: "delivery outcome is unknown",
	}
	op, _, err := f.service.Accept(context.Background(), channelcopy.AcceptInput{
		UserID: f.owner.ID, SourceAccountID: f.sourceAccount.ID,
		SourceLocalChannelID: f.sourceChannel.ID, SourceChannelID: f.sourceChannel.ChannelID,
		DestinationAccountID: f.destination.ID, DestinationLocalChannelID: f.destinationChan.ID,
		DestinationChannelID: f.destinationChan.ChannelID,
		Range:                channelcopy.Range{Kind: channelcopy.RangeMessageIDs, StartID: 1},
		SourceWorker:         f.worker,
	})
	if err != nil {
		t.Fatalf("Accept: %v", err)
	}
	job := automation.Job{
		EventID: op.PublicID + "#run-1", Kind: automation.JobTelegramChannelCopy,
		TargetID: f.destinationChan.ChannelID,
		Owner:    automation.Owner{OwnerUserID: f.owner.ID, AccountID: f.destination.ID},
	}
	if err := f.service.Execute(context.Background(), job); err != nil {
		t.Fatalf("Execute unknown: %v", err)
	}
	if err := f.service.Execute(context.Background(), job); err != nil {
		t.Fatalf("Execute replay: %v", err)
	}
	saved, found, err := f.store.ChannelCopyOperation(context.Background(), op.PublicID)
	if err != nil || !found {
		t.Fatalf("ChannelCopyOperation: found=%v err=%v", found, err)
	}
	if saved.Status != channelstore.ChannelCopyUnknown || saved.UnknownItems != 1 {
		t.Fatalf("unknown operation = %#v", saved)
	}
	if len(f.publisher.requests) != 1 {
		t.Fatalf("publisher called %d times after unknown result; want exactly once", len(f.publisher.requests))
	}
}

func TestCopyContinuesAfterUnknownOrFailedItem(t *testing.T) {
	tests := []struct {
		name        string
		itemError   error
		wantStatus  channelstore.ChannelCopyStatus
		wantFailed  int
		wantUnknown int
	}{
		{
			name: "unknown",
			itemError: &publishing.Error{
				Status: 409, Code: publishing.CodePublishUnknown,
				Message: "delivery outcome is unknown",
			},
			wantStatus:  channelstore.ChannelCopyUnknown,
			wantUnknown: 1,
		},
		{
			name: "confirmed failure",
			itemError: &publishing.Error{
				Status: 422, Code: publishing.CodePublishUnsupported,
				Message: "content cannot be sent",
			},
			wantStatus: channelstore.ChannelCopyPartialFailure,
			wantFailed: 1,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			photo := message(3, "")
			photo.Media = &rpc.Media{ID: "101:3", Type: "photo", MimeType: "image/jpeg"}
			document := message(2, "")
			document.Media = &rpc.Media{
				ID: "101:2", Type: "document", Filename: "report.pdf", MimeType: "application/pdf",
			}
			video := message(1, "")
			video.Media = &rpc.Media{ID: "101:1", Type: "video", MimeType: "video/mp4"}
			f := newCopyFixture(t, map[int]rpc.MessagePage{
				1: {Messages: []rpc.Message{photo, document, video}},
			})
			f.publisher.errors = map[int]error{2: tc.itemError}
			op, _, err := f.service.Accept(context.Background(), channelcopy.AcceptInput{
				UserID: f.owner.ID, SourceAccountID: f.sourceAccount.ID,
				SourceLocalChannelID: f.sourceChannel.ID, SourceChannelID: f.sourceChannel.ChannelID,
				DestinationAccountID: f.destination.ID, DestinationLocalChannelID: f.destinationChan.ID,
				DestinationChannelID: f.destinationChan.ChannelID,
				Range:                channelcopy.Range{Kind: channelcopy.RangeMessageIDs, StartID: 1},
				SourceWorker:         f.worker,
			})
			if err != nil {
				t.Fatalf("Accept: %v", err)
			}
			if err := f.service.Execute(context.Background(), automation.Job{
				EventID: op.PublicID + "#run-1", Kind: automation.JobTelegramChannelCopy,
				TargetID: f.destinationChan.ChannelID,
				Owner:    automation.Owner{OwnerUserID: f.owner.ID, AccountID: f.destination.ID},
			}); err != nil {
				t.Fatalf("Execute: %v", err)
			}

			saved, found, err := f.store.ChannelCopyOperation(context.Background(), op.PublicID)
			if err != nil || !found {
				t.Fatalf("ChannelCopyOperation: found=%v err=%v", found, err)
			}
			items, err := f.store.ChannelCopyItems(context.Background(), op.ID)
			if err != nil {
				t.Fatalf("ChannelCopyItems: %v", err)
			}
			if len(f.publisher.requests) != 3 {
				t.Fatalf("publisher calls = %d, want all 3 items attempted", len(f.publisher.requests))
			}
			for i, wantID := range []int{1, 2, 3} {
				if got := f.publisher.requests[i].Source.MessageID; got != wantID {
					t.Fatalf("request %d source ID = %d, want %d", i, got, wantID)
				}
			}
			if saved.Status != tc.wantStatus || saved.CompletedItems != 2 ||
				saved.FailedItems != tc.wantFailed || saved.UnknownItems != tc.wantUnknown {
				t.Fatalf("final operation = %#v; want status=%q completed=2 failed=%d unknown=%d",
					saved, tc.wantStatus, tc.wantFailed, tc.wantUnknown)
			}
			if len(items) != 3 || items[0].Status != channelstore.ChannelCopyItemSent ||
				items[1].Status != map[bool]channelstore.ChannelCopyItemStatus{
					true: channelstore.ChannelCopyItemUnknown, false: channelstore.ChannelCopyItemFailed,
				}[tc.wantUnknown > 0] ||
				items[2].Status != channelstore.ChannelCopyItemSent ||
				items[0].MessageType != "video" || items[1].MessageType != "document" ||
				items[2].MessageType != "photo" {
				t.Fatalf("item outcomes = %#v", items)
			}
		})
	}
}

func TestUnknownCopyItemExposesPersistedAttemptDiagnostics(t *testing.T) {
	document := message(3427, "caption")
	document.Media = &rpc.Media{
		ID: "101:3427", Type: "document", Filename: "report.pdf",
		MimeType: "application/pdf", Size: 4096,
	}
	f := newCopyFixture(t, map[int]rpc.MessagePage{
		1: {Messages: []rpc.Message{document}},
	})
	f.publisher.errors = map[int]error{
		3427: &publishing.Error{
			Status: 409, Code: publishing.CodePublishUnknown,
			Message: "The destination result is uncertain.",
		},
	}
	op, _, err := f.service.Accept(context.Background(), channelcopy.AcceptInput{
		UserID: f.owner.ID, SourceAccountID: f.sourceAccount.ID,
		SourceLocalChannelID: f.sourceChannel.ID, SourceChannelID: f.sourceChannel.ChannelID,
		DestinationAccountID: f.destination.ID, DestinationLocalChannelID: f.destinationChan.ID,
		DestinationChannelID: f.destinationChan.ChannelID,
		Range:                channelcopy.Range{Kind: channelcopy.RangeMessageIDs, StartID: 3427},
		SourceWorker:         f.worker,
	})
	if err != nil {
		t.Fatalf("Accept: %v", err)
	}
	if err := f.service.Execute(context.Background(), automation.Job{
		EventID: op.PublicID + "#run-1", Kind: automation.JobTelegramChannelCopy,
		TargetID: f.destinationChan.ChannelID,
		Owner:    automation.Owner{OwnerUserID: f.owner.ID, AccountID: f.destination.ID},
	}); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	items, _, found, err := f.service.Items(context.Background(), f.owner.ID, op.PublicID, "errors", 20, 0)
	if err != nil || !found || len(items) != 1 {
		t.Fatalf("Items = %#v, found=%v err=%v", items, found, err)
	}
	payload, err := json.Marshal(items[0])
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		Diagnostics map[string]any `json:"diagnostics"`
	}
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Diagnostics == nil {
		t.Fatalf("unknown copy item has no persisted attempt diagnostics: %s", payload)
	}
	if traceID, _ := decoded.Diagnostics["trace_id"].(string); traceID == "" {
		t.Fatalf("diagnostics have no attempt trace_id: %s", payload)
	}
	if outcome, _ := decoded.Diagnostics["delivery_outcome"].(string); outcome != "unknown" {
		t.Fatalf("delivery_outcome = %q, want unknown; diagnostics=%s", outcome, payload)
	}
	if strings.Contains(string(payload), "report.pdf") {
		t.Fatalf("diagnostics exposed the private document filename: %s", payload)
	}
	history, found, err := f.service.AttemptDiagnostics(context.Background(), f.owner.ID, op.PublicID, 3427, 20)
	if err != nil || !found || len(history) != 1 {
		t.Fatalf("AttemptDiagnostics = %#v, found=%v err=%v", history, found, err)
	}
	if history[0].TraceID != decoded.Diagnostics["trace_id"] {
		t.Fatalf("history trace_id = %q, item trace_id = %v", history[0].TraceID, decoded.Diagnostics["trace_id"])
	}
	if len(f.publisher.traceIDs) != 1 || f.publisher.traceIDs[0] != history[0].TraceID {
		t.Fatalf("publisher trace IDs = %v, want persisted %q", f.publisher.traceIDs, history[0].TraceID)
	}
}

func TestCopyCanResumePendingItemsFromAnUnknownOperationWithoutResending(t *testing.T) {
	f := newCopyFixture(t, map[int]rpc.MessagePage{})
	op, _, err := f.service.Accept(context.Background(), channelcopy.AcceptInput{
		UserID: f.owner.ID, SourceAccountID: f.sourceAccount.ID,
		SourceLocalChannelID: f.sourceChannel.ID, SourceChannelID: f.sourceChannel.ChannelID,
		DestinationAccountID: f.destination.ID, DestinationLocalChannelID: f.destinationChan.ID,
		DestinationChannelID: f.destinationChan.ChannelID,
		Range:                channelcopy.Range{Kind: channelcopy.RangeMessageIDs, StartID: 1},
		SourceWorker:         f.worker,
	})
	if err != nil {
		t.Fatalf("Accept: %v", err)
	}
	ctx := context.Background()
	items := make([]channelstore.ChannelCopyItem, 0, 3)
	for _, id := range []int{20, 21, 22} {
		payload, err := json.Marshal(message(id, ""))
		if err != nil {
			t.Fatal(err)
		}
		items = append(items, channelstore.ChannelCopyItem{
			SourceMessageID: id, RandomID: int64(id * 100), SourcePayload: string(payload),
		})
	}
	if err := f.store.AddChannelCopyItems(ctx, op.ID, items); err != nil {
		t.Fatalf("AddChannelCopyItems: %v", err)
	}
	if err := f.store.MarkChannelCopyDiscoveryComplete(ctx, op.ID); err != nil {
		t.Fatalf("MarkChannelCopyDiscoveryComplete: %v", err)
	}
	if _, err := f.store.StartChannelCopyOperation(ctx, op.ID); err != nil {
		t.Fatalf("StartChannelCopyOperation: %v", err)
	}
	if err := f.store.SetChannelCopyItemOutcomes(ctx, op.ID, []channelstore.ChannelCopyItemOutcome{
		{SourceMessageID: 20, DestinationMessageID: 1020, Status: channelstore.ChannelCopyItemSent},
		{SourceMessageID: 21, Status: channelstore.ChannelCopyItemUnknown, ErrorCode: publishing.CodePublishUnknown},
	}); err != nil {
		t.Fatalf("SetChannelCopyItemOutcomes: %v", err)
	}
	if err := f.store.SetChannelCopyOperationState(ctx, op.ID, channelstore.ChannelCopyUnknown,
		publishing.CodePublishUnknown, "One result is uncertain.", nil); err != nil {
		t.Fatalf("SetChannelCopyOperationState: %v", err)
	}

	resumed, found, err := f.service.Resume(ctx, f.owner.ID, op.PublicID)
	if err != nil || !found || resumed.Status != channelstore.ChannelCopyQueued ||
		resumed.RunNumber != 2 || resumed.UnknownItems != 1 || resumed.CompletedItems != 1 {
		t.Fatalf("Resume = %#v found=%v err=%v", resumed, found, err)
	}
	if err := f.service.Execute(ctx, automation.Job{
		EventID: op.PublicID + "#run-2", Kind: automation.JobTelegramChannelCopy,
		TargetID: f.destinationChan.ChannelID,
		Owner:    automation.Owner{OwnerUserID: f.owner.ID, AccountID: f.destination.ID},
	}); err != nil {
		t.Fatalf("Execute resumed operation: %v", err)
	}

	saved, found, err := f.store.ChannelCopyOperation(ctx, op.PublicID)
	if err != nil || !found {
		t.Fatalf("ChannelCopyOperation: found=%v err=%v", found, err)
	}
	got, err := f.store.ChannelCopyItems(ctx, op.ID)
	if err != nil {
		t.Fatalf("ChannelCopyItems: %v", err)
	}
	if len(f.publisher.requests) != 1 || f.publisher.requests[0].Source.MessageID != 22 {
		t.Fatalf("resumed sends = %#v; want pending item 22 only", f.publisher.requests)
	}
	if saved.Status != channelstore.ChannelCopyUnknown || saved.CompletedItems != 2 ||
		saved.UnknownItems != 1 || saved.FailedItems != 0 ||
		len(got) != 3 || got[0].Status != channelstore.ChannelCopyItemSent ||
		got[1].Status != channelstore.ChannelCopyItemUnknown ||
		got[2].Status != channelstore.ChannelCopyItemSent {
		t.Fatalf("resumed operation = %#v items = %#v", saved, got)
	}
}

func TestCopyCannotResumeUnknownOperationWithoutPendingItems(t *testing.T) {
	f := newCopyFixture(t, map[int]rpc.MessagePage{
		1: {Messages: []rpc.Message{message(1, "")}, Page: rpc.PageInfo{Page: 1}},
	})
	op, _, err := f.service.Accept(context.Background(), channelcopy.AcceptInput{
		UserID: f.owner.ID, SourceAccountID: f.sourceAccount.ID,
		SourceLocalChannelID: f.sourceChannel.ID, SourceChannelID: f.sourceChannel.ChannelID,
		DestinationAccountID: f.destination.ID, DestinationLocalChannelID: f.destinationChan.ID,
		DestinationChannelID: f.destinationChan.ChannelID,
		Range:                channelcopy.Range{Kind: channelcopy.RangeMessageIDs, StartID: 1},
		SourceWorker:         f.worker,
	})
	if err != nil {
		t.Fatalf("Accept: %v", err)
	}
	payload, err := json.Marshal(message(1, ""))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := f.store.AddChannelCopyItems(ctx, op.ID, []channelstore.ChannelCopyItem{
		{SourceMessageID: 1, RandomID: 1001, SourcePayload: string(payload)},
	}); err != nil {
		t.Fatalf("AddChannelCopyItems: %v", err)
	}
	if err := f.store.MarkChannelCopyDiscoveryComplete(ctx, op.ID); err != nil {
		t.Fatalf("MarkChannelCopyDiscoveryComplete: %v", err)
	}
	if _, err := f.store.StartChannelCopyOperation(ctx, op.ID); err != nil {
		t.Fatalf("StartChannelCopyOperation: %v", err)
	}
	if err := f.store.SetChannelCopyItemOutcomes(ctx, op.ID, []channelstore.ChannelCopyItemOutcome{
		{SourceMessageID: 1, Status: channelstore.ChannelCopyItemUnknown, ErrorCode: publishing.CodePublishUnknown},
	}); err != nil {
		t.Fatalf("SetChannelCopyItemOutcomes: %v", err)
	}
	if err := f.store.SetChannelCopyOperationState(ctx, op.ID, channelstore.ChannelCopyUnknown,
		publishing.CodePublishUnknown, "One result is uncertain.", nil); err != nil {
		t.Fatalf("SetChannelCopyOperationState: %v", err)
	}

	_, found, err := f.service.Resume(ctx, f.owner.ID, op.PublicID)
	var copyErr *channelcopy.Error
	if !found || !errors.As(err, &copyErr) || copyErr.Status != 409 ||
		copyErr.Code != "copy_state_conflict" {
		t.Fatalf("Resume found=%v err=%v; want state conflict", found, err)
	}
	saved, found, err := f.store.ChannelCopyOperation(ctx, op.PublicID)
	if err != nil || !found || saved.Status != channelstore.ChannelCopyUnknown || saved.RunNumber != op.RunNumber {
		t.Fatalf("operation after rejected resume = %#v found=%v err=%v", saved, found, err)
	}
}

func TestCopyRecoversAnInFlightItemAsUnknownWithoutResending(t *testing.T) {
	f := newCopyFixture(t, map[int]rpc.MessagePage{
		1: {Messages: []rpc.Message{message(1, "")}, Page: rpc.PageInfo{Page: 1}},
	})
	op, _, err := f.service.Accept(context.Background(), channelcopy.AcceptInput{
		UserID: f.owner.ID, SourceAccountID: f.sourceAccount.ID,
		SourceLocalChannelID: f.sourceChannel.ID, SourceChannelID: f.sourceChannel.ChannelID,
		DestinationAccountID: f.destination.ID, DestinationLocalChannelID: f.destinationChan.ID,
		DestinationChannelID: f.destinationChan.ChannelID,
		Range:                channelcopy.Range{Kind: channelcopy.RangeMessageIDs, StartID: 1},
		SourceWorker:         f.worker,
	})
	if err != nil {
		t.Fatalf("Accept: %v", err)
	}
	payload, err := json.Marshal(message(1, ""))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	payload2, err := json.Marshal(message(2, ""))
	if err != nil {
		t.Fatal(err)
	}
	if err := f.store.AddChannelCopyItems(ctx, op.ID, []channelstore.ChannelCopyItem{
		{SourceMessageID: 1, RandomID: 1001, SourcePayload: string(payload)},
		{SourceMessageID: 2, RandomID: 1002, SourcePayload: string(payload2)},
	}); err != nil {
		t.Fatalf("AddChannelCopyItems: %v", err)
	}
	if err := f.store.MarkChannelCopyDiscoveryComplete(ctx, op.ID); err != nil {
		t.Fatalf("MarkChannelCopyDiscoveryComplete: %v", err)
	}
	if err := f.store.SetChannelCopyItemOutcomes(ctx, op.ID, []channelstore.ChannelCopyItemOutcome{{
		SourceMessageID: 1, Status: channelstore.ChannelCopyItemSending,
	}}); err != nil {
		t.Fatalf("mark item sending: %v", err)
	}
	if err := f.service.Execute(ctx, automation.Job{
		EventID: op.PublicID + "#run-1", Kind: automation.JobTelegramChannelCopy,
		TargetID: f.destinationChan.ChannelID,
		Owner:    automation.Owner{OwnerUserID: f.owner.ID, AccountID: f.destination.ID},
	}); err != nil {
		t.Fatalf("Execute recovered item: %v", err)
	}
	saved, found, err := f.store.ChannelCopyOperation(ctx, op.PublicID)
	if err != nil || !found {
		t.Fatalf("ChannelCopyOperation: found=%v err=%v", found, err)
	}
	items, err := f.store.ChannelCopyItems(ctx, op.ID)
	if err != nil {
		t.Fatalf("ChannelCopyItems: %v", err)
	}
	if saved.Status != channelstore.ChannelCopyUnknown || saved.UnknownItems != 1 ||
		len(items) != 2 ||
		items[0].Status != channelstore.ChannelCopyItemUnknown ||
		items[1].Status != channelstore.ChannelCopyItemSent ||
		len(f.publisher.requests) != 1 || f.publisher.requests[0].Source.MessageID != 2 {
		t.Fatalf("in-flight recovery operation=%#v item=%#v publisher_calls=%d",
			saved, items[0], len(f.publisher.requests))
	}
}

func TestCopyExecutionRefusesAJobBoundToAnotherAccount(t *testing.T) {
	f := newCopyFixture(t, map[int]rpc.MessagePage{
		1: {Messages: []rpc.Message{message(1, "")}, Page: rpc.PageInfo{Page: 1}},
	})
	op, _, err := f.service.Accept(context.Background(), channelcopy.AcceptInput{
		UserID: f.owner.ID, SourceAccountID: f.sourceAccount.ID,
		SourceLocalChannelID: f.sourceChannel.ID, SourceChannelID: f.sourceChannel.ChannelID,
		DestinationAccountID: f.destination.ID, DestinationLocalChannelID: f.destinationChan.ID,
		DestinationChannelID: f.destinationChan.ChannelID,
		Range:                channelcopy.Range{Kind: channelcopy.RangeMessageIDs, StartID: 1},
		SourceWorker:         f.worker,
	})
	if err != nil {
		t.Fatalf("Accept: %v", err)
	}
	err = f.service.Execute(context.Background(), automation.Job{
		EventID: op.PublicID + "#run-1", Kind: automation.JobTelegramChannelCopy,
		TargetID: f.destinationChan.ChannelID,
		Owner:    automation.Owner{OwnerUserID: f.owner.ID, AccountID: f.sourceAccount.ID},
	})
	if err != nil {
		t.Fatalf("Execute wrong owner: %v", err)
	}
	saved, found, err := f.store.ChannelCopyOperation(context.Background(), op.PublicID)
	if err != nil || !found {
		t.Fatalf("ChannelCopyOperation: found=%v err=%v", found, err)
	}
	if saved.Status != channelstore.ChannelCopyFailed || len(f.publisher.requests) != 0 {
		t.Fatalf("mismatched job state=%q publisher calls=%d", saved.Status, len(f.publisher.requests))
	}
}
