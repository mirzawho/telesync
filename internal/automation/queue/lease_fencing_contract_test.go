package queue_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mirza/telesync/internal/automation"
	"github.com/mirza/telesync/internal/channelstore"
)

// The execution identity is separate from the reusable worker-slot name.
func identity(job channelstore.AutomationJob) automation.ClaimIdentity {
	return automation.ClaimIdentity{JobID: job.ID, Token: job.LeaseToken, Generation: job.LeaseGeneration}
}

func claimLease(t *testing.T, h *harness, worker string, lease time.Duration) channelstore.AutomationJob {
	t.Helper()
	job, ok, err := h.store.ClaimAutomationJob(context.Background(), channelstore.ClaimJobRequest{Worker: worker, Lease: lease})
	if err != nil || !ok {
		t.Fatalf("claim: ok=%v err=%v", ok, err)
	}
	return job
}

func TestContractSuccessfulLeaseRenewal(t *testing.T) {
	h := newHarness(t)
	want := h.enqueue(h.addEvent(601), automation.JobWorkflowRun, 601, 5)
	job := claimLease(t, h, "slot", time.Minute)
	if job.ID != want.ID || job.LockedUntil == nil {
		t.Fatalf("claim = %+v", job)
	}
	oldExpiry, fence := *job.LockedUntil, identity(job)
	h.clock.Advance(30 * time.Second)
	if err := h.store.RenewAutomationJob(context.Background(), fence, time.Minute); err != nil {
		t.Fatalf("renew: %v", err)
	}
	renewed := h.job(job.ID)
	if renewed.LockedUntil == nil || !renewed.LockedUntil.After(oldExpiry) || identity(renewed) != fence {
		t.Fatalf("renewed claim = %+v", renewed)
	}
	h.clock.Advance(40 * time.Second)
	if _, ok, err := h.store.ClaimAutomationJob(context.Background(), channelstore.ClaimJobRequest{Worker: "other", Lease: time.Minute}); err != nil || ok {
		t.Fatalf("competing claim: ok=%v err=%v", ok, err)
	}
	if err := h.store.CompleteAutomationJob(context.Background(), fence); err != nil {
		t.Fatalf("complete renewed claim: %v", err)
	}
}

func TestContractStaleLeaseRenewal(t *testing.T) {
	h := newHarness(t)
	h.enqueue(h.addEvent(602), automation.JobWorkflowRun, 602, 5)
	first := claimLease(t, h, "slot", time.Minute)
	old := identity(first)
	if err := h.store.ReleaseAutomationJob(context.Background(), old); err != nil {
		t.Fatal(err)
	}
	second := claimLease(t, h, "slot", time.Minute)
	current := identity(second)
	before := *second.LockedUntil
	for name, fence := range map[string]automation.ClaimIdentity{
		"old token":        old,
		"wrong generation": {JobID: current.JobID, Token: current.Token, Generation: current.Generation + 1},
	} {
		t.Run(name, func(t *testing.T) {
			if err := h.store.RenewAutomationJob(context.Background(), fence, time.Minute); !errors.Is(err, channelstore.ErrAutomationJobNotClaimed) {
				t.Fatalf("renew = %v", err)
			}
		})
	}
	if got := h.job(second.ID); got.LockedUntil == nil || !got.LockedUntil.Equal(before) {
		t.Fatalf("rejected renewal changed lease: %+v", got)
	}
	h.clock.Advance(2 * time.Minute)
	if err := h.store.RenewAutomationJob(context.Background(), current, time.Minute); !errors.Is(err, channelstore.ErrAutomationJobNotClaimed) {
		t.Fatalf("expired renewal = %v", err)
	}
	if got := h.job(second.ID); got.LockedUntil == nil || !got.LockedUntil.Equal(before) {
		t.Fatalf("expired renewal changed lease: %+v", got)
	}
}

