package queue_test

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/mirza/telesync/internal/accountid"
	"github.com/mirza/telesync/internal/automation"
	"github.com/mirza/telesync/internal/automation/events"
	"github.com/mirza/telesync/internal/automation/queue"
	"github.com/mirza/telesync/internal/channelstore"
	"github.com/mirza/telesync/internal/rpc"
)

// clock is a hand-moved clock. Lease expiry and retry backoff are about elapsed
// time, and a test that slept for real would be slow and flaky rather than
// rigorous.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func newClock() *clock {
	return &clock{now: time.Date(2026, 11, 5, 12, 0, 0, 0, time.UTC)}
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// harness is one queue over a real SQLite store, so claiming, leasing and
// uniqueness are exercised as the database actually implements them.
type harness struct {
	t             *testing.T
	store         *channelstore.Store
	clock         *clock
	path          string
	managedChanID int64
	// owner is the account every job this harness queues is bound to. The
	// queue refuses work that names none, so a harness that skipped this would
	// be testing nothing: every enqueue would fail at the door.
	owner automation.Owner
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	clk := newClock()
	path := filepath.Join(t.TempDir(), "state", "channels.db")
	store, err := channelstore.Open(path, channelstore.Options{Now: clk.Now})
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	// An event names a managed channel, so one has to exist. Without this the
	// foreign key would reject every event and the tests would be measuring the
	// schema rather than the queue.
	row, err := store.Upsert(context.Background(), channelstore.Channel{
		ClientKey:        "official",
		ChannelID:        1000,
		PeerType:         "channel",
		MembershipStatus: "member",
		Title:            "Source",
	})
	if err != nil {
		t.Fatalf("seed managed channel: %v", err)
	}

	// Every job is bound to an owner, and the queue refuses one that is not.
	// The account is created here so the binding exercised throughout is real.
	user, err := store.CreateUser(context.Background(), "Queuer", "queuer",
		"$argon2id$v=19$m=1,t=1,p=1$c2FsdA$aGFzaA", true)
	if err != nil {
		t.Fatalf("create job owner: %v", err)
	}
	owner := automation.Owner{OwnerUserID: user.ID, AccountID: mustAccount(t, store, user.ID).ID}

	return &harness{t: t, store: store, clock: clk, path: path, managedChanID: row.ID, owner: owner}
}

// mustAccount creates one user-owned account and returns it.
func mustAccount(t *testing.T, store *channelstore.Store, ownerUserID int64) channelstore.Account {
	t.Helper()
	id, err := accountid.New()
	if err != nil {
		t.Fatalf("accountid.New: %v", err)
	}
	acc, err := store.Create(context.Background(), channelstore.Account{
		ID:          id,
		OwnerUserID: ownerUserID,
		ServerKey:   "official",
		NetworkType: channelstore.NetworkTelegram,
		Status:      channelstore.AccountStatusConnected,
	})
	if err != nil {
		t.Fatalf("create account: %v", err)
	}
	return acc
}

// addEvent stores one event a job can point at. Jobs carry a foreign key, so
// there is no such thing as work with no provenance.
func (h *harness) addEvent(messageID int) string {
	h.t.Helper()
	ev := events.Source{
		ClientKey: "official",
		// The owner is carried into the event: ingestion binds scheduled work to
		// the account that observed the message, and an event that names no
		// owner is quarantined rather than run as somebody else.
		AccountID:         h.owner.AccountID,
		OwnerUserID:       h.owner.OwnerUserID,
		NetworkKey:        "official",
		ManagedChannelID:  h.managedChanID,
		TelegramChannelID: 1000,
		Message:           rpc.Message{ID: messageID, Date: h.clock.Now(), Text: "hello"},
		ReceivedAt:        h.clock.Now(),
	}.Event()
	if _, err := h.store.InsertMessageEvent(context.Background(), ev); err != nil {
		h.t.Fatalf("insert event: %v", err)
	}
	return ev.ID
}

func (h *harness) enqueue(eventID string, kind automation.JobKind, target int64, maxAttempts int) automation.Job {
	h.t.Helper()
	job, _, err := h.store.EnqueueAutomationJob(context.Background(), channelstore.EnqueueJobRequest{
		EventID: eventID, Kind: kind, TargetID: target, Owner: h.owner, MaxAttempts: maxAttempts,
	})
	if err != nil {
		h.t.Fatalf("enqueue: %v", err)
	}
	return job.Job()
}

func (h *harness) job(id int64) channelstore.AutomationJob {
	h.t.Helper()
	job, ok, err := h.store.AutomationJob(context.Background(), id)
	if err != nil || !ok {
		h.t.Fatalf("read job %d: ok=%v err=%v", id, ok, err)
	}
	return job
}

// recordingHandler records each job it saw and applies a fixed result.
type recordingHandler struct {
	mu   sync.Mutex
	seen []automation.Job
	fn   func(automation.Job) error
}

func (h *recordingHandler) handle(_ context.Context, job automation.Job) error {
	h.mu.Lock()
	h.seen = append(h.seen, job)
	h.mu.Unlock()
	if h.fn != nil {
		return h.fn(job)
	}
	return nil
}

func (h *recordingHandler) calls() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.seen)
}

func testConfig() queue.Config {
	return queue.Config{
		Workers:      1,
		PollInterval: time.Millisecond,
		RetryDelay:   10 * time.Second,
		Lease:        2 * time.Minute,
		MaxAttempts:  3,
		MaxBackoff:   time.Hour,
	}
}

