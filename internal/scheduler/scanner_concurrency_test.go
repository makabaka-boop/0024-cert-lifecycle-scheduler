package scheduler_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"certlifecycle/internal/domain"
	"certlifecycle/internal/repository"
	"certlifecycle/internal/scheduler"
)

var errFixtureNotFound = errors.New("fixture: not found")

type blockingPlanStore struct {
	repository.Store

	certificate *domain.Certificate
	entered     chan struct{}
	release     chan struct{}

	mu                  sync.Mutex
	plan                *domain.RenewalPlan
	createCalls         int
	activeCreates       int
	maxConcurrentCreate int
	nextJob             int
}

func newBlockingPlanStore(cert *domain.Certificate) *blockingPlanStore {
	return &blockingPlanStore{
		certificate: cert,
		entered:     make(chan struct{}, 2),
		release:     make(chan struct{}),
	}
}

func (s *blockingPlanStore) ClaimJob(_ context.Context, kind domain.JobKind, owner string, leaseUntil time.Time) (*domain.Job, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextJob++
	return &domain.Job{}, nil
}

func (s *blockingPlanStore) CompleteJob(context.Context, string, string) error {
	return nil
}

func (s *blockingPlanStore) ListExpiring(ctx context.Context, _ time.Time, _ []domain.CertStatus) ([]*domain.Certificate, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return []*domain.Certificate{s.certificate}, nil
}

func (s *blockingPlanStore) GetDomainByID(context.Context, string) (*domain.Domain, error) {
	return nil, errFixtureNotFound
}

func (s *blockingPlanStore) GetRenewalPlanByCertID(ctx context.Context, _ string) (*domain.RenewalPlan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.plan != nil {
		return s.plan, nil
	}
	if err := ctx.Err(); err != nil {
		return &domain.RenewalPlan{}, nil
	}
	return nil, errFixtureNotFound
}

func (s *blockingPlanStore) CreateRenewalPlan(_ context.Context, plan *domain.RenewalPlan) error {
	s.mu.Lock()
	s.createCalls++
	s.activeCreates++
	if s.activeCreates > s.maxConcurrentCreate {
		s.maxConcurrentCreate = s.activeCreates
	}
	s.mu.Unlock()

	select {
	case s.entered <- struct{}{}:
	default:
	}
	<-s.release

	s.mu.Lock()
	s.plan = plan
	s.activeCreates--
	s.mu.Unlock()
	return nil
}

func (s *blockingPlanStore) snapshot() (calls, active, maxConcurrent int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.createCalls, s.activeCreates, s.maxConcurrentCreate
}

func TestScannerRunDoesNotCreateRenewalPlanTwiceConcurrentlyForCertificate(t *testing.T) {
	now := time.Now().UTC()
	store := newBlockingPlanStore(&domain.Certificate{
		ID:        "cert-in-renewal-window",
		DomainID:  "domain-1",
		Status:    domain.CertExpiring,
		NotBefore: now.Add(-60 * 24 * time.Hour),
		NotAfter:  now.Add(7 * 24 * time.Hour),
	})

	ctx, cancel := context.WithCancel(context.Background())
	runDone := make(chan struct{})
	go func() {
		defer close(runDone)
		scheduler.New(store, 30).Run(ctx, 10*time.Millisecond)
	}()

	select {
	case <-store.entered:
	case <-time.After(2 * time.Second):
		cancel()
		close(store.release)
		<-runDone
		t.Fatal("scheduler did not enter the first renewal-plan creation")
	}

	secondEntered := false
	select {
	case <-store.entered:
		secondEntered = true
	case <-time.After(250 * time.Millisecond):
	}
	calls, active, maxConcurrent := store.snapshot()

	cancel()
	close(store.release)
	select {
	case <-runDone:
	case <-time.After(2 * time.Second):
		t.Fatal("scheduler Run did not stop after cancellation")
	}
	// Let scans already dispatched by Run observe cancellation or the stored plan.
	<-time.After(50 * time.Millisecond)

	if secondEntered || calls != 1 || active != 1 || maxConcurrent != 1 {
		t.Fatalf("same certificate entered renewal-plan creation concurrently: second entered=%t, calls before release=%d, active=%d, max simultaneous=%d; want false, 1, 1, 1", secondEntered, calls, active, maxConcurrent)
	}
}
