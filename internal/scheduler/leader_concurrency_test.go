package scheduler

import (
	"context"
	"sync"
	"testing"
	"time"

	"certlifecycle/internal/domain"
	"certlifecycle/internal/repository"
)

type renewalLeaseStore struct {
	repository.Store

	mu              sync.Mutex
	claimCalls      int
	completeCalls   int
	planCreateCalls map[string]int
	activeJob       *domain.Job
}

func newRenewalLeaseStore() *renewalLeaseStore {
	now := time.Now().UTC()
	return &renewalLeaseStore{
		planCreateCalls: make(map[string]int),
		activeJob: &domain.Job{
			ID:        "renewal-scan-lease",
			Kind:      domain.JobKind("certificate-renewal-scan"),
			Status:    domain.JobRunning,
			ClaimedBy: "first-instance",
			LockUntil: now.Add(time.Minute),
			CreatedAt: now,
			UpdatedAt: now,
		},
	}
}

func (s *renewalLeaseStore) ClaimJob(context.Context, domain.JobKind, string, time.Time) (*domain.Job, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.claimCalls++
	if s.claimCalls == 1 {
		return s.activeJob, nil
	}
	return s.activeJob, repository.ErrConflict
}

func (s *renewalLeaseStore) CompleteJob(context.Context, string, string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.completeCalls++
	return nil
}

func (s *renewalLeaseStore) createRenewalPlan(certificateID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.planCreateCalls[certificateID]++
}

func (s *renewalLeaseStore) counts(certificateID string) (claims, completes, creates int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.claimCalls, s.completeCalls, s.planCreateCalls[certificateID]
}

func TestRunWithLock_ActiveLeasePreventsSecondRenewalScan(t *testing.T) {
	t.Parallel()

	const certificateID = "certificate-in-renewal-window-without-plan"
	store := newRenewalLeaseStore()
	kind := domain.JobKind("certificate-renewal-scan")
	releaseFirstScan := make(chan struct{})
	firstScanStarted := make(chan struct{})
	secondScanStarted := make(chan struct{})
	firstDone := make(chan error, 1)
	secondDone := make(chan error, 1)

	go func() {
		firstDone <- runWithLock(context.Background(), store, kind, time.Minute, func(context.Context) error {
			close(firstScanStarted)
			<-releaseFirstScan
			store.createRenewalPlan(certificateID)
			return nil
		})
	}()

	<-firstScanStarted

	go func() {
		secondDone <- runWithLock(context.Background(), store, kind, time.Minute, func(context.Context) error {
			close(secondScanStarted)
			store.createRenewalPlan(certificateID)
			return nil
		})
	}()

	secondParticipated := false
	select {
	case <-secondScanStarted:
		secondParticipated = true
	case err := <-secondDone:
		if err != nil {
			t.Fatalf("second scan returned an unexpected error while the first lease was active: %v", err)
		}
	case <-time.After(time.Second):
		close(releaseFirstScan)
		t.Fatal("second scan neither skipped the active lease nor entered its scan callback")
	}

	close(releaseFirstScan)
	if err := <-firstDone; err != nil {
		t.Fatalf("first scan failed: %v", err)
	}
	if secondParticipated {
		if err := <-secondDone; err != nil {
			t.Fatalf("second scan failed after entering with an active lease: %v", err)
		}
	}

	claims, completes, creates := store.counts(certificateID)
	if claims != 2 {
		t.Fatalf("claim attempts = %d, want 2", claims)
	}
	if secondParticipated {
		t.Errorf("second instance entered the renewal scan while the first instance's lease was still active")
	}
	if creates != 1 {
		t.Errorf("renewal plan create calls for %q = %d, want 1", certificateID, creates)
	}
	if completes != 1 {
		t.Errorf("completed renewal scan jobs = %d, want 1", completes)
	}
}
