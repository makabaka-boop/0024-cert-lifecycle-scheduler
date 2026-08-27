package service

import (
	"context"
	"errors"
	"sync"
	"testing"

	"certlifecycle/internal/audit"
	"certlifecycle/internal/domain"
	"certlifecycle/internal/repository"
)

var errAPIKeyAuditPersistence = errors.New("controlled audit persistence failure")

type apiKeyAuditErrorStore struct {
	repository.Store

	createStarted chan *domain.APIKey
	allowCreate   chan struct{}
	appendStarted chan *domain.AuditLog
	allowAppend   chan struct{}

	mu          sync.Mutex
	createCalls int
	appendCalls int
}

func (s *apiKeyAuditErrorStore) CreateAPIKey(_ context.Context, key *domain.APIKey) error {
	s.mu.Lock()
	s.createCalls++
	s.mu.Unlock()
	s.createStarted <- key
	<-s.allowCreate
	return nil
}

func (s *apiKeyAuditErrorStore) AppendAudit(_ context.Context, entry *domain.AuditLog) error {
	s.mu.Lock()
	s.appendCalls++
	s.mu.Unlock()
	s.appendStarted <- entry
	<-s.allowAppend
	return errAPIKeyAuditPersistence
}

func TestProvisionAPIKeyAuditErrorPreservesBusinessSuccess(t *testing.T) {
	store := &apiKeyAuditErrorStore{
		createStarted: make(chan *domain.APIKey, 1),
		allowCreate:   make(chan struct{}),
		appendStarted: make(chan *domain.AuditLog, 1),
		allowAppend:   make(chan struct{}),
	}
	svc := &Service{store: store, auditor: audit.New(store)}

	type provisionResult struct {
		key *domain.APIKey
		raw string
		err error
	}
	result := make(chan provisionResult, 1)
	go func() {
		key, raw, err := svc.ProvisionAPIKey(context.Background(), "release-bot", "operator@example.com")
		result <- provisionResult{key: key, raw: raw, err: err}
	}()

	persisted := <-store.createStarted
	if persisted.Name != "release-bot" || persisted.Operator != "operator@example.com" || !persisted.Enabled {
		t.Errorf("unexpected API key passed to CreateAPIKey: %+v", persisted)
	}
	select {
	case <-store.appendStarted:
		t.Fatal("audit append started before CreateAPIKey returned")
	default:
	}
	close(store.allowCreate)

	entry := <-store.appendStarted
	if entry.EntityType != "api_key" || entry.EntityID != persisted.ID || entry.Action != "created" {
		t.Errorf("unexpected audit entry: %+v", entry)
	}
	if entry.Operator != "operator@example.com" {
		t.Errorf("unexpected audit operator %q", entry.Operator)
	}
	select {
	case got := <-result:
		t.Fatalf("ProvisionAPIKey returned before synchronous audit append completed: %+v", got)
	default:
	}
	close(store.allowAppend)

	got := <-result
	if got.err != nil {
		t.Fatalf("audit persistence error changed business result: %v", got.err)
	}
	if got.key != persisted {
		t.Fatalf("returned key %p differs from persisted key %p", got.key, persisted)
	}
	if len(got.raw) != 48 {
		t.Errorf("plaintext API key length = %d, want 48", len(got.raw))
	}

	store.mu.Lock()
	createCalls, appendCalls := store.createCalls, store.appendCalls
	store.mu.Unlock()
	if createCalls != 1 || appendCalls != 1 {
		t.Fatalf("CreateAPIKey calls = %d, AppendAudit calls = %d; want exactly one each", createCalls, appendCalls)
	}
}
