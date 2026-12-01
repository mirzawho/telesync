package channelstore_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mirza/telesync/internal/channelstore"
)

// Publishing is the one operation in this application with a side effect the
// other end cannot undo. The record below is what makes a retry safe: the same
// key never posts twice, and a key that already named a different request is
// refused rather than silently re-run.

// publishStore opens a store with one account in it: the attempts reference a
// real user, like every other per-account table here.
func publishStore(t *testing.T, mutate ...func(*channelstore.Options)) (*channelstore.Store, int64) {
	t.Helper()
	store := open(t, mutate...)
	user, err := store.CreateUser(context.Background(), "Operator", "operator", "$argon2id$v=19$m=1,t=1,p=1$c2FsdA$aGFzaA", true)
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	return store, user.ID
}

func publishOp(key, hash string, userID int64) channelstore.PublishOperation {
	return channelstore.PublishOperation{
		UserID:          userID,
		IdempotencyKey:  key,
		RequestHash:     hash,
		DestinationType: "telegram",
		DestinationID:   "123456789",
	}
}

func TestAPublishOperationIsRecordedAsInFlight(t *testing.T) {
	store, user := publishStore(t)
	ctx := context.Background()
	op, created, err := store.BeginPublishOperation(ctx, publishOp("key-1", "hash-a", user))
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	if !created {
		t.Fatal("the first attempt must be reported as created")
	}
	if op.Status != channelstore.PublishInFlight {
		t.Fatalf("status = %q, want in_flight", op.Status)
	}
	if op.ID == 0 {
		t.Fatal("the stored operation must have an id")
	}
	got, ok, err := store.GetPublishOperation(ctx, user, "key-1")
	if err != nil || !ok {
		t.Fatalf("get: ok=%v err=%v", ok, err)
	}
	if got.ID != op.ID || got.RequestHash != "hash-a" {
		t.Fatalf("stored = %+v", got)
	}
}

func TestTheSameKeyWithADifferentRequestIsAConflict(t *testing.T) {
	store, user := publishStore(t)
	ctx := context.Background()
	if _, _, err := store.BeginPublishOperation(ctx, publishOp("key-1", "hash-a", user)); err != nil {
		t.Fatal(err)
	}
	_, created, err := store.BeginPublishOperation(ctx, publishOp("key-1", "hash-b", user))
	if !errors.Is(err, channelstore.ErrIdempotencyConflict) {
		t.Fatalf("err = %v, want ErrIdempotencyConflict", err)
	}
	if created {
		t.Fatal("a conflict must not report a created operation")
	}
}

func TestAConfirmedSuccessIsReplayedNotRepeated(t *testing.T) {
	store, user := publishStore(t)
	ctx := context.Background()
	first, _, err := store.BeginPublishOperation(ctx, publishOp("key-1", "hash-a", user))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.FinishPublishOperation(ctx, first, channelstore.PublishSucceeded, `{"message":{"id":7}}`, ""); err != nil {
		t.Fatal(err)
	}
	again, created, err := store.BeginPublishOperation(ctx, publishOp("key-1", "hash-a", user))
	if err != nil {
		t.Fatalf("begin again: %v", err)
	}
	if created {
		t.Fatal("a retry of a confirmed success must not report a new attempt")
	}
	if again.Status != channelstore.PublishSucceeded {
		t.Fatalf("status = %q, want succeeded", again.Status)
	}
	if again.Result != `{"message":{"id":7}}` {
		t.Fatalf("result = %q", again.Result)
	}
}

func TestAFailedAttemptMayBeRetried(t *testing.T) {
	store, user := publishStore(t)
	ctx := context.Background()
	first, _, err := store.BeginPublishOperation(ctx, publishOp("key-1", "hash-a", user))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.FinishPublishOperation(ctx, first, channelstore.PublishFailed, "", "publish_failed"); err != nil {
		t.Fatal(err)
	}
	retry, created, err := store.BeginPublishOperation(ctx, publishOp("key-1", "hash-a", user))
	if err != nil {
		t.Fatalf("begin again: %v", err)
	}
	if !created {
		t.Fatal("a failed attempt must be retryable")
	}
	if retry.Status != channelstore.PublishInFlight {
		t.Fatalf("status = %q, want in_flight", retry.Status)
	}
	if retry.ID != first.ID {
		t.Fatalf("a retry must reuse the row: %d vs %d", retry.ID, first.ID)
	}
}