// An executing long-running job must retain its claim as time advances; a
// second runner must not be allowed to execute the same publication.
func TestExecutingJobRenewsLeaseBeforeAnotherWorkerCanClaim(t *testing.T) {
	h := newHarness(t)
	job := h.enqueue(h.addEvent(501), automation.JobWorkflowRun, 501, 5)
	lease := 300 * time.Millisecond
	claimed, ok, err := h.store.ClaimAutomationJob(context.Background(), channelstore.ClaimJobRequest{
		Worker: "first", Lease: lease,
	})
	if err != nil || !ok || claimed.ID != job.ID {
		t.Fatalf("initial claim: job=%d ok=%v err=%v", claimed.ID, ok, err)
	}
	started := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 1)
	runner := queue.New(h.store, automation.JobHandlers{
		automation.JobWorkflowRun: func(ctx context.Context, _ automation.Job) error {
			close(started)
			select {
			case <-release:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		},
	}, queue.Config{Lease: lease})
	go func() { done <- runner.Execute(context.Background(), "first", claimed) }()
	<-started
	h.clock.Advance(lease / 2)
	time.Sleep(2 * lease)
	h.clock.Advance(lease / 2)
	other, claimedAgain, claimErr := h.store.ClaimAutomationJob(context.Background(), channelstore.ClaimJobRequest{
		Worker: "second", Lease: lease,
	})
	close(release)
	runErr := <-done
	if claimErr != nil {
		t.Fatalf("second claim: %v", claimErr)
	}
	if claimedAgain {
		t.Fatalf("active job %d was concurrently claimed by a second worker", other.ID)
	}
	if runErr != nil {
		t.Fatalf("execute: %v", runErr)
	}
}

// A process slot name can be reused after a crash. It must not be sufficient
// to finish a newer execution that happened to receive the same name.
func TestExpiredExecutionCannotCompleteReclaimedJobWithSameWorkerName(t *testing.T) {
	h := newHarness(t)
	job := h.enqueue(h.addEvent(502), automation.JobWorkflowRun, 502, 5)
	req := channelstore.ClaimJobRequest{Worker: "reused-slot", Lease: time.Minute}
	old, ok, err := h.store.ClaimAutomationJob(context.Background(), req)
	if err != nil || !ok || old.ID != job.ID {
		t.Fatalf("initial claim: job=%d ok=%v err=%v", old.ID, ok, err)
	}
	// This claim has not entered its handler, so a valid owner may hand it
	// back without risking an external side effect.
	if err := h.store.ReleaseAutomationJob(context.Background(), old.ClaimIdentity()); err != nil {
		t.Fatalf("release unstarted claim: %v", err)
	}
	current, ok, err := h.store.ClaimAutomationJob(context.Background(), req)
	if err != nil || !ok || current.ID != old.ID {
		t.Fatalf("reclaim: job=%d ok=%v err=%v", current.ID, ok, err)
	}
	err = h.store.CompleteAutomationJob(context.Background(), old.ClaimIdentity())
	if err == nil {
		t.Fatal("an expired execution completed the newer claim using a reused worker name")
	}
	if err := h.store.CompleteAutomationJob(context.Background(), current.ClaimIdentity()); err != nil {
		t.Fatalf("current execution could not complete: %v", err)
	}
}

// Expiry itself ends ownership, even before a replacement worker claims the
// row. A stale handler must not record a result in that window.
func TestExpiredClaimCannotCompleteBeforeTakeover(t *testing.T) {
	h := newHarness(t)
	job := h.enqueue(h.addEvent(503), automation.JobWorkflowRun, 503, 5)
	claimed, ok, err := h.store.ClaimAutomationJob(context.Background(), channelstore.ClaimJobRequest{
		Worker: "expired", Lease: time.Minute,
	})
	if err != nil || !ok || claimed.ID != job.ID {
		t.Fatalf("initial claim: job=%d ok=%v err=%v", claimed.ID, ok, err)
	}
	h.clock.Advance(2 * time.Minute)
	if err := h.store.CompleteAutomationJob(context.Background(), claimed.ClaimIdentity()); err == nil {
		t.Fatal("expired claim completed a job before takeover")
	}
}

func TestExpiredClaimCannotReleaseBeforeTakeover(t *testing.T) {
	h := newHarness(t)
	job := h.enqueue(h.addEvent(504), automation.JobWorkflowRun, 504, 5)
	claimed, ok, err := h.store.ClaimAutomationJob(context.Background(), channelstore.ClaimJobRequest{
		Worker: "expired", Lease: time.Minute,
	})
	if err != nil || !ok || claimed.ID != job.ID {
		t.Fatalf("initial claim: job=%d ok=%v err=%v", claimed.ID, ok, err)
	}
	h.clock.Advance(2 * time.Minute)
	if err := h.store.ReleaseAutomationJob(context.Background(), claimed.ClaimIdentity()); err == nil {
		t.Fatal("expired claim released a job before takeover")
	}
}

func TestExpiredClaimCannotRecordFailureBeforeTakeover(t *testing.T) {
	h := newHarness(t)
	job := h.enqueue(h.addEvent(505), automation.JobWorkflowRun, 505, 5)
	claimed, ok, err := h.store.ClaimAutomationJob(context.Background(), channelstore.ClaimJobRequest{
		Worker: "expired", Lease: time.Minute,
	})
	if err != nil || !ok || claimed.ID != job.ID {
		t.Fatalf("initial claim: job=%d ok=%v err=%v", claimed.ID, ok, err)
	}
	h.clock.Advance(2 * time.Minute)
	_, err = h.store.RecordAutomationJobFailure(context.Background(), claimed.ClaimIdentity(),
		automation.JobError{Code: "stale", Message: "expired", Retryable: true}, true, h.clock.Now())
	if err == nil {
		t.Fatal("expired claim recorded a failure before takeover")
	}
}

// Once a claimed handler may have invoked an external service, expiry alone
// cannot prove it is safe for another runner to invoke that handler again.
func TestExpiredClaimDoesNotAutomaticallyReplayPotentialSideEffect(t *testing.T) {
	h := newHarness(t)
	job := h.enqueue(h.addEvent(506), automation.JobWorkflowRun, 506, 5)
	claimed, ok, err := h.store.ClaimAutomationJob(context.Background(), channelstore.ClaimJobRequest{
		Worker: "first", Lease: time.Minute,
	})
	if err != nil || !ok || claimed.ID != job.ID {
		t.Fatalf("initial claim: job=%d ok=%v err=%v", claimed.ID, ok, err)
	}
	h.clock.Advance(2 * time.Minute)
	reclaimed, ok, err := h.store.ClaimAutomationJob(context.Background(), channelstore.ClaimJobRequest{
		Worker: "second", Lease: time.Minute,
	})
	if err != nil {
		t.Fatalf("second claim: %v", err)
	}
	if ok {
		t.Fatalf("potentially delivered job %d was automatically replayed", reclaimed.ID)
	}
}

