package scheduler

import (
	"context"
	"log"
	"time"

	"certlifecycle/internal/audit"
	"certlifecycle/internal/domain"
	"certlifecycle/internal/repository"
)

// Scanner periodically advances certificate lifecycle toward expiry and
// generates renewal plans for certificates inside their expiry window.
type Scanner struct {
	store    repository.Store
	leadDays int
}

// New builds a Scanner.
func New(store repository.Store, leadDays int) *Scanner {
	if leadDays <= 0 {
		leadDays = 30
	}
	return &Scanner{store: store, leadDays: leadDays}
}

// Run blocks until ctx is cancelled, scanning on each interval tick. Each tick
// is guarded by a claimed job so only one instance scans at a time.
func (s *Scanner) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			err := runWithLock(ctx, s.store, domain.JobExpiryScan, interval*2, s.scan)
			if err != nil {
				log.Printf("scheduler scan error: %v", err)
			}
		}
	}
}

// scan performs one expiry sweep.
func (s *Scanner) scan(ctx context.Context) error {
	now := time.Now().UTC()
	certs, err := s.store.ListExpiring(ctx, now.AddDate(0, 0, 365), []domain.CertStatus{domain.CertIssued, domain.CertActive, domain.CertExpiring})
	if err != nil {
		return err
	}
	for _, c := range certs {
		if err := s.process(ctx, c, now); err != nil {
			log.Printf("scheduler process cert %s error: %v", c.ID, err)
		}
	}
	return nil
}

func (s *Scanner) leadFor(ctx context.Context, c *domain.Certificate) int {
	d, err := s.store.GetDomainByID(ctx, c.DomainID)
	if err != nil {
		return s.leadDays
	}
	policies, err := s.store.ListPolicies(ctx)
	if err != nil {
		return s.leadDays
	}
	return domain.EffectiveLeadDays(policies, domain.PolicyKey{TeamName: d.OwnerTeam, DomainName: d.Name}, s.leadDays)
}

func (s *Scanner) strategyFor(ctx context.Context, c *domain.Certificate) string {
	d, err := s.store.GetDomainByID(ctx, c.DomainID)
	if err != nil {
		return "default"
	}
	policies, err := s.store.ListPolicies(ctx)
	if err != nil {
		return "default"
	}
	return domain.EffectiveStrategy(policies, domain.PolicyKey{TeamName: d.OwnerTeam, DomainName: d.Name}, "default")
}

func (s *Scanner) process(ctx context.Context, c *domain.Certificate, now time.Time) error {
	lead := s.leadFor(ctx, c)
	target, changed := domain.NextCertStatusFromTime(c.Status, c.NotBefore, c.NotAfter, now, domain.LeadWindowStart(c.NotAfter, lead))
	if changed && target != c.Status {
		if err := s.store.UpdateCertificateStatus(ctx, c.ID, c.Status, target); err != nil {
			return err
		}
		_ = s.store.AppendEvent(ctx, &domain.LifecycleEvent{
			ID:            audit.NewID(),
			CertificateID: c.ID,
			FromStatus:    c.Status,
			ToStatus:      target,
			EventType:     eventTypeFor(target),
			Actor:         "scheduler",
			OccurredAt:    now,
		})
		c.Status = target
	}
	// Generate renewal plan if within window and non-terminal.
	if c.Status == domain.CertExpiring || c.Status == domain.CertActive {
		if !now.Before(domain.LeadWindowStart(c.NotAfter, lead)) && !c.Status.Terminal() {
			return s.ensurePlan(ctx, c, now, lead)
		}
	}
	return nil
}

func (s *Scanner) ensurePlan(ctx context.Context, c *domain.Certificate, now time.Time, lead int) error {
	if _, err := s.store.GetRenewalPlanByCertID(ctx, c.ID); err == nil {
		return nil
	}
	rp := &domain.RenewalPlan{
		ID:            audit.NewID(),
		CertificateID: c.ID,
		WindowStart:   domain.LeadWindowStart(c.NotAfter, lead),
		DueAt:         c.NotAfter,
		Status:        domain.PlanPending,
		Strategy:      s.strategyFor(ctx, c),
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := s.store.CreateRenewalPlan(ctx, rp); err == repository.ErrConflict {
		return nil
	} else {
		return err
	}
}

func eventTypeFor(s domain.CertStatus) domain.EventType {
	switch s {
	case domain.CertActive:
		return domain.EventActivated
	case domain.CertExpiring:
		return domain.EventExpiring
	case domain.CertExpired:
		return domain.EventExpired
	default:
		return domain.EventIssued
	}
}