// A key that already named one body is not reusable for another, even while its
// row sits failed and retryable. The retry reopens the row it owns; it never
// lends the key to a different request. Checking the body only for rows that
// are in flight would let the second body publish under the first one's key and
// the first body would then replay that answer instead of publishing.
func TestAFailedAttemptIsNotReopenedForADifferentRequest(t *testing.T) {
	store, user := publishStore(t)
	ctx := context.Background()
	first, _, err := store.BeginPublishOperation(ctx, publishOp("key-1", "hash-a", user))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.FinishPublishOperation(ctx, first, channelstore.PublishFailed, "", "retryable"); err != nil {
		t.Fatal(err)
	}

	_, created, err := store.BeginPublishOperation(ctx, publishOp("key-1", "hash-b", user))
	if !errors.Is(err, channelstore.ErrIdempotencyConflict) {
		t.Fatalf("err = %v, want ErrIdempotencyConflict", err)
	}
	if created {
		t.Fatal("a different body must not be handed the retryable row")
	}

	stored, found, err := store.GetPublishOperation(ctx, user, "key-1")
	if err != nil || !found {
		t.Fatalf("get: found=%v err=%v", found, err)
	}
	if stored.ID != first.ID {
		t.Fatalf("the row was replaced: %d vs %d", stored.ID, first.ID)
	}
	if stored.Status != channelstore.PublishFailed || stored.RequestHash != "hash-a" {
		t.Fatalf("stored = %+v; want the original failed row for hash-a", stored)
	}

	retry, created, err := store.BeginPublishOperation(ctx, publishOp("key-1", "hash-a", user))
	if err != nil || !created {
		t.Fatalf("the original body must still be retryable: created=%v err=%v", created, err)
	}
	if retry.ID != first.ID {
		t.Fatalf("the retry must reopen its own row: %d vs %d", retry.ID, first.ID)
	}
}

// tickingStore is a publish store whose clock the test can move, so an attempt
// can be made to look abandoned without waiting a day.
func tickingStore(t *testing.T) (*channelstore.Store, int64, *time.Time) {
	t.Helper()
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	store, user := publishStore(t, func(o *channelstore.Options) {
		o.Now = func() time.Time { return now }
	})
	return store, user, &now
}

func TestAnAttemptInsideTheWindowIsNotTakenOver(t *testing.T) {
	store, user, now := tickingStore(t)
	ctx := context.Background()
	request := publishOp("key-1", "hash-a", user)
	if _, created, err := store.BeginPublishOperation(ctx, request); err != nil || !created {
		t.Fatalf("begin: created=%v err=%v", created, err)
	}
	start := *now
	for _, waited := range []time.Duration{
		time.Minute,
		channelstore.AbandonedAttemptAfter / 2,
		channelstore.AbandonedAttemptAfter - time.Second,
	} {
		*now = start.Add(waited)
		if _, created, err := store.BeginPublishOperation(ctx, request); err != nil || created {
			t.Fatalf("after %s: created=%v err=%v; an attempt still inside the window is not dead", waited, created, err)
		}
	}
}

