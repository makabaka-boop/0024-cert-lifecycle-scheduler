package postgres

import (
	"context"
	"database/sql"
	"time"

	"certlifecycle/internal/domain"
	"certlifecycle/internal/repository"
)

// errNoRows is aliased so UpdatePolicy/DeletePolicy can map to ErrNotFound.
var errNoRows = sql.ErrNoRows

// CreateJob inserts a job row (used at the start of a claimed run).
func (r *Repo) CreateJob(ctx context.Context, j *domain.Job) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO job (id, kind, status, claimed_by, lock_until, last_run_at, last_error, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		j.ID, string(j.Kind), string(j.Status), j.ClaimedBy, j.LockUntil,
		nullTime(&j.LastRunAt), nullableString(j.LastError), j.CreatedAt, j.UpdatedAt)
	return fmtError("create job", err)
}

// ClaimJob atomically acquires an expired (or missing) lock for a job kind.
// It returns the claimed job, or repository.ErrConflict when another instance
// still holds the lock.
func (r *Repo) ClaimJob(ctx context.Context, kind domain.JobKind, claimedBy string, lockUntil time.Time) (*domain.Job, error) {
	now := time.Now().UTC()
	// Take over a lock whose lock_until has passed, if one exists.
	res, err := r.db.ExecContext(ctx,
		`UPDATE job SET claimed_by=$1, lock_until=$2, status=$3, updated_at=$4
		 WHERE kind=$5 AND lock_until < $4 AND status = $6`,
		claimedBy, lockUntil, string(domain.JobRunning), now, string(kind), string(domain.JobRunning))
	if err != nil {
		return nil, fmtError("claim job", err)
	}
	n, _ := res.RowsAffected()
	if n > 0 {
		return r.getJobByKind(ctx, kind)
	}
	// No reclaimable job; try to create a fresh claim. If a row exists with an
	// active lock, the unique kind+status constraint path is handled via select.
	existing, err := r.getJobByKind(ctx, kind)
	if err == nil {
		if existing.LockUntil.After(now) {
			return existing, repository.ErrConflict
		}
		return existing, nil
	}
	if err != repository.ErrNotFound {
		return nil, err
	}
	j := &domain.Job{
		ID:        claimedBy + "-" + string(kind),
		Kind:      kind,
		Status:    domain.JobRunning,
		ClaimedBy: claimedBy,
		LockUntil: lockUntil,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := r.CreateJob(ctx, j); err != nil {
		return nil, err
	}
	return j, nil
}

func (r *Repo) getJobByKind(ctx context.Context, kind domain.JobKind) (*domain.Job, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id,kind,status,claimed_by,lock_until,last_run_at,last_error,created_at,updated_at
		 FROM job WHERE kind=$1 AND status=$2 ORDER BY lock_until DESC LIMIT 1`,
		string(kind), string(domain.JobRunning))
	var j domain.Job
	var kindStr, statusStr string
	var lastRun *time.Time
	var lastErr *string
	if err := row.Scan(&j.ID, &kindStr, &statusStr, &j.ClaimedBy, &j.LockUntil, &lastRun, &lastErr, &j.CreatedAt, &j.UpdatedAt); err != nil {
		return nil, scanError(err)
	}
	j.Kind = domain.JobKind(kindStr)
	j.Status = domain.JobStatus(statusStr)
	if lastRun != nil {
		j.LastRunAt = *lastRun
	}
	if lastErr != nil {
		j.LastError = *lastErr
	}
	return &j, nil
}

// CompleteJob marks a claimed job done (or failed) and records last_run_at.
func (r *Repo) CompleteJob(ctx context.Context, id string, errMsg string) error {
	now := time.Now().UTC()
	status := domain.JobDone
	if errMsg != "" {
		status = domain.JobFailed
	}
	_, err := r.db.ExecContext(ctx,
		`UPDATE job SET status=$1, last_run_at=$2, last_error=$3, updated_at=$4 WHERE id=$5`,
		string(status), now, nullableString(errMsg), now, id)
	return fmtError("complete job", err)
}