// These fields are the proposed claim contract, not the worker slot name.
// Reflection keeps the preparation test compiling before the fields exist.
func claimFence(t *testing.T, job channelstore.AutomationJob) (string, int64) {
	t.Helper()
	value := reflect.ValueOf(job)
	token := value.FieldByName("LeaseToken")
	generation := value.FieldByName("LeaseGeneration")
	if !token.IsValid() || token.Kind() != reflect.String ||
		!generation.IsValid() || generation.Kind() != reflect.Int64 {
		t.Fatal("claim lacks LeaseToken string and LeaseGeneration int64")
	}
	return token.String(), generation.Int()
}

func TestClaimReturnsUniqueFence(t *testing.T) {
	h := newHarness(t)
	firstJob := h.enqueue(h.addEvent(507), automation.JobWorkflowRun, 507, 5)
	secondJob := h.enqueue(h.addEvent(508), automation.JobWorkflowRun, 508, 5)
	req := channelstore.ClaimJobRequest{Worker: "same-slot", Lease: time.Minute}
	first, ok, err := h.store.ClaimAutomationJob(context.Background(), req)
	if err != nil || !ok || first.ID != firstJob.ID {
		t.Fatalf("first claim: id=%d ok=%v err=%v", first.ID, ok, err)
	}
	second, ok, err := h.store.ClaimAutomationJob(context.Background(), req)
	if err != nil || !ok || second.ID != secondJob.ID {
		t.Fatalf("second claim: id=%d ok=%v err=%v", second.ID, ok, err)
	}
	firstToken, firstGeneration := claimFence(t, first)
	secondToken, secondGeneration := claimFence(t, second)
	if firstToken == "" || secondToken == "" || firstToken == secondToken ||
		firstGeneration <= 0 || secondGeneration <= 0 {
		t.Fatal("claims did not receive distinct nonempty tokens and positive generations")
	}
}

func TestLeaseLossCancelsRunningHandler(t *testing.T) {
	h := newHarness(t)
	job := h.enqueue(h.addEvent(509), automation.JobWorkflowRun, 509, 5)
	lease := 120 * time.Millisecond
	claimed, ok, err := h.store.ClaimAutomationJob(context.Background(), channelstore.ClaimJobRequest{
		Worker: "first", Lease: lease,
	})
	if err != nil || !ok || claimed.ID != job.ID {
		t.Fatalf("initial claim: job=%d ok=%v err=%v", claimed.ID, ok, err)
	}
	started := make(chan struct{})
	cancelled := make(chan struct{})
	parent, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	runner := queue.New(h.store, automation.JobHandlers{
		automation.JobWorkflowRun: func(ctx context.Context, _ automation.Job) error {
			close(started)
			<-ctx.Done()
			close(cancelled)
			return ctx.Err()
		},
	}, queue.Config{Lease: lease})
	go func() { done <- runner.Execute(parent, "first", claimed) }()
	<-started
	h.clock.Advance(2 * lease)
	select {
	case <-cancelled:
		cancel()
		<-done
	case <-time.After(4 * lease):
		cancel()
		<-done
		t.Fatal("handler remained active after its lease expired")
	}
}

// A job is durable the moment it is enqueued, and the same job enqueued twice
// is one job: a fan-out replayed after a partial failure must not deliver
// twice.
func TestEnqueueingTheSameWorkTwiceRecordsOneJob(t *testing.T) {
	h := newHarness(t)
	eventID := h.addEvent(1)

	first := h.enqueue(eventID, automation.JobWebhookDelivery, 4, 5)
	second := h.enqueue(eventID, automation.JobWebhookDelivery, 4, 5)
	if first.ID != second.ID {
		t.Fatalf("the same work became two jobs: %d and %d", first.ID, second.ID)
	}

	// A different target is genuinely different work.
	other := h.enqueue(eventID, automation.JobWebhookDelivery, 5, 5)
	if other.ID == first.ID {
		t.Fatal("two different webhooks shared one job")
	}
	// And so is a different kind of work for the same target.
	kind := h.enqueue(eventID, automation.JobWorkflowRun, 4, 5)
	if kind.ID == first.ID {
		t.Fatal("a delivery and a workflow run shared one job")
	}
}

// Two workers must never run the same job. The claim is a database
// transaction, not a mutex in one process.
func TestTwoWorkersNeverClaimTheSameJob(t *testing.T) {
	h := newHarness(t)
	eventID := h.addEvent(1)
	for i := 0; i < 20; i++ {
		h.enqueue(eventID, automation.JobWebhookDelivery, int64(i+1), 5)
	}

	const workers = 8
	var mu sync.Mutex
	seen := map[int64]int{}
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			worker := "w" + string(rune('a'+w))
			for {
				job, ok, err := h.store.ClaimAutomationJob(context.Background(),
					channelstore.ClaimJobRequest{AccountID: h.owner.AccountID,
						Worker: worker, Lease: time.Minute})
				if err != nil || !ok {
					return
				}
				mu.Lock()
				seen[job.ID]++
				mu.Unlock()
			}
		}(w)
	}
	wg.Wait()

	if len(seen) != 20 {
		t.Fatalf("claimed %d distinct jobs, want all 20", len(seen))
	}
	for id, n := range seen {
		if n != 1 {
			t.Fatalf("job %d was claimed %d times", id, n)
		}
	}
}

// An expired lease is not proof that the handler had no external effects.
func TestAnExpiredLeaseIsQuarantined(t *testing.T) {
	h := newHarness(t)
	eventID := h.addEvent(1)
	job := h.enqueue(eventID, automation.JobWorkflowRun, 1, 5)

	claimed, ok, err := h.store.ClaimAutomationJob(context.Background(),
		channelstore.ClaimJobRequest{AccountID: h.owner.AccountID,
			Worker: "crashed", Lease: 2 * time.Minute})
	if err != nil || !ok {
		t.Fatalf("first claim: ok=%v err=%v", ok, err)
	}
	if claimed.ID != job.ID {
		t.Fatalf("claimed job %d, want %d", claimed.ID, job.ID)
	}

	// While the lease is live the job is nobody else's.
	if _, ok, _ := h.store.ClaimAutomationJob(context.Background(),
		channelstore.ClaimJobRequest{AccountID: h.owner.AccountID,
			Worker: "other", Lease: time.Minute}); ok {
		t.Fatal("a live lease did not hold the job")
	}

	h.clock.Advance(3 * time.Minute)
	_, ok, err = h.store.ClaimAutomationJob(context.Background(),
		channelstore.ClaimJobRequest{AccountID: h.owner.AccountID,
			Worker: "other", Lease: time.Minute})
	if err != nil || ok {
		t.Fatalf("claim after expiry: ok=%v err=%v", ok, err)
	}
	quarantined := h.job(job.ID)
	if quarantined.Status != automation.JobFailed || quarantined.LastErrorCode != "ownership_outcome_unknown" {
		t.Fatalf("quarantine = %+v", quarantined)
	}
}

