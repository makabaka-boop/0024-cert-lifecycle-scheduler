package scheduler_test

import (
	"bytes"
	"context"
	"log"
	"strings"
	"sync"
	"testing"
	"time"

	"certlifecycle/internal/domain"
	"certlifecycle/internal/repository"
	"certlifecycle/internal/scheduler"
)

type singlePendingNotificationStore struct {
	repository.Store

	pending      []*domain.Notification
	queryEntered chan struct{}
	releaseQuery chan struct{}

	mu          sync.Mutex
	queryCalls  int
	queryLimit  int
	updateCalls int
}

func (s *singlePendingNotificationStore) ListPendingNotifications(_ context.Context, limit int) ([]*domain.Notification, error) {
	s.mu.Lock()
	s.queryCalls++
	s.queryLimit = limit
	s.mu.Unlock()

	close(s.queryEntered)
	<-s.releaseQuery
	return s.pending, nil
}

func (s *singlePendingNotificationStore) UpdateNotification(_ context.Context, _ *domain.Notification) error {
	s.mu.Lock()
	s.updateCalls++
	s.mu.Unlock()
	return nil
}

func (s *singlePendingNotificationStore) calls() (queryCalls, queryLimit, updateCalls int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.queryCalls, s.queryLimit, s.updateCalls
}

func TestNotifierDispatchMalformedRecipientReturnsNormally(t *testing.T) {
	store := &singlePendingNotificationStore{
		pending: []*domain.Notification{{
			Recipient: "http://[::1",
		}},
		queryEntered: make(chan struct{}),
		releaseQuery: make(chan struct{}),
	}
	notifier := scheduler.NewNotifier(store)

	var logs bytes.Buffer
	previousOutput := log.Writer()
	previousFlags := log.Flags()
	previousPrefix := log.Prefix()
	log.SetOutput(&logs)
	log.SetFlags(0)
	log.SetPrefix("")
	defer func() {
		log.SetOutput(previousOutput)
		log.SetFlags(previousFlags)
		log.SetPrefix(previousPrefix)
	}()

	errCh := make(chan error, 1)
	var dispatchWG sync.WaitGroup
	dispatchWG.Add(1)
	go func() {
		defer dispatchWG.Done()
		errCh <- notifier.Dispatch(context.Background(), 1)
	}()

	select {
	case <-store.queryEntered:
	case <-time.After(2 * time.Second):
		t.Fatal("pending notification query was not reached")
	}

	queryCalls, queryLimit, _ := store.calls()
	if queryCalls != 1 {
		t.Fatalf("pending notification query calls = %d, want 1", queryCalls)
	}
	if queryLimit != 1 {
		t.Fatalf("pending notification query limit = %d, want 1", queryLimit)
	}
	close(store.releaseQuery)

	dispatchDone := make(chan struct{})
	go func() {
		dispatchWG.Wait()
		close(dispatchDone)
	}()

	select {
	case <-dispatchDone:
	case <-time.After(2 * time.Second):
		t.Fatal("Dispatch did not return after the malformed notification was released")
	}

	if err := <-errCh; err != nil {
		t.Fatalf("Dispatch returned error for an individual delivery failure: %v", err)
	}

	queryCalls, queryLimit, updateCalls := store.calls()
	if queryCalls != 1 || queryLimit != 1 {
		t.Fatalf("pending notification query = (%d calls, limit %d), want (1 call, limit 1)", queryCalls, queryLimit)
	}
	if updateCalls != 0 {
		t.Fatalf("notification updates = %d, want 0 when request construction fails", updateCalls)
	}

	logLines := strings.Split(strings.TrimSpace(logs.String()), "\n")
	if len(logLines) != 1 {
		t.Fatalf("delivery log lines = %d, want exactly 1; logs: %q", len(logLines), logs.String())
	}
	if !strings.Contains(logLines[0], "delivery error:") {
		t.Fatalf("delivery log does not identify the delivery error: %q", logLines[0])
	}
	if !strings.Contains(logLines[0], "missing ']' in host") {
		t.Fatalf("delivery log does not preserve the malformed-recipient error: %q", logLines[0])
	}
}