func TestAnAbandonedAttemptIsTakenOverAfterTheWindow(t *testing.T) {
	store, user, now := tickingStore(t)
	ctx := context.Background()
	request := publishOp("key-1", "hash-a", user)

	first, created, err := store.BeginPublishOperation(ctx, request)
	if err != nil || !created {
		t.Fatalf("begin: created=%v err=%v", created, err)
	}
	if first.Reclaimed {
		t.Fatal("a new reservation is not a take-over")
	}

	*now = now.Add(channelstore.AbandonedAttemptAfter)
	taken, created, err := store.BeginPublishOperation(ctx, request)
	if err != nil || !created {
		t.Fatalf("an abandoned attempt must be reclaimable: created=%v err=%v", created, err)
	}
	if taken.ID != first.ID {
		t.Fatalf("the take-over created a second row: %d vs %d", taken.ID, first.ID)
	}
	if taken.Status != channelstore.PublishInFlight {
		t.Fatalf("status = %q, want in_flight", taken.Status)
	}
	// The earlier attempt may have reached the destination before its outcome
	// was lost. A caller that is told nothing would present this as an ordinary
	// retry, and the content could be posted twice.
	if !taken.Reclaimed {
		t.Fatal("a take-over must say so")
	}
}

func TestAConfirmedOrUncertainOutcomeIsNeverTakenOver(t *testing.T) {
	for _, state := range []struct {
		name   string
		status channelstore.PublishStatus
	}{
		{"succeeded", channelstore.PublishSucceeded},
		{"unknown", channelstore.PublishUnknown},
	} {
		t.Run(state.name, func(t *testing.T) {
			store, user, now := tickingStore(t)
			ctx := context.Background()
			request := publishOp("key-1", "hash-a", user)
			first, _, err := store.BeginPublishOperation(ctx, request)
			if err != nil {
				t.Fatal(err)
			}
			if err := store.FinishPublishOperation(ctx, first, state.status, "{}", ""); err != nil {
				t.Fatal(err)
			}
			*now = now.Add(channelstore.AbandonedAttemptAfter * 2)
			_, created, err := store.BeginPublishOperation(ctx, request)
			if err != nil {
				t.Fatalf("begin: %v", err)
			}
			if created {
				t.Fatalf("a %s outcome must never be taken over", state.status)
			}
		})
	}
}

