package service

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"certlifecycle/internal/domain"
	"certlifecycle/internal/repository"
)

// concurrentRenewalStore models the uniqueness guarantee of persistent
// storage while forcing the first two lookups to observe the same missing
// plan. This puts both service calls past their initial read before either can
// create a plan.
type concurrentRenewalStore struct {
	*memStore

	mu                  sync.Mutex
	initialLookupsReady chan struct{}
	lookupCalls         int
	initialMisses       int
	createCalls         int
	persistedPlans      map[string]*domain.RenewalPlan
}

func newConcurrentRenewalStore(base *memStore) *concurrentRenewalStore {
	return &concurrentRenewalStore{
		memStore:            base,
		initialLookupsReady: make(chan struct{}),
		persistedPlans:      make(map[string]*domain.RenewalPlan),
	}
}

func (s *concurrentRenewalStore) GetRenewalPlanByCertID(ctx context.Context, certID string) (*domain.RenewalPlan, error) {
	s.mu.Lock()
	s.lookupCalls++
	if s.initialMisses < 2 {
		s.initialMisses++
		if s.initialMisses == 2 {
			close(s.initialLookupsReady)
		}
		ready := s.initialLookupsReady
		s.mu.Unlock()

		select {
		case <-ready:
			return nil, repository.ErrNotFound
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	rp, ok := s.persistedPlans[certID]
	s.mu.Unlock()
	if !ok {
		return nil, repository.ErrNotFound
	}
	copy := *rp
	return &copy, nil
}

func (s *concurrentRenewalStore) CreateRenewalPlan(_ context.Context, rp *domain.RenewalPlan) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.createCalls++
	if _, exists := s.persistedPlans[rp.CertificateID]; exists {
		return repository.ErrConflict
	}
	copy := *rp
	s.persistedPlans[rp.CertificateID] = &copy
	return nil
}

func (s *concurrentRenewalStore) evidence(certID string) (lookups, misses, creates, records int, persistedID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if rp, ok := s.persistedPlans[certID]; ok {
		persistedID = rp.ID
	}
	return s.lookupCalls, s.initialMisses, s.createCalls, len(s.persistedPlans), persistedID
}

type concurrentRenewalResult struct {
	plan *domain.RenewalPlan
	err  error
}

func renewalResultEvidence(r concurrentRenewalResult) (status, planID string) {
	if r.err != nil {
		if errors.Is(r.err, repository.ErrConflict) {
			return "conflict", ""
		}
		return fmt.Sprintf("error(%v)", r.err), ""
	}
	if r.plan == nil {
		return "success(nil-plan)", ""
	}
	return fmt.Sprintf("success(%s)", r.plan.Status), r.plan.ID
}

func TestGetRenewalPlanConcurrentResponsesReferencePersistedPlan(t *testing.T) {
	base := newMemStore()
	now := time.Now().UTC()
	base.domains["d1"] = &domain.Domain{
		ID:        "d1",
		Name:      "example.com",
		OwnerTeam: "team",
		CreatedAt: now,
		UpdatedAt: now,
	}
	seedCert(t, base, "cert-concurrent-renewal", domain.CertActive, now.Add(5*24*time.Hour))

	store := newConcurrentRenewalStore(base)
	svc := New(store, validationForTest(), auditForTest(base), 30)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	start := make(chan struct{})
	var ready sync.WaitGroup
	var done sync.WaitGroup
	ready.Add(2)
	done.Add(2)
	results := make([]concurrentRenewalResult, 2)
	for i := range results {
		i := i
		go func() {
			defer done.Done()
			ready.Done()
			<-start
			results[i].plan, results[i].err = svc.GetRenewalPlan(ctx, "cert-concurrent-renewal")
		}()
	}
	ready.Wait()
	close(start)
	done.Wait()

	followUp, followUpErr := svc.GetRenewalPlan(ctx, "cert-concurrent-renewal")
	lookups, misses, creates, records, persistedID := store.evidence("cert-concurrent-renewal")
	status1, id1 := renewalResultEvidence(results[0])
	status2, id2 := renewalResultEvidence(results[1])
	followUpID := ""
	if followUp != nil {
		followUpID = followUp.ID
	}
	t.Logf("renewal concurrency evidence: response1_status=%s response1_plan_id=%q response2_status=%s response2_plan_id=%q follow_up_plan_id=%q persisted_plan_id=%q record_count=%d initial_misses=%d create_calls=%d lookup_calls=%d",
		status1, id1, status2, id2, followUpID, persistedID, records, misses, creates, lookups)

	if misses != 2 {
		t.Errorf("controlled interleaving observed %d initial misses, want 2", misses)
	}
	if creates < 1 || creates > 2 {
		t.Errorf("create call count = %d, want 1 or 2", creates)
	}
	if records != 1 {
		t.Errorf("persisted renewal plan record count = %d, want 1", records)
	}
	if followUpErr != nil {
		t.Errorf("follow-up renewal plan query failed: %v", followUpErr)
	} else if followUp == nil {
		t.Error("follow-up renewal plan query returned a nil plan")
	} else if followUp.ID != persistedID {
		t.Errorf("follow-up plan ID %q does not match persisted plan ID %q", followUp.ID, persistedID)
	}

	successes := 0
	for i, result := range results {
		if result.err != nil {
			if !errors.Is(result.err, repository.ErrConflict) {
				t.Errorf("response %d error = %v, want an errors.Is-compatible concurrency conflict", i+1, result.err)
			}
			if result.plan != nil {
				t.Errorf("response %d returned plan ID %q together with a conflict", i+1, result.plan.ID)
			}
			continue
		}
		successes++
		if result.plan == nil {
			t.Errorf("response %d reported success with a nil plan", i+1)
			continue
		}
		if result.plan.Status != domain.PlanPending {
			t.Errorf("response %d plan status = %s, want %s", i+1, result.plan.Status, domain.PlanPending)
		}
		if result.plan.ID != persistedID {
			t.Errorf("response %d succeeded with non-persisted plan ID %q; authoritative plan ID is %q", i+1, result.plan.ID, persistedID)
		}
	}
	if successes == 0 {
		t.Error("both concurrent requests reported conflict; want at least one successful authoritative response")
	}
	if successes == 2 && id1 != id2 {
		t.Errorf("both requests succeeded with different plan IDs: %q and %q", id1, id2)
	}
}
