package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"certlifecycle/internal/repository"
)

// Repo is a PostgreSQL implementation of repository.Store.
type Repo struct {
	db *sql.DB
}

// New returns a Repo backed by db.
func New(db *sql.DB) *Repo {
	return &Repo{db: db}
}

// UnwrapDB exposes the underlying connection (used by migrations).
func (r *Repo) DB() *sql.DB {
	return r.db
}

// WithTx runs fn inside a transaction. For the initial core version we commit
// immediately around the function's own store calls.
func (r *Repo) WithTx(ctx context.Context, fn func(repository.Tx) error) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	txr := &txRepo{Repo: &Repo{db: r.db}, tx: tx}
	if err := fn(txr); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// txRepo adapts a database transaction to the Store interface.
type txRepo struct {
	*Repo
	tx *sql.Tx
}

func (t *txRepo) exec(ctx context.Context, query string, args ...any) (sql.Result, error) {
	if t.tx != nil {
		return t.tx.ExecContext(ctx, query, args...)
	}
	return t.db.ExecContext(ctx, query, args...)
}

func (t *txRepo) query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	if t.tx != nil {
		return t.tx.QueryContext(ctx, query, args...)
	}
	return t.db.QueryContext(ctx, query, args...)
}

func (t *txRepo) queryRow(ctx context.Context, query string, args ...any) *sql.Row {
	if t.tx != nil {
		return t.tx.QueryRowContext(ctx, query, args...)
	}
	return t.db.QueryRowContext(ctx, query, args...)
}

func (t *txRepo) Commit() error   { return t.tx.Commit() }
func (t *txRepo) Rollback() error { return t.tx.Rollback() }

// scanError maps sql.ErrNoRows to repository.ErrNotFound.
func scanError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return repository.ErrNotFound
	}
	return err
}

var _ repository.Store = (*Repo)(nil)
var _ repository.Store = (*txRepo)(nil)

func fmtError(op string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", op, err)
}
