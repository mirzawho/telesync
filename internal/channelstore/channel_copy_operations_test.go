package channelstore_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/mirza/telesync/internal/accountid"
	"github.com/mirza/telesync/internal/channelstore"
)

func TestChannelCopyAcceptanceIsIdempotentAndMappingsAreDurable(t *testing.T) {
	ctx := context.Background()
	store, err := channelstore.Open(filepath.Join(t.TempDir(), "state.db"), channelstore.Options{})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	owner := mustUser(t, store, "copy-owner", true)
	makeAccount := func(remoteID int64) channelstore.Account {
		t.Helper()
		id, err := accountid.New()
		if err != nil {
			t.Fatal(err)
		}
		return mustAccount(t, store, channelstore.Account{
			ID: id, OwnerUserID: owner.ID, ServerKey: "official",
			NetworkType: channelstore.NetworkTelegram, RemoteUserID: remoteID,
			Status: channelstore.AccountStatusConnected,
		})
	}
	sourceAccount := makeAccount(501)
	destinationAccount := makeAccount(902)
	source, err := store.RegisterForAccount(ctx, channelstore.Channel{
		AccountID: sourceAccount.ID, ClientKey: "official", ChannelID: 501,
		PeerType: channelstore.PeerChannel, MembershipStatus: channelstore.StatusMember,
	})
	if err != nil {
		t.Fatalf("register source: %v", err)
	}
	destination, err := store.RegisterForAccount(ctx, channelstore.Channel{
		AccountID: destinationAccount.ID, ClientKey: "official", ChannelID: 902,
		PeerType: channelstore.PeerChannel, MembershipStatus: channelstore.StatusMember,
	})
	if err != nil {
		t.Fatalf("register destination: %v", err)
	}

	input := channelstore.ChannelCopyOperation{
		UserID: owner.ID, SourceAccountID: sourceAccount.ID,
		SourceLocalChannelID: source.ID, SourceChannelID: source.ChannelID,
		DestinationAccountID:      destinationAccount.ID,
		DestinationLocalChannelID: destination.ID, DestinationChannelID: destination.ChannelID,
		RangeJSON:            `{"kind":"message_ids","start_id":10}`,
		SnapshotMaxMessageID: 20, IdempotencyKey: "copy-key",
		RequestFingerprint: "request-a",
	}
	first, created, err := store.BeginChannelCopyOperation(ctx, input)
	if err != nil || !created {
		t.Fatalf("BeginChannelCopyOperation = created %v, err %v; want new operation", created, err)
	}
	if first.PublicID == "" || first.Status != channelstore.ChannelCopyQueued {
		t.Fatalf("new operation = %#v", first)
	}
	replay, created, err := store.BeginChannelCopyOperation(ctx, input)
	if err != nil || created || replay.PublicID != first.PublicID {
		t.Fatalf("idempotent replay = %#v, created %v, err %v", replay, created, err)
	}
	input.RequestFingerprint = "request-b"
	if _, _, err := store.BeginChannelCopyOperation(ctx, input); !errors.Is(err, channelstore.ErrChannelCopyIdempotencyConflict) {
		t.Fatalf("same key with a different request err = %v, want idempotency conflict", err)
	}

	items := []channelstore.ChannelCopyItem{
		{SourceMessageID: 12, GroupedID: "album-1", RandomID: 1200, SourcePayload: `{"id":12}`, Status: channelstore.ChannelCopyItemPending},
		{SourceMessageID: 11, GroupedID: "album-1", RandomID: 1100, SourcePayload: `{"id":11}`, Status: channelstore.ChannelCopyItemPending},
	}
	if err := store.AddChannelCopyItems(ctx, first.ID, items); err != nil {
		t.Fatalf("AddChannelCopyItems: %v", err)
	}
	if err := store.MarkChannelCopyDiscoveryComplete(ctx, first.ID); err != nil {
		t.Fatalf("MarkChannelCopyDiscoveryComplete: %v", err)
	}
	outcomes := []channelstore.ChannelCopyItemOutcome{
		{SourceMessageID: 11, Status: channelstore.ChannelCopyItemSent, DestinationMessageID: 101},
		{SourceMessageID: 12, Status: channelstore.ChannelCopyItemSent, DestinationMessageID: 102},
	}
	if err := store.SetChannelCopyItemOutcomes(ctx, first.ID, outcomes); err != nil {
		t.Fatalf("SetChannelCopyItemOutcomes: %v", err)
	}
	saved, found, err := store.ChannelCopyOperationFor(ctx, owner.ID, first.PublicID)
	if err != nil || !found {
		t.Fatalf("ChannelCopyOperationFor = found %v, err %v", found, err)
	}
	if saved.TotalItems != 2 || saved.CompletedItems != 2 || !saved.DiscoveryComplete {
		t.Fatalf("progress = %#v, want two durable completed mappings", saved)
	}
	gotItems, err := store.ChannelCopyItems(ctx, first.ID)
	if err != nil {
		t.Fatalf("ChannelCopyItems: %v", err)
	}
	if len(gotItems) != 2 || gotItems[0].SourceMessageID != 11 ||
		gotItems[0].DestinationMessageID != 101 || gotItems[1].DestinationMessageID != 102 {
		t.Fatalf("persisted source order/mappings = %#v", gotItems)
	}
}

