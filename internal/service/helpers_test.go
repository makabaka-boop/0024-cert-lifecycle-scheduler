package service

import (
	"certlifecycle/internal/audit"
	"certlifecycle/internal/repository"
	"certlifecycle/internal/validation"
)

// Page and Tx are aliased into the service package's test scope from the
// repository interface for convenience.
type Page = repository.Page
type Tx = repository.Tx

func validationForTest() *validation.Validator { return validation.New() }
func auditForTest(m *memStore) *audit.Writer   { return audit.New(m) }