func TestASuccessfulJobIsCompleted(t *testing.T) {
	h := newHarness(t)
	eventID := h.addEvent(1)
	job := h.enqueue(eventID, automation.JobWebhookDelivery, 1, 5)
	handler := &recordingHandler{}

	runner := queue.New(h.store, automation.JobHandlers{automation.JobWebhookDelivery: handler.handle},
		testConfig(), queue.WithClock(h.clock.Now), queue.WithWorkerName("w1"))

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := runner.Run(ctx); err != nil {
		t.Fatalf("Run: %v", err)
	}

	// The runner exits on a cancelled context before it claims, so run one step
	// the way the worker loop does: claim and execute.
	claimed, ok, err := h.store.ClaimAutomationJob(context.Background(),
		channelstore.ClaimJobRequest{Worker: "w1", Lease: time.Minute})
	if err != nil || !ok {
		t.Fatalf("claim: ok=%v err=%v", ok, err)
	}
	if err := handler.handle(context.Background(), claimed.Job()); err != nil {
		t.Fatalf("handle: %v", err)
	}
	if err := h.store.CompleteAutomationJob(context.Background(), claimed.ClaimIdentity()); err != nil {
		t.Fatalf("complete: %v", err)
	}

	got := h.job(job.ID)
	if got.Status != automation.JobSucceeded {
		t.Fatalf("status = %q, want succeeded", got.Status)
	}
	if got.CompletedAt == nil {
		t.Fatal("a completed job recorded no completion time")
	}
	if got.LastErrorMessage != "" {
		t.Fatalf("a successful job kept an error: %q", got.LastErrorMessage)
	}
	_ = runner
}

func TestSharedRunnerDispatchesThroughTheAccountOnEachClaimedJob(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	eventA := h.addEvent(1)
	jobA := h.enqueue(eventA, automation.JobWebhookDelivery, 1, 3)

	userB, err := h.store.CreateUser(ctx, "Second owner", "second-owner",
		"$argon2id$v=19$m=1,t=1,p=1$c2FsdA$aGFzaA", true)
	if err != nil {
		t.Fatalf("create second owner: %v", err)
	}
	accountB := mustAccount(t, h.store, userB.ID)
	channelB, err := h.store.UpsertFor(ctx, accountB.ID, channelstore.Channel{
		ClientKey: "official", ChannelID: 2000, PeerType: channelstore.PeerChannel,
		MembershipStatus: "member", Title: "Second source",
	})
	if err != nil {
		t.Fatalf("register second channel: %v", err)
	}
	eventB := events.Source{
		ClientKey: "official", AccountID: accountB.ID, OwnerUserID: userB.ID,
		NetworkKey: "official", ManagedChannelID: channelB.ID, TelegramChannelID: 2000,
		Message:    rpc.Message{ID: 2, Date: h.clock.Now(), Text: "second"},
		ReceivedAt: h.clock.Now(),
	}.Event()
	if _, err := h.store.InsertMessageEvent(ctx, eventB); err != nil {
		t.Fatalf("insert second event: %v", err)
	}
	jobBRecord, _, err := h.store.EnqueueAutomationJob(ctx, channelstore.EnqueueJobRequest{
		EventID: eventB.ID, Kind: automation.JobWebhookDelivery, TargetID: 1, MaxAttempts: 3,
		Owner: automation.Owner{OwnerUserID: userB.ID, AccountID: accountB.ID},
	})
	if err != nil {
		t.Fatalf("enqueue second owner's job: %v", err)
	}

	// The shared queue chooses an account runner only from the durable job
	// binding. There is deliberately no "first available" fallback.
	accountRunners := map[string]string{
		h.owner.AccountID: "runner-a",
		accountB.ID:       "runner-b",
	}
	dispatched := make(chan string, 2)
	var logMu sync.Mutex
	var logs []string
	handler := func(_ context.Context, job automation.Job) error {
		runner, ok := accountRunners[job.Owner.AccountID]
		if !ok || job.Owner.OwnerUserID == 0 {
			return errors.New("no runner for the job's durable owner")
		}
		dispatched <- job.Owner.AccountID + ":" + runner
		return nil
	}
	runner := queue.New(h.store,
		automation.JobHandlers{automation.JobWebhookDelivery: handler},
		queue.Config{Workers: 1, PollInterval: time.Millisecond, Lease: time.Minute},
		queue.WithClock(h.clock.Now), queue.WithWorkerName("host/123"),
		queue.WithLogf(func(format string, args ...any) {
			logMu.Lock()
			logs = append(logs, format)
			logMu.Unlock()
		}))
	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- runner.Run(runCtx) }()

	got := map[string]bool{}
	for len(got) < 2 {
		select {
		case dispatch := <-dispatched:
			got[dispatch] = true
		case <-time.After(2 * time.Second):
			cancel()
			<-done
			t.Fatalf("shared runner dispatched %v, want both account runners", got)
		}
	}

	// Handler notification occurs before the queue commits completion. Wait for
	// both durable outcomes before stopping the claimant pool.
	deadline := time.After(2 * time.Second)
	for {
		a, foundA, errA := h.store.AutomationJob(ctx, jobA.ID)
		b, foundB, errB := h.store.AutomationJob(ctx, jobBRecord.ID)
		if errA != nil || errB != nil || !foundA || !foundB {
			cancel()
			<-done
			t.Fatalf("read completed jobs: A found=%v err=%v, B found=%v err=%v", foundA, errA, foundB, errB)
		}
		if a.Status == automation.JobSucceeded && b.Status == automation.JobSucceeded {
			break
		}
		select {
		case <-deadline:
			cancel()
			<-done
			t.Fatalf("jobs were not completed: A=%s B=%s", a.Status, b.Status)
		case <-time.After(time.Millisecond):
		}
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("Run: %v", err)
	}

	want := map[string]bool{
		h.owner.AccountID + ":runner-a": true,
		accountB.ID + ":runner-b":       true,
	}
	if len(got) != len(want) {
		t.Fatalf("dispatches = %v, want %v", got, want)
	}
	for dispatch := range want {
		if !got[dispatch] {
			t.Fatalf("dispatches = %v, want %v", got, want)
		}
	}
	logMu.Lock()
	defer logMu.Unlock()
	if len(logs) != 0 {
		t.Fatalf("shared claimant logged claim failures despite runnable jobs: %v", logs)
	}
}

