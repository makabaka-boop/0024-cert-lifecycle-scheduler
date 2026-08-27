package postgres

import (
	"context"
	"time"

	"certlifecycle/internal/domain"
	"certlifecycle/internal/repository"
)

// CreateCertificate inserts a certificate archive.
func (r *Repo) CreateCertificate(ctx context.Context, c *domain.Certificate) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO certificate (id, request_id, domain_id, serial_number, fingerprint_sha256, subject, san, issuer_cn, not_before, not_after, status, revoke_reason, revoked_at, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)`,
		c.ID, c.RequestID, c.DomainID, c.SerialNumber, c.FingerprintSHA, c.Subject, arrayString(c.SAN), c.IssuerCN,
		c.NotBefore, c.NotAfter, string(c.Status), nullableString(c.RevokeReason), nullTime(c.RevokedAt), c.CreatedAt, c.UpdatedAt)
	return fmtError("create certificate", err)
}

// GetCertificateByID fetches a certificate by ID.
func (r *Repo) GetCertificateByID(ctx context.Context, id string) (*domain.Certificate, error) {
	return r.getCertificate(ctx, `SELECT id,request_id,domain_id,serial_number,fingerprint_sha256,subject,san,issuer_cn,not_before,not_after,status,revoke_reason,revoked_at,created_at,updated_at FROM certificate WHERE id=$1`, id)
}

// GetCertificateByRequestID fetches a certificate by request ID.
func (r *Repo) GetCertificateByRequestID(ctx context.Context, requestID string) (*domain.Certificate, error) {
	return r.getCertificate(ctx, `SELECT id,request_id,domain_id,serial_number,fingerprint_sha256,subject,san,issuer_cn,not_before,not_after,status,revoke_reason,revoked_at,created_at,updated_at FROM certificate WHERE request_id=$1`, requestID)
}

func (r *Repo) getCertificate(ctx context.Context, q string, arg any) (*domain.Certificate, error) {
	row := r.db.QueryRowContext(ctx, q, arg)
	return scanCertificate(row)
}

func scanCertificate(row interface{ Scan(...any) error }) (*domain.Certificate, error) {
	var c domain.Certificate
	var san, revokeReason *string
	var revokedAt *time.Time
	var statusStr string
	err := row.Scan(&c.ID, &c.RequestID, &c.DomainID, &c.SerialNumber, &c.FingerprintSHA, &c.Subject,
		&san, &c.IssuerCN, &c.NotBefore, &c.NotAfter, &statusStr, &revokeReason, &revokedAt, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, scanError(err)
	}
	c.Status = domain.CertStatus(statusStr)
	c.SAN = parseArray(san)
	if revokeReason != nil {
		c.RevokeReason = *revokeReason
	}
	c.RevokedAt = revokedAt
	return &c, nil
}

// ListCertificates filters and paginates certificates.
func (r *Repo) ListCertificates(ctx context.Context, status domain.CertStatus, domainID string, p repository.Page) ([]*domain.Certificate, error) {
	if p.PageSize <= 0 {
		p.PageSize = 20
	}
	if p.Page <= 0 {
		p.Page = 1
	}
	offset := (p.Page - 1) * p.PageSize
	q := `SELECT id,request_id,domain_id,serial_number,fingerprint_sha256,subject,san,issuer_cn,not_before,not_after,status,revoke_reason,revoked_at,created_at,updated_at FROM certificate WHERE 1=1`
	var args []any
	argi := 1
	if status != "" {
		q += ` AND status = $` + itoa(argi)
		args = append(args, string(status))
		argi++
	}
	if domainID != "" {
		q += ` AND domain_id = $` + itoa(argi)
		args = append(args, domainID)
		argi++
	}
	q += ` ORDER BY created_at DESC LIMIT $` + itoa(argi) + ` OFFSET $` + itoa(argi+1)
	args = append(args, p.PageSize, offset)
	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmtError("list certificates", err)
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

// ListExpiring returns non-terminal certificates whose not_after <= before.
func (r *Repo) ListExpiring(ctx context.Context, before time.Time, statuses []domain.CertStatus) ([]*domain.Certificate, error) {
	q := `SELECT id,request_id,domain_id,serial_number,fingerprint_sha256,subject,san,issuer_cn,not_before,not_after,status,revoke_reason,revoked_at,created_at,updated_at FROM certificate WHERE not_after <= $1 AND status = ANY($2)`
	strs := make([]string, len(statuses))
	for i, s := range statuses {
		strs[i] = string(s)
	}
	rows, err := r.db.QueryContext(ctx, q, before, arrayString(strs))
	if err != nil {
		return nil, fmtError("list expiring", err)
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

// UpdateCertificateStatus updates the status only if current equals "from".
func (r *Repo) UpdateCertificateStatus(ctx context.Context, id string, from, to domain.CertStatus) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE certificate SET status=$1, updated_at=now() WHERE id=$2 AND status=$3`,
		string(to), id, string(from))
	if err != nil {
		return fmtError("update certificate status", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return repository.ErrConflict
	}
	return nil
}

// RevokeCertificate persists revoke details.
func (r *Repo) RevokeCertificate(ctx context.Context, c *domain.Certificate) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE certificate SET status=$1, revoke_reason=$2, revoked_at=$3, updated_at=$4 WHERE id=$5 AND status IN ('ACTIVE','EXPIRING','ISSUED')`,
		string(domain.CertRevoked), c.RevokeReason, c.RevokedAt, c.UpdatedAt, c.ID)
	if err != nil {
		return fmtError("revoke certificate", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return repository.ErrConflict
	}
	return nil
}

// CreateCertificateFromImport inserts a certificate and its synthetic request
// in one transaction, used by the PEM import path.
func (r *Repo) CreateCertificateFromImport(ctx context.Context, c *domain.Certificate, req *domain.CertificateRequest) error {
	return r.WithTx(ctx, func(tx repository.Tx) error {
		if err := tx.CreateRequest(ctx, req); err != nil {
			return err
		}
		return tx.CreateCertificate(ctx, c)
	})
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func nullTime(t *time.Time) any {
	if t == nil {
		return nil
	}
	return *t
}
