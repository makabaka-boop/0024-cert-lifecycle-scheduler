package scheduler

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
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
			if job == nil {
				return nil // another instance holds the lease
			}
		} else {
			return err
		}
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