// A retryable failure is not the end: the job comes back after a bounded delay.
func TestARetryableFailureSchedulesAnotherAttempt(t *testing.T) {
	h := newHarness(t)
	eventID := h.addEvent(1)
	job := h.enqueue(eventID, automation.JobWebhookDelivery, 1, 3)

	claimed, ok, err := h.store.ClaimAutomationJob(context.Background(),
		channelstore.ClaimJobRequest{Worker: "host/123/0", Lease: time.Minute})
	if err != nil || !ok {
		t.Fatalf("claim: ok=%v err=%v", ok, err)
	}
	if claimed.Attempt != 1 {
		t.Fatalf("attempt = %d, want the claim to spend one", claimed.Attempt)
	}

	jobErr := automation.JobError{Code: "http_502", Message: "bad gateway", Retryable: true}
	status, err := h.store.RecordAutomationJobFailure(context.Background(), claimed.ClaimIdentity(),
		jobErr, true, h.clock.Now().Add(10*time.Second))
	if err != nil {
		t.Fatalf("record failure: %v", err)
	}
	if status != automation.JobRetryWait {
		t.Fatalf("status = %q, want retry_wait", status)
	}

	got := h.job(job.ID)
	if got.Status != automation.JobRetryWait {
		t.Fatalf("job status = %q", got.Status)
	}
	if got.LastErrorCode != "http_502" || got.LastErrorMessage != "bad gateway" {
		t.Fatalf("stored error = %q %q, want it kept for the UI", got.LastErrorCode, got.LastErrorMessage)
	}
	if got.CompletedAt != nil {
		t.Fatal("a job waiting to be retried was marked completed")
	}

	// Not available before its time...
	if _, ok, err := h.store.ClaimAutomationJob(context.Background(),
		channelstore.ClaimJobRequest{Worker: "host/123/1", Lease: time.Minute}); err != nil || ok {
		t.Fatal("a job waiting for its backoff was claimed early")
	}
	// ...and available after it.
	h.clock.Advance(11 * time.Second)
	again, ok, err := h.store.ClaimAutomationJob(context.Background(),
		channelstore.ClaimJobRequest{Worker: "host/123/1", Lease: time.Minute})
	if err != nil || !ok {
		t.Fatalf("claim after the backoff: ok=%v err=%v", ok, err)
	}
	if again.ID != job.ID || again.OwnerUserID != h.owner.OwnerUserID || again.AccountID != h.owner.AccountID {
		t.Fatalf("retry changed job identity or owner: %+v; want job %d owner %+v", again, job.ID, h.owner)
	}
}

// A permanently failed job is recorded and left alone. It must not be retried,
// and it must not block the work behind it.
func TestAPermanentFailureIsTerminal(t *testing.T) {
	h := newHarness(t)
	eventID := h.addEvent(1)
	job := h.enqueue(eventID, automation.JobWebhookDelivery, 1, 3)

	claimed, _, _ := h.store.ClaimAutomationJob(context.Background(),
		channelstore.ClaimJobRequest{AccountID: h.owner.AccountID,
			Worker: "w1", Lease: time.Minute})
	jobErr := automation.JobError{Code: "http_404", Message: "gone", Retryable: false}
	status, err := h.store.RecordAutomationJobFailure(context.Background(), claimed.ClaimIdentity(),
		jobErr, false, h.clock.Now())
	if err != nil {
		t.Fatalf("record failure: %v", err)
	}
	if status != automation.JobFailed {
		t.Fatalf("status = %q, want failed", status)
	}

	h.clock.Advance(time.Hour)
	if _, ok, _ := h.store.ClaimAutomationJob(context.Background(),
		channelstore.ClaimJobRequest{AccountID: h.owner.AccountID,
			Worker: "w2", Lease: time.Minute}); ok {
		t.Fatal("a terminally failed job was handed out again")
	}
	got := h.job(job.ID)
	if got.Status != automation.JobFailed || got.CompletedAt == nil {
		t.Fatalf("job = %+v, want a terminal failure with a completion time", got)
	}
}

// The attempt budget is what makes "never retry indefinitely" true.
func TestTheAttemptBudgetStopsARetryableFailure(t *testing.T) {
	h := newHarness(t)
	eventID := h.addEvent(1)
	job := h.enqueue(eventID, automation.JobWebhookDelivery, 1, 3)

	for attempt := 1; attempt <= 3; attempt++ {
		claimed, ok, err := h.store.ClaimAutomationJob(context.Background(),
			channelstore.ClaimJobRequest{AccountID: h.owner.AccountID,
				Worker: "w1", Lease: time.Minute})
		if err != nil || !ok {
			t.Fatalf("claim attempt %d: ok=%v err=%v", attempt, ok, err)
		}
		if claimed.Attempt != attempt {
			t.Fatalf("claim %d spent attempt %d", attempt, claimed.Attempt)
		}
		retry := attempt < 3
		if _, err := h.store.RecordAutomationJobFailure(context.Background(), claimed.ClaimIdentity(),
			automation.JobError{Code: "boom", Message: "still failing", Retryable: true},
			retry, h.clock.Now().Add(time.Second)); err != nil {
			t.Fatalf("record failure %d: %v", attempt, err)
		}
		if !retry {
			break
		}
		h.clock.Advance(2 * time.Second)
	}

	got := h.job(job.ID)
	if got.Status != automation.JobFailed {
		t.Fatalf("status = %q, want the budget to end in a terminal failure", got.Status)
	}
	if got.Attempt != 3 {
		t.Fatalf("attempts = %d, want 3 and no more", got.Attempt)
	}
	h.clock.Advance(time.Hour)
	if _, ok, _ := h.store.ClaimAutomationJob(context.Background(),
		channelstore.ClaimJobRequest{AccountID: h.owner.AccountID,
			Worker: "w2", Lease: time.Minute}); ok {
		t.Fatal("the job was handed out again after its budget ran out")
	}
}