func TestContractSameNameClaimIdentity(t *testing.T) {
	h := newHarness(t)
	h.enqueue(h.addEvent(603), automation.JobWorkflowRun, 603, 5)
	first := claimLease(t, h, "slot", time.Minute)
	old := identity(first)
	if err := h.store.ReleaseAutomationJob(context.Background(), old); err != nil {
		t.Fatal(err)
	}
	second := claimLease(t, h, "slot", time.Minute)
	current := identity(second)
	if current.Token == old.Token || current.Token == "" || current.Generation <= old.Generation {
		t.Fatal("same-name claims did not receive distinct fenced identities")
	}
	if err := h.store.RenewAutomationJob(context.Background(), old, time.Minute); !errors.Is(err, channelstore.ErrAutomationJobNotClaimed) {
		t.Fatalf("stale renew: %v", err)
	}
	if err := h.store.CompleteAutomationJob(context.Background(), old); !errors.Is(err, channelstore.ErrAutomationJobNotClaimed) {
		t.Fatalf("stale completion: %v", err)
	}
	if _, err := h.store.RecordAutomationJobFailure(context.Background(), old, automation.JobError{Code: "stale"}, true, h.clock.Now()); !errors.Is(err, channelstore.ErrAutomationJobNotClaimed) {
		t.Fatalf("stale failure: %v", err)
	}
	if err := h.store.ReleaseAutomationJob(context.Background(), old); !errors.Is(err, channelstore.ErrAutomationJobNotClaimed) {
		t.Fatalf("stale release: %v", err)
	}
	if err := h.store.CompleteAutomationJob(context.Background(), current); err != nil {
		t.Fatalf("current completion: %v", err)
	}
}

func TestContractSafeReleaseAndReclaim(t *testing.T) {
	h := newHarness(t)
	h.enqueue(h.addEvent(604), automation.JobWorkflowRun, 604, 5)
	old := identity(claimLease(t, h, "first", time.Minute))
	if err := h.store.ReleaseAutomationJob(context.Background(), old); err != nil {
		t.Fatal(err)
	}
	current := identity(claimLease(t, h, "second", time.Minute))
	if current.Token == old.Token || current.Generation <= old.Generation {
		t.Fatal("reclaimed work reused its execution identity")
	}
	if err := h.store.CompleteAutomationJob(context.Background(), old); !errors.Is(err, channelstore.ErrAutomationJobNotClaimed) {
		t.Fatalf("released claim completed: %v", err)
	}
	h.clock.Advance(2 * time.Minute)
	if err := h.store.ReleaseAutomationJob(context.Background(), current); !errors.Is(err, channelstore.ErrAutomationJobNotClaimed) {
		t.Fatalf("expired release: %v", err)
	}
	if _, ok, err := h.store.ClaimAutomationJob(context.Background(), channelstore.ClaimJobRequest{Worker: "third", Lease: time.Minute}); err != nil || ok {
		t.Fatalf("uncertain job was replayed: ok=%v err=%v", ok, err)
	}
}

func TestContractQuarantineSurvivesRestart(t *testing.T) {
	h := newHarness(t)
	event := h.addEvent(605)
	job := h.enqueue(event, automation.JobWorkflowRun, 605, 5)
	claimLease(t, h, "first", time.Minute)
	h.clock.Advance(2 * time.Minute)
	if _, ok, err := h.store.ClaimAutomationJob(context.Background(), channelstore.ClaimJobRequest{Worker: "second", Lease: time.Minute}); err != nil || ok {
		t.Fatalf("uncertain job claimed: ok=%v err=%v", ok, err)
	}
	before := h.job(job.ID)
	if before.Status != automation.JobFailed || before.LastErrorCode != "ownership_outcome_unknown" {
		t.Fatalf("quarantine = %+v", before)
	}
	if err := h.store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := channelstore.Open(h.path, channelstore.Options{Now: h.clock.Now})
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	after, ok, err := reopened.AutomationJob(context.Background(), job.ID)
	if err != nil || !ok || after.LastErrorCode != before.LastErrorCode || after.Attempt != before.Attempt {
		t.Fatalf("reopened job = %+v, ok=%v, err=%v", after, ok, err)
	}
	if _, ok, err := reopened.ClaimAutomationJob(context.Background(), channelstore.ClaimJobRequest{Worker: "third", Lease: time.Minute}); err != nil || ok {
		t.Fatalf("restart replay: ok=%v err=%v", ok, err)
	}
	if _, _, err := reopened.ReopenAutomationJob(context.Background(), channelstore.ReopenJobRequest{
		EventID: event, Kind: automation.JobWorkflowRun, TargetID: 605, Owner: h.owner,
	}); err == nil {
		t.Fatal("uncertain job reopened without reconciliation")
	}
}
