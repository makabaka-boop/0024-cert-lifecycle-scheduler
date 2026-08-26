package postgres

import (
	"context"

	"certlifecycle/internal/domain"
)

// CreateAPIKey inserts an operator API key (hash-only storage).
func (r *Repo) CreateAPIKey(ctx context.Context, k *domain.APIKey) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO api_key (id, name, key_hash, operator, enabled, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6)`,
		k.ID, k.Name, k.KeyHash, k.Operator, k.Enabled, k.CreatedAt)
	return fmtError("create api key", err)
}

// GetAPIKeyByHash fetches an enabled API key by its hash.
func (r *Repo) GetAPIKeyByHash(ctx context.Context, hash string) (*domain.APIKey, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id,name,key_hash,operator,enabled,created_at FROM api_key WHERE key_hash=$1`, hash)
	var k domain.APIKey
	if err := row.Scan(&k.ID, &k.Name, &k.KeyHash, &k.Operator, &k.Enabled, &k.CreatedAt); err != nil {
		return nil, scanError(err)
	}
	return &k, nil
}

// HasAPIKeys reports whether at least one API key exists, controlling whether
// mutation endpoints enforce authentication.
func (r *Repo) HasAPIKeys(ctx context.Context) (bool, error) {
	var n int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM api_key`).Scan(&n); err != nil {
		return false, fmtError("count api keys", err)
	}
	return n > 0, nil
}

// ListRevokedCertificates returns all REVOKED certificates ordered by revoked_at.
func (r *Repo) ListRevokedCertificates(ctx context.Context) ([]*domain.Certificate, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id,request_id,domain_id,serial_number,fingerprint_sha256,subject,san,issuer_cn,not_before,not_after,status,revoke_reason,revoked_at,created_at,updated_at
		 FROM certificate WHERE status='REVOKED' ORDER BY revoked_at ASC`)
	if err != nil {
		return nil, fmtError("list revoked certificates", err)
	}
	defer rows.Close()
	var out []*domain.Certificate
	for rows.Next() {
		c, err := scanCertificate(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