// A take-over hands the same row id to a second caller, so the first one still
// holds it too. Whoever is no longer the owner must not be able to write over
// the owner's outcome: the destination would say one thing and the record
// another, and a later retry would believe the record.
func TestALateOutcomeCannotOverwriteTheAttemptThatTookOver(t *testing.T) {
	store, user, now := tickingStore(t)
	ctx := context.Background()
	request := publishOp("key-1", "hash-a", user)

	abandoned, _, err := store.BeginPublishOperation(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	*now = now.Add(2 * channelstore.AbandonedAttemptAfter)
	taken, created, err := store.BeginPublishOperation(ctx, request)
	if err != nil || !created {
		t.Fatalf("take-over: created=%v err=%v", created, err)
	}
	if taken.ID != abandoned.ID {
		t.Fatalf("the take-over must reuse the row: %d vs %d", taken.ID, abandoned.ID)
	}

	if err := store.FinishPublishOperation(ctx, taken, channelstore.PublishSucceeded, `{"message":{"id":7}}`, ""); err != nil {
		t.Fatalf("the owner's outcome: %v", err)
	}
	// The abandoned attempt finally answers, and reports a failure of its own.
	err = store.FinishPublishOperation(ctx, abandoned, channelstore.PublishFailed, "", "publish_transport")
	if !errors.Is(err, channelstore.ErrPublishReservationLost) {
		t.Fatalf("err = %v, want ErrPublishReservationLost", err)
	}

	stored, found, err := store.GetPublishOperation(ctx, user, "key-1")
	if err != nil || !found {
		t.Fatalf("get: found=%v err=%v", found, err)
	}
	if stored.Status != channelstore.PublishSucceeded || stored.Result != `{"message":{"id":7}}` {
		t.Fatalf("stored = %+v; the owner's outcome must stand", stored)
	}
}

// The warning that the content may already be on the channel is a property of
// the key, not of one call. It has to survive the take-over's own attempt
// failing, because that attempt stores no result at all — and the next retry is
// exactly when a reader needs to be told.
func TestATakeoverMarkerSurvivesItsOwnFailure(t *testing.T) {
	store, user, now := tickingStore(t)
	ctx := context.Background()
	request := publishOp("key-1", "hash-a", user)

	if _, _, err := store.BeginPublishOperation(ctx, request); err != nil {
		t.Fatal(err)
	}
	*now = now.Add(2 * channelstore.AbandonedAttemptAfter)
	taken, created, err := store.BeginPublishOperation(ctx, request)
	if err != nil || !created {
		t.Fatalf("take-over: created=%v err=%v", created, err)
	}
	if !taken.Reclaimed {
		t.Fatal("a take-over must be marked reclaimed")
	}
	if err := store.FinishPublishOperation(ctx, taken, channelstore.PublishFailed, "", "retryable"); err != nil {
		t.Fatal(err)
	}

	retry, created, err := store.BeginPublishOperation(ctx, request)
	if err != nil || !created {
		t.Fatalf("retry: created=%v err=%v", created, err)
	}
	if !retry.Reclaimed {
		t.Fatal("the warning that the content may already be on the channel was lost")
	}
}

func TestATakeoverIsGivenToExactlyOneCaller(t *testing.T) {
	store, user, now := tickingStore(t)
	ctx := context.Background()
	request := publishOp("shared-key", "same-body", user)
	request.AccountID = mustAccount(t, store, newAccount(user, accountID("a"), "official", 8101)).ID
	first, _, err := store.BeginPublishOperation(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	// A second handle on the same file, on the same clock: a take-over must be
	// as exclusive as a first reservation, whatever the callers' order.
	other, err := channelstore.Open(store.Path(), channelstore.Options{
		Now: func() time.Time { return *now },
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = other.Close() })
	stores := []*channelstore.Store{store, other}

	*now = now.Add(channelstore.AbandonedAttemptAfter * 2)

	const callers = 24
	start := make(chan struct{})
	results := make(chan bool, callers)
	for i := range callers {
		go func() {
			<-start
			op, execute, err := stores[i%len(stores)].BeginPublishOperation(ctx, request)
			results <- err == nil && execute && op.ID == first.ID && op.Reclaimed
		}()
	}
	close(start)
	takeovers := 0
	for range callers {
		if <-results {
			takeovers++
		}
	}
	if takeovers != 1 {
		t.Fatalf("%d callers took over one abandoned attempt; want exactly one", takeovers)
	}
}

func TestAnUncertainOutcomeIsNeverReRun(t *testing.T) {
	store, user := publishStore(t)
	ctx := context.Background()
	first, _, err := store.BeginPublishOperation(ctx, publishOp("key-1", "hash-a", user))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.FinishPublishOperation(ctx, first, channelstore.PublishUnknown, "", "publish_outcome_unknown"); err != nil {
		t.Fatal(err)
	}
	again, created, err := store.BeginPublishOperation(ctx, publishOp("key-1", "hash-a", user))
	if err != nil {
		t.Fatalf("begin again: %v", err)
	}
	if created {
		t.Fatal("an uncertain outcome must not be re-executed")
	}
	if again.Status != channelstore.PublishUnknown {
		t.Fatalf("status = %q, want unknown", again.Status)
	}
}

func TestAnInFlightAttemptIsNotReRunConcurrently(t *testing.T) {
	store, user := publishStore(t)
	ctx := context.Background()
	if _, _, err := store.BeginPublishOperation(ctx, publishOp("key-1", "hash-a", user)); err != nil {
		t.Fatal(err)
	}
	_, created, err := store.BeginPublishOperation(ctx, publishOp("key-1", "hash-a", user))
	if err != nil {
		t.Fatalf("begin again: %v", err)
	}
	if created {
		t.Fatal("a request still in flight must not start a second attempt")
	}
}

func TestTheIdempotencyKeyIsScopedToTheAccount(t *testing.T) {
	store, user := publishStore(t)
	ctx := context.Background()
	accountA := mustAccount(t, store, newAccount(user, accountID("a"), "official", 8101))
	accountB := mustAccount(t, store, newAccount(user, accountID("b"), "cat", 8102))
	opA := publishOp("key-1", "hash-a", user)
	opA.AccountID = accountA.ID
	firstA, createdA, err := store.BeginPublishOperation(ctx, opA)
	if err != nil || !createdA {
		t.Fatalf("begin account A: created=%v err=%v", createdA, err)
	}
	opB := publishOp("key-1", "hash-a", user)
	opB.AccountID = accountB.ID
	firstB, createdB, err := store.BeginPublishOperation(ctx, opB)
	if err != nil || !createdB {
		t.Fatalf("same user on another account must be free to use the same key: created=%v err=%v", createdB, err)
	}
	if firstA.ID == firstB.ID {
		t.Fatalf("account A/B operations share row %d", firstA.ID)
	}
	if replayA, created, err := store.BeginPublishOperation(ctx, opA); err != nil || created || replayA.ID != firstA.ID {
		t.Fatalf("retry on account A = %+v, created=%v err=%v; want A's row %d",
			replayA, created, err, firstA.ID)
	}
	if replayB, created, err := store.BeginPublishOperation(ctx, opB); err != nil || created || replayB.ID != firstB.ID {
		t.Fatalf("retry on account B = %+v, created=%v err=%v; want B's row %d",
			replayB, created, err, firstB.ID)
	}
}

// A WordPress publish carries no account, and an operation left over from
// before accounts existed has none either. Both live in the legacy namespace,
// which is not the account namespace: the same key on each is two publications,
// and neither replays the other's answer.
func TestAPublishKeyInTheLegacyNamespaceDoesNotShareAReservationWithAnAccount(t *testing.T) {
	store, user := publishStore(t)
	ctx := context.Background()
	account := mustAccount(t, store, newAccount(user, accountID("a"), "official", 8101))

	unscoped := publishOp("key-1", "hash-a", user)
	unscoped.DestinationType = "wordpress"
	unscoped.DestinationID = "wp:7"
	scoped := publishOp("key-1", "hash-a", user)
	scoped.AccountID = account.ID

	legacy, created, err := store.BeginPublishOperation(ctx, unscoped)
	if err != nil || !created {
		t.Fatalf("begin in the legacy namespace: created=%v err=%v", created, err)
	}
	bound, created, err := store.BeginPublishOperation(ctx, scoped)
	if err != nil {
		t.Fatalf("begin under the account: %v", err)
	}
	if !created {
		t.Fatal("an account must not be blocked by a legacy operation holding the same key")
	}
	if legacy.ID == bound.ID {
		t.Fatalf("the legacy and account-scoped operations share row %d", legacy.ID)
	}
	if legacy.AccountID != "" {
		t.Fatalf("the legacy operation gained account %q", legacy.AccountID)
	}
	if bound.AccountID != account.ID {
		t.Fatalf("the account-scoped operation recorded account %q, want %q", bound.AccountID, account.ID)
	}
	if replay, created, err := store.BeginPublishOperation(ctx, unscoped); err != nil || created || replay.ID != legacy.ID {
		t.Fatalf("legacy replay = %+v, created=%v err=%v; want row %d", replay, created, err, legacy.ID)
	}
	if replay, created, err := store.BeginPublishOperation(ctx, scoped); err != nil || created || replay.ID != bound.ID {
		t.Fatalf("account replay = %+v, created=%v err=%v; want row %d", replay, created, err, bound.ID)
	}
}

func TestConcurrentPublishReservationHasExactlyOneExecutor(t *testing.T) {
	for _, state := range []string{"new", "failed"} {
		t.Run(state, func(t *testing.T) {
			store, user := publishStore(t)
			ctx := context.Background()
			request := publishOp("shared-key", "same-body", user)
			request.AccountID = mustAccount(t, store, newAccount(user, accountID("a"), "official", 8101)).ID
			other, err := channelstore.Open(store.Path(), channelstore.Options{})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = other.Close() })
			stores := []*channelstore.Store{store, other}
			if state == "failed" {
				first, _, err := store.BeginPublishOperation(ctx, request)
				if err != nil {
					t.Fatal(err)
				}
				if err := store.FinishPublishOperation(ctx, first, channelstore.PublishFailed, "", "retryable"); err != nil {
					t.Fatal(err)
				}
			}
			type reservation struct {
				op      channelstore.PublishOperation
				execute bool
				err     error
			}
			const callers = 24
			start := make(chan struct{})
			results := make(chan reservation, callers)
			for i := range callers {
				go func() {
					<-start
					op, execute, err := stores[i%len(stores)].BeginPublishOperation(ctx, request)
					results <- reservation{op, execute, err}
				}()
			}
			close(start)
			executors := 0
			var rowID int64
			for range callers {
				r := <-results
				if r.err != nil {
					t.Errorf("same request returned %v", r.err)
					continue
				}
				if rowID == 0 {
					rowID = r.op.ID
				}
				if r.op.ID == 0 || r.op.ID != rowID || r.op.Status != channelstore.PublishInFlight {
					t.Errorf("reservation returned id=%d status=%s, want id=%d in_flight", r.op.ID, r.op.Status, rowID)
				}
				if r.execute {
					executors++
				}
			}
			if executors != 1 {
				t.Errorf("%d callers may publish; want exactly one", executors)
			}
		})
	}
}