func TestChannelCopyPauseResumeAndCancelAreOwnerScoped(t *testing.T) {
	ctx := context.Background()
	store, err := channelstore.Open(filepath.Join(t.TempDir(), "state.db"), channelstore.Options{})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	owner := mustUser(t, store, "copy-control-owner", true)
	accountID, err := accountid.New()
	if err != nil {
		t.Fatal(err)
	}
	account := mustAccount(t, store, channelstore.Account{
		ID: accountID, OwnerUserID: owner.ID, ServerKey: "official",
		NetworkType: channelstore.NetworkTelegram, RemoteUserID: 701,
		Status: channelstore.AccountStatusConnected,
	})
	source, err := store.RegisterForAccount(ctx, channelstore.Channel{
		AccountID: account.ID, ClientKey: "official", ChannelID: 701,
		PeerType: channelstore.PeerChannel, MembershipStatus: channelstore.StatusMember,
	})
	if err != nil {
		t.Fatal(err)
	}
	destination, err := store.RegisterForAccount(ctx, channelstore.Channel{
		AccountID: account.ID, ClientKey: "official", ChannelID: 702,
		PeerType: channelstore.PeerChannel, MembershipStatus: channelstore.StatusMember,
	})
	if err != nil {
		t.Fatal(err)
	}
	op, _, err := store.BeginChannelCopyOperation(ctx, channelstore.ChannelCopyOperation{
		UserID: owner.ID, SourceAccountID: account.ID,
		SourceLocalChannelID: source.ID, SourceChannelID: source.ChannelID,
		DestinationAccountID:      account.ID,
		DestinationLocalChannelID: destination.ID, DestinationChannelID: destination.ChannelID,
		RangeJSON:            `{"kind":"message_ids","start_id":1}`,
		SnapshotMaxMessageID: 5, RequestFingerprint: "control-request",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, found, err := store.PauseChannelCopyOperation(ctx, owner.ID+1, op.PublicID); err != nil || found {
		t.Fatalf("foreign owner pause = found %v, err %v; want not found", found, err)
	}
	paused, found, err := store.PauseChannelCopyOperation(ctx, owner.ID, op.PublicID)
	if err != nil || !found || paused.Status != channelstore.ChannelCopyPaused {
		t.Fatalf("pause = %#v, found %v, err %v", paused, found, err)
	}
	resumed, found, err := store.ResumeChannelCopyOperation(ctx, owner.ID, op.PublicID)
	if err != nil || !found || resumed.Status != channelstore.ChannelCopyQueued || resumed.RunNumber != 2 {
		t.Fatalf("resume = %#v, found %v, err %v", resumed, found, err)
	}
	canceled, found, err := store.CancelChannelCopyOperation(ctx, owner.ID, op.PublicID)
	if err != nil || !found || canceled.Status != channelstore.ChannelCopyCanceled {
		t.Fatalf("cancel = %#v, found %v, err %v", canceled, found, err)
	}
}
