package service

import (
	"context"
	"sync"
	"testing"
)

func TestCreateDomainWithSequentialCancelledContexts(t *testing.T) {
	svc, store := testService(t)
	delete(store.domains, "d1")

	firstCtx, cancelFirst := context.WithCancel(context.Background())
	cancelFirst()
	secondCtx, cancelSecond := context.WithCancel(context.Background())
	cancelSecond()

	type createResult struct {
		name string
		err  error
	}

	startFirst := make(chan struct{})
	firstFinished := make(chan struct{})
	results := make(chan createResult, 2)

	var calls sync.WaitGroup
	calls.Add(2)
	go func() {
		defer calls.Done()
		<-startFirst
		d, err := svc.CreateDomain(firstCtx, "first.example.com", "platform", "first cancelled request", "tester", "request-1")
		if d == nil {
			results <- createResult{err: err}
		} else {
			results <- createResult{name: d.Name, err: err}
		}
		close(firstFinished)
	}()
	go func() {
		defer calls.Done()
		<-firstFinished
		d, err := svc.CreateDomain(secondCtx, "second.example.com", "platform", "second cancelled request", "tester", "request-2")
		if d == nil {
			results <- createResult{err: err}
		} else {
			results <- createResult{name: d.Name, err: err}
		}
	}()

	close(startFirst)
	calls.Wait()
	close(results)

	got := make([]createResult, 0, 2)
	for result := range results {
		got = append(got, result)
	}
	if len(got) != 2 {
		t.Fatalf("CreateDomain completed %d calls, want 2", len(got))
	}
	for i, result := range got {
		if result.err != nil {
			t.Fatalf("CreateDomain call %d returned error: %v", i+1, result.err)
		}
	}
	if got[0].name != "first.example.com" || got[1].name != "second.example.com" {
		t.Fatalf("CreateDomain returned names %q then %q", got[0].name, got[1].name)
	}

	for _, name := range []string{"first.example.com", "second.example.com"} {
		persisted, err := svc.Store().GetDomainByName(context.Background(), name)
		if err != nil {
			t.Fatalf("persisted domain %q was not queryable: %v", name, err)
		}
		if persisted.Name != name {
			t.Fatalf("persisted domain name = %q, want %q", persisted.Name, name)
		}
	}
	if len(store.domains) != 2 {
		t.Fatalf("persisted domain record count = %d, want 2", len(store.domains))
	}
}