func TestCompetingPublishBodiesCannotShareAReservation(t *testing.T) {
	store, user := publishStore(t)
	ctx := context.Background()
	account := mustAccount(t, store, newAccount(user, accountID("a"), "official", 8101))
	type outcome struct {
		body    string
		created bool
		err     error
	}
	start := make(chan struct{})
	results := make(chan outcome, 2)
	for _, hash := range []string{"body-a", "body-b"} {
		go func() {
			req := publishOp("shared-key", hash, user)
			req.AccountID = account.ID
			<-start
			_, created, err := store.BeginPublishOperation(ctx, req)
			results <- outcome{hash, created, err}
		}()
	}
	close(start)
	winner, loser := <-results, <-results
	if !winner.created {
		winner, loser = loser, winner
	}
	if winner.err != nil || !winner.created || loser.created || !errors.Is(loser.err, channelstore.ErrIdempotencyConflict) {
		t.Fatalf("competing requests: winner=%+v loser=%+v", winner, loser)
	}
	stored, found, err := store.GetPublishOperationForAccount(ctx, user, account.ID, "shared-key")
	if err != nil || !found || stored.RequestHash != winner.body {
		t.Fatalf("stored hash=%q found=%v err=%v; want %q", stored.RequestHash, found, err, winner.body)
	}
}

