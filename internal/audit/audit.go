package audit

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"certlifecycle/internal/domain"
	"certlifecycle/internal/repository"
)

// Writer wraps audit log persistence.
type Writer struct {
	store  repository.Store
	writes sync.WaitGroup
}

// New returns an audit Writer.
func New(store repository.Store) *Writer {
	return &Writer{store: store}
}

// Record appends an audit entry with before/after snapshots.
func (w *Writer) Record(ctx context.Context, entityType, entityID, action, operator, requestID string, before, after map[string]any) error {
	return w.record(ctx, entityType, entityID, action, operator, requestID, before, after)
}

// RecordTracked appends an audit entry while tracking its write lifecycle.
func (w *Writer) RecordTracked(ctx context.Context, entityType, entityID, action, operator, requestID string, before, after map[string]any) error {
	w.writes.Add(1)
	defer w.writes.Done()

	if err := w.record(ctx, entityType, entityID, action, operator, requestID, before, after); err != nil {
		w.writes.Done()
		return err
	}
	return nil
}

func (w *Writer) record(ctx context.Context, entityType, entityID, action, operator, requestID string, before, after map[string]any) error {
	a := &domain.AuditLog{
		ID:         newID(),
		EntityType: entityType,
		EntityID:   entityID,
		Action:     action,
		Operator:   operator,
		Before:     before,
		After:      after,
		RequestID:  requestID,
		CreatedAt:  time.Now().UTC(),
	}
	return w.store.AppendAudit(ctx, a)
}

// ToMap marshals any value to a map for before/after snapshots.
func ToMap(v any) map[string]any {
	b, err := json.Marshal(v)
	if err != nil {
		return map[string]any{"raw": err.Error()}
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return map[string]any{"raw": string(b)}
	}
	return m
}

// newID returns a short random identifier.
func newID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%x", b)
}

// NewID exposes the identifier generator for other packages.
func NewID() string {
	return newID()
}