// One workflow has one source channel, and its messages must reach the
// destinations in the order they arrived. A job is only claimable when nothing
// earlier for the same target is still outstanding.
func TestAWorkflowsMessagesAreProcessedInOrder(t *testing.T) {
	h := newHarness(t)
	first := h.enqueue(h.addEvent(1), automation.JobWorkflowRun, 1, 5)
	second := h.enqueue(h.addEvent(2), automation.JobWorkflowRun, 1, 5)
	third := h.enqueue(h.addEvent(3), automation.JobWorkflowRun, 1, 5)

	claimed, ok, err := h.store.ClaimAutomationJob(context.Background(),
		channelstore.ClaimJobRequest{AccountID: h.owner.AccountID,
			Worker: "w1", Lease: time.Minute})
	if err != nil || !ok {
		t.Fatalf("claim: ok=%v err=%v", ok, err)
	}
	if claimed.ID != first.ID {
		t.Fatalf("claimed %d, want the oldest (%d)", claimed.ID, first.ID)
	}

	// The second must not jump the queue while the first is unfinished.
	if jumped, ok, _ := h.store.ClaimAutomationJob(context.Background(),
		channelstore.ClaimJobRequest{AccountID: h.owner.AccountID,
			Worker: "w2", Lease: time.Minute}); ok {
		t.Fatalf("job %d ran while %d was still outstanding", jumped.ID, first.ID)
	}

	if err := h.store.CompleteAutomationJob(context.Background(), claimed.ClaimIdentity()); err != nil {
		t.Fatalf("complete: %v", err)
	}
	next, ok, err := h.store.ClaimAutomationJob(context.Background(),
		channelstore.ClaimJobRequest{AccountID: h.owner.AccountID,
			Worker: "w2", Lease: time.Minute})
	if err != nil || !ok {
		t.Fatalf("claim after completion: ok=%v err=%v", ok, err)
	}
	if next.ID != second.ID {
		t.Fatalf("claimed %d, want %d next", next.ID, second.ID)
	}
	_ = third
}

// Different channels are independent. One channel being stuck must not stop
// another from publishing.
func TestIndependentTargetsRunInParallel(t *testing.T) {
	h := newHarness(t)
	stuck := h.enqueue(h.addEvent(1), automation.JobWorkflowRun, 1, 5)
	free := h.enqueue(h.addEvent(2), automation.JobWorkflowRun, 2, 5)

	if _, ok, _ := h.store.ClaimAutomationJob(context.Background(),
		channelstore.ClaimJobRequest{AccountID: h.owner.AccountID,
			Worker: "w1", Lease: time.Minute}); !ok {
		t.Fatal("nothing was claimable")
	}
	got, ok, err := h.store.ClaimAutomationJob(context.Background(),
		channelstore.ClaimJobRequest{AccountID: h.owner.AccountID,
			Worker: "w2", Lease: time.Minute})
	if err != nil || !ok {
		t.Fatalf("claim for the second channel: ok=%v err=%v", ok, err)
	}
	if got.ID != free.ID {
		t.Fatalf("claimed %d, want the other channel's job %d", got.ID, free.ID)
	}
	_ = stuck
}

func TestMessageEditsSerializeOneTargetButLeaveOtherTargetsRunnable(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	// The account is the harness's own: the jobs are claimed by the harness's
	// workers, and a job is only claimable by the account that owns it.
	user, err := h.store.CreateUser(ctx, "Editor", "editor", "$argon2id$v=19$m=1,t=1,p=1$c2FsdA$aGFzaA", true)
	if err != nil {
		t.Fatalf("create operation owner: %v", err)
	}
	owner := h.owner
	enqueuer := queue.NewEnqueuer(h.store, 5)
	edit := func(targetMessageID int64, fingerprint string) channelstore.MessageEditOperation {
		h.t.Helper()
		op, _, err := h.store.BeginMessageEditOperation(ctx, channelstore.MessageEditOperation{
			UserID: user.ID, AccountID: owner.AccountID, ClientKey: "cat", DestinationChannelID: "98", TargetMessageID: targetMessageID,
			RequestPayload: `{"text":"replacement"}`, RequestFingerprint: fingerprint,
		})
		if err != nil {
			h.t.Fatalf("begin edit operation: %v", err)
		}
		return op
	}

	first := edit(11, "first")
	second := edit(11, "second")
	other := edit(12, "other")
	if err := enqueuer.EnqueueMessageEdit(ctx, first.PublicID, 9001, owner); err != nil {
		t.Fatalf("enqueue first edit: %v", err)
	}
	if err := enqueuer.EnqueueMessageEdit(ctx, second.PublicID, 9001, owner); err != nil {
		t.Fatalf("enqueue second edit: %v", err)
	}
	if err := enqueuer.EnqueueMessageEdit(ctx, other.PublicID, 9002, owner); err != nil {
		t.Fatalf("enqueue unrelated edit: %v", err)
	}

	claimed, ok, err := h.store.ClaimAutomationJob(ctx, channelstore.ClaimJobRequest{AccountID: h.owner.AccountID,
		Worker: "w1", Lease: time.Minute})
	if err != nil || !ok || claimed.EventID != first.PublicID {
		t.Fatalf("first claim = %+v, ok=%v err=%v; want first target edit", claimed, ok, err)
	}
	next, ok, err := h.store.ClaimAutomationJob(ctx, channelstore.ClaimJobRequest{AccountID: h.owner.AccountID,
		Worker: "w2", Lease: time.Minute})
	if err != nil || !ok || next.EventID != other.PublicID {
		t.Fatalf("while first target is held, claim = %+v ok=%v err=%v; want unrelated target", next, ok, err)
	}
	if err := h.store.CompleteAutomationJob(ctx, claimed.ClaimIdentity()); err != nil {
		t.Fatalf("complete first edit: %v", err)
	}
	if err := h.store.CompleteAutomationJob(ctx, next.ClaimIdentity()); err != nil {
		t.Fatalf("complete unrelated edit: %v", err)
	}
	last, ok, err := h.store.ClaimAutomationJob(ctx, channelstore.ClaimJobRequest{AccountID: h.owner.AccountID,
		Worker: "w3", Lease: time.Minute})
	if err != nil || !ok || last.EventID != second.PublicID {
		t.Fatalf("last claim = %+v ok=%v err=%v; want next edit of same target", last, ok, err)
	}
}