func TestFinishingAnOperationThatDoesNotExistIsAnError(t *testing.T) {
	store, _ := publishStore(t)
	err := store.FinishPublishOperation(context.Background(), channelstore.PublishOperation{ID: 999}, channelstore.PublishSucceeded, "{}", "")
	if !errors.Is(err, channelstore.ErrPublishOperationNotFound) {
		t.Fatalf("err = %v, want ErrPublishOperationNotFound", err)
	}
}

func TestPublishOperationStampsItsOwnClock(t *testing.T) {
	now := time.Date(2026, 10, 30, 12, 0, 0, 0, time.UTC)
	store, user := publishStore(t, func(o *channelstore.Options) {
		o.Now = func() time.Time { return now }
	})
	ctx := context.Background()
	op, _, err := store.BeginPublishOperation(ctx, publishOp("key-1", "hash-a", user))
	if err != nil {
		t.Fatal(err)
	}
	if !op.CreatedAt.Equal(now) || !op.UpdatedAt.Equal(now) {
		t.Fatalf("created=%v updated=%v, want %v", op.CreatedAt, op.UpdatedAt, now)
	}
}

func TestDeletingAnAccountRemovesItsPublishOperations(t *testing.T) {
	store, user := publishStore(t)
	ctx := context.Background()
	if _, _, err := store.BeginPublishOperation(ctx, publishOp("key-1", "hash-a", user)); err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteUser(ctx, user); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := store.GetPublishOperation(ctx, user, "key-1"); err != nil || ok {
		t.Fatalf("the record must go with the account: ok=%v err=%v", ok, err)
	}
}
