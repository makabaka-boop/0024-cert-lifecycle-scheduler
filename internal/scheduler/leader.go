package scheduler

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"certlifecycle/internal/domain"
	"certlifecycle/internal/repository"
)

// instanceID returns a unique id for this process instance.
func instanceID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// runWithLock wraps a periodic task in a claimed job so concurrent instances
// do not duplicate work. fn only executes after the lease is acquired.
func runWithLock(ctx context.Context, store repository.Store, kind domain.JobKind, lease time.Duration, fn func(ctx context.Context) error) error {
	job, err := store.ClaimJob(ctx, kind, instanceID(), time.Now().UTC().Add(lease))
	if err != nil {
		if err == repository.ErrConflict {
			return nil // another instance holds the lease
		}
		return err
	}
	runErr := fn(ctx)
	if err := store.CompleteJob(ctx, job.ID, errString(runErr)); err != nil {
		return fmt.Errorf("complete job: %w", err)
	}
	return runErr
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

type batchResult[T any] struct {
	item T
	err  error
}

func runBatch[T any](ctx context.Context, items []T, fn func(context.Context, T) error) []batchResult[T] {
	results := make(chan batchResult[T], len(items))
	start := make(chan struct{})
	var wg sync.WaitGroup

	for _, item := range items {
		wg.Add(1)
		go func(item T) {
			defer wg.Done()
			<-start
			if err := fn(ctx, item); err != nil {
				results <- batchResult[T]{item: item, err: err}
			}
		}(item)
	}

	close(results)
	close(start)
	wg.Wait()

	completed := make([]batchResult[T], 0, len(results))
	for result := range results {
		completed = append(completed, result)
	}
	return completed
}