func TestChannelCopyJobsAreBoundToDestinationAccountAndResumeGeneration(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	source, err := h.store.RegisterForAccount(ctx, channelstore.Channel{
		AccountID: h.owner.AccountID, ClientKey: "official", ChannelID: 9020,
		PeerType: channelstore.PeerChannel, MembershipStatus: channelstore.StatusMember,
	})
	if err != nil {
		t.Fatalf("register copy source: %v", err)
	}
	destination, err := h.store.RegisterForAccount(ctx, channelstore.Channel{
		AccountID: h.owner.AccountID, ClientKey: "official", ChannelID: 902,
		PeerType: channelstore.PeerChannel, MembershipStatus: channelstore.StatusMember,
	})
	if err != nil {
		t.Fatalf("register copy destination: %v", err)
	}
	op, _, err := h.store.BeginChannelCopyOperation(ctx, channelstore.ChannelCopyOperation{
		UserID: h.owner.OwnerUserID, SourceAccountID: h.owner.AccountID,
		SourceLocalChannelID: source.ID, SourceChannelID: source.ChannelID,
		DestinationAccountID:      h.owner.AccountID,
		DestinationLocalChannelID: destination.ID, DestinationChannelID: destination.ChannelID,
		RangeJSON:            `{"kind":"message_ids","start_id":1}`,
		SnapshotMaxMessageID: 5, RequestFingerprint: "queue-copy-test",
	})
	if err != nil {
		t.Fatalf("begin copy operation: %v", err)
	}
	enqueuer := queue.NewEnqueuer(h.store, 4)
	if err := enqueuer.EnqueueChannelCopy(ctx, op.PublicID, 1, 902, h.owner); err != nil {
		t.Fatalf("enqueue copy: %v", err)
	}
	if _, found, err := h.store.PauseChannelCopyOperation(ctx, h.owner.OwnerUserID, op.PublicID); err != nil || !found {
		t.Fatalf("pause operation before resume: found=%v err=%v", found, err)
	}
	resumed, found, err := h.store.ResumeChannelCopyOperation(ctx, h.owner.OwnerUserID, op.PublicID)
	if err != nil || !found || resumed.RunNumber != 2 {
		t.Fatalf("resume operation: %#v found=%v err=%v", resumed, found, err)
	}
	if err := enqueuer.EnqueueChannelCopy(ctx, op.PublicID, 2, 902, h.owner); err != nil {
		t.Fatalf("enqueue resumed copy: %v", err)
	}
	first, ok, err := h.store.ClaimAutomationJob(ctx, channelstore.ClaimJobRequest{
		AccountID: h.owner.AccountID, Worker: "copy-worker-1", Lease: time.Minute,
	})
	if err != nil || !ok {
		t.Fatalf("claim first copy: ok=%v err=%v", ok, err)
	}
	if first.Kind != automation.JobTelegramChannelCopy || first.TargetID != 902 ||
		first.OwnerUserID != h.owner.OwnerUserID || first.AccountID != h.owner.AccountID ||
		first.EventID != op.PublicID+"#run-1" {
		t.Fatalf("first copy job = %#v", first)
	}
	if err := h.store.CompleteAutomationJob(ctx, first.ClaimIdentity()); err != nil {
		t.Fatal(err)
	}
	second, ok, err := h.store.ClaimAutomationJob(ctx, channelstore.ClaimJobRequest{
		AccountID: h.owner.AccountID, Worker: "copy-worker-2", Lease: time.Minute,
	})
	if err != nil || !ok || second.EventID != op.PublicID+"#run-2" {
		t.Fatalf("claim resumed copy: job=%#v ok=%v err=%v", second, ok, err)
	}
}

// A job whose kind this process does not handle must be put back untouched, not
// failed: another process may own it, and burning an attempt would be a lie
// about what happened.
func TestAnUnhandledJobKindIsReleasedUntouched(t *testing.T) {
	h := newHarness(t)
	job := h.enqueue(h.addEvent(1), automation.JobWorkflowRun, 1, 5)

	claimed, ok, err := h.store.ClaimAutomationJob(context.Background(),
		channelstore.ClaimJobRequest{AccountID: h.owner.AccountID,
			Worker: "webhooks-only", Lease: time.Minute})
	if err != nil || !ok {
		t.Fatalf("claim: ok=%v err=%v", ok, err)
	}
	if err := h.store.ReleaseAutomationJob(context.Background(), claimed.ClaimIdentity()); err != nil {
		t.Fatalf("release: %v", err)
	}

	got := h.job(job.ID)
	if got.Status != automation.JobPending {
		t.Fatalf("status = %q, want the job left pending for a process that owns it", got.Status)
	}
	if got.Attempt != 1 {
		t.Fatalf("attempt = %d, want the claim to have been spent but the job undamaged", got.Attempt)
	}
}

// Cancelling is for work an operator has decided should not run.
func TestACancelledJobIsNeverHandedOut(t *testing.T) {
	h := newHarness(t)
	job := h.enqueue(h.addEvent(1), automation.JobWebhookDelivery, 1, 5)

	status, err := h.store.CancelAutomationJob(context.Background(), job.ID)
	if err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if status != automation.JobCancelled {
		t.Fatalf("status = %q, want cancelled", status)
	}
	if _, ok, _ := h.store.ClaimAutomationJob(context.Background(),
		channelstore.ClaimJobRequest{AccountID: h.owner.AccountID,
			Worker: "w1", Lease: time.Minute}); ok {
		t.Fatal("a cancelled job was handed out")
	}
}

// The backoff grows and is capped, and a provider's own delay is preferred
// because a flood wait is the remote side telling us when to return.
func TestRetryDelayGrowsAndIsCapped(t *testing.T) {
	h := newHarness(t)
	cfg := testConfig()
	cfg.RetryDelay = 10 * time.Second
	cfg.MaxBackoff = 30 * time.Second
	runner := queue.New(h.store, nil, cfg, queue.WithClock(h.clock.Now))

	for _, tc := range []struct {
		attempt   int
		provider  time.Duration
		wantDelay time.Duration
	}{
		{attempt: 1, wantDelay: 10 * time.Second},
		{attempt: 2, wantDelay: 20 * time.Second},
		{attempt: 3, wantDelay: 30 * time.Second},                             // capped
		{attempt: 9, wantDelay: 30 * time.Second},                             // still capped
		{attempt: 1, provider: 90 * time.Second, wantDelay: 30 * time.Second}, // provider clamped
		{attempt: 1, provider: 5 * time.Second, wantDelay: 5 * time.Second},   // provider wins
	} {
		start := h.clock.Now()
		got := runner.NextAttempt(tc.attempt, tc.provider)
		if delay := got.Sub(start); delay != tc.wantDelay {
			t.Fatalf("attempt %d provider %s: delay = %s, want %s",
				tc.attempt, tc.provider, delay, tc.wantDelay)
		}
	}
}

// An unclassified failure is not proof that the remote side refused the
// request, so it must not automatically invoke the handler again.
func TestAnUntypedErrorIsNotAutomaticallyRetried(t *testing.T) {
	h := newHarness(t)
	eventID := h.addEvent(1)
	job := h.enqueue(eventID, automation.JobWebhookDelivery, 1, 2)

	handler := &recordingHandler{fn: func(automation.Job) error { return errors.New("something broke") }}
	cfg := testConfig()
	cfg.MaxAttempts = 2
	runner := queue.New(h.store,
		automation.JobHandlers{automation.JobWebhookDelivery: handler.handle},
		cfg, queue.WithClock(h.clock.Now), queue.WithWorkerName("w1"))

	claimed, ok, err := h.store.ClaimAutomationJob(context.Background(),
		channelstore.ClaimJobRequest{AccountID: h.owner.AccountID,
			Worker: "w1", Lease: time.Minute})
	if err != nil || !ok {
		t.Fatalf("claim: ok=%v err=%v", ok, err)
	}
	runner.Execute(context.Background(), "w1", claimed)

	got := h.job(job.ID)
	if got.Status != automation.JobFailed {
		t.Fatalf("status = %q, want failed without automatic retry", got.Status)
	}
	if got.LastErrorCode == "" {
		t.Fatal("the failure recorded no error code")
	}
	if _, ok, err := h.store.ClaimAutomationJob(context.Background(), channelstore.ClaimJobRequest{Worker: "w2", Lease: time.Minute}); err != nil || ok {
		t.Fatalf("unclassified result was replayed: ok=%v err=%v", ok, err)
	}
}

// A handler that returns nothing leaves no error behind.
func TestASuccessRecordsNoError(t *testing.T) {
	h := newHarness(t)
	eventID := h.addEvent(1)
	job := h.enqueue(eventID, automation.JobWebhookDelivery, 1, 5)

	handler := &recordingHandler{}
	runner := queue.New(h.store,
		automation.JobHandlers{automation.JobWebhookDelivery: handler.handle},
		testConfig(), queue.WithClock(h.clock.Now), queue.WithWorkerName("w1"))

	claimed, _, _ := h.store.ClaimAutomationJob(context.Background(),
		channelstore.ClaimJobRequest{AccountID: h.owner.AccountID,
			Worker: "w1", Lease: time.Minute})
	runner.Execute(context.Background(), "w1", claimed)

	got := h.job(job.ID)
	if got.Status != automation.JobSucceeded {
		t.Fatalf("status = %q, want succeeded", got.Status)
	}
	if got.LastErrorCode != "" || got.LastErrorMessage != "" {
		t.Fatalf("a success kept an error: %q %q", got.LastErrorCode, got.LastErrorMessage)
	}
}

// The enqueuer copies the budget onto the row, so changing the configuration
// later does not rewrite work already queued.
func TestTheEnqueuerCarriesItsOwnAttemptBudget(t *testing.T) {
	h := newHarness(t)
	eventID := h.addEvent(1)
	enqueuer := queue.NewEnqueuer(h.store, 7)

	if err := enqueuer.EnqueueWebhookDelivery(context.Background(), eventID, 3, h.owner); err != nil {
		t.Fatalf("EnqueueWebhookDelivery: %v", err)
	}
	if err := enqueuer.EnqueueWorkflowRun(context.Background(), eventID, 9, h.owner); err != nil {
		t.Fatalf("EnqueueWorkflowRun: %v", err)
	}

	jobs, err := h.store.AutomationJobs(context.Background(), channelstore.AutomationJobQuery{EventID: eventID})
	if err != nil {
		t.Fatalf("list jobs: %v", err)
	}
	if len(jobs) != 2 {
		t.Fatalf("queued %d jobs, want 2", len(jobs))
	}
	for _, job := range jobs {
		if job.MaxAttempts != 7 {
			t.Fatalf("job %d has max_attempts %d, want 7", job.ID, job.MaxAttempts)
		}
	}
}

// A crash leaves no in-memory truth to consult. Everything the queue knows is
// in the database, so a fresh process picks up exactly where the old one lost
// the thread.
func TestAQueueReloadsItsWorkFromTheDatabase(t *testing.T) {
	h := newHarness(t)
	eventID := h.addEvent(1)
	h.enqueue(eventID, automation.JobWebhookDelivery, 1, 5)

	// A second store over the same file stands in for the restarted process.
	reopened, err := channelstore.Open(h.path, channelstore.Options{Now: h.clock.Now})
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	defer func() { _ = reopened.Close() }()

	claimed, ok, err := reopened.ClaimAutomationJob(context.Background(),
		channelstore.ClaimJobRequest{Worker: "host/124/0", Lease: time.Minute})
	if err != nil || !ok {
		t.Fatalf("claim after restart: ok=%v err=%v", ok, err)
	}
	if claimed.TargetID != 1 {
		t.Fatalf("claimed target %d, want the queued work", claimed.TargetID)
	}
	if claimed.OwnerUserID != h.owner.OwnerUserID || claimed.AccountID != h.owner.AccountID {
		t.Fatalf("recovered job owner = (%d, %q), want (%d, %q)",
			claimed.OwnerUserID, claimed.AccountID, h.owner.OwnerUserID, h.owner.AccountID)
	}
}
