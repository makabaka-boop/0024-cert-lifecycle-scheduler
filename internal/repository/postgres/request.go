package postgres

import (
	"context"
	"strings"

	"certlifecycle/internal/domain"
)

// CreateRequest inserts a certificate request.
func (r *Repo) CreateRequest(ctx context.Context, req *domain.CertificateRequest) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO certificate_request (id, domain_id, common_name, san, validity_days, csr_pem, status, reject_reason, idempotency_key, requested_by, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		req.ID, req.DomainID, req.CommonName, arrayString(req.SAN), req.ValidityDays, req.CSRPEM,
		string(req.Status), nullableString(req.RejectReason), req.IdempotencyKey, req.RequestedBy, req.CreatedAt, req.UpdatedAt)
	return fmtError("create request", err)
}

// GetRequestByID fetches a request by ID.
func (r *Repo) GetRequestByID(ctx context.Context, id string) (*domain.CertificateRequest, error) {
	return r.getRequest(ctx, `SELECT id,domain_id,common_name,san,validity_days,csr_pem,status,reject_reason,idempotency_key,requested_by,created_at,updated_at FROM certificate_request WHERE id=$1`, id)
}

// GetRequestByIdempotencyKey fetches a request by idempotency key.
func (r *Repo) GetRequestByIdempotencyKey(ctx context.Context, key string) (*domain.CertificateRequest, error) {
	return r.getRequest(ctx, `SELECT id,domain_id,common_name,san,validity_days,csr_pem,status,reject_reason,idempotency_key,requested_by,created_at,updated_at FROM certificate_request WHERE idempotency_key=$1`, key)
}

func (r *Repo) getRequest(ctx context.Context, q string, arg any) (*domain.CertificateRequest, error) {
	row := r.db.QueryRowContext(ctx, q, arg)
	return scanRequest(row)
}

func scanRequest(row interface{ Scan(...any) error }) (*domain.CertificateRequest, error) {
	var req domain.CertificateRequest
	var san, reject, idem, requestedBy *string
	var statusStr string
	err := row.Scan(&req.ID, &req.DomainID, &req.CommonName, &san, &req.ValidityDays, &req.CSRPEM,
		&statusStr, &reject, &idem, &requestedBy, &req.CreatedAt, &req.UpdatedAt)
	if err != nil {
		return nil, scanError(err)
	}
	req.Status = domain.RequestStatus(statusStr)
	req.SAN = parseArray(san)
	if reject != nil {
		req.RejectReason = *reject
	}
	if idem != nil {
		req.IdempotencyKey = *idem
	}
	if requestedBy != nil {
		req.RequestedBy = *requestedBy
	}
	return &req, nil
}

// UpdateRequestStatus updates the status and reject reason of a request.
func (r *Repo) UpdateRequestStatus(ctx context.Context, id string, status domain.RequestStatus, rejectReason string) error {
	var rr any
	if rejectReason == "" {
		rr = nil
	} else {
		rr = rejectReason
	}
	_, err := r.db.ExecContext(ctx,
		`UPDATE certificate_request SET status=$1, reject_reason=$2, updated_at=now() WHERE id=$3`,
		string(status), rr, id)
	if err != nil {
		return fmtError("update request status", err)
	}
	return nil
}

func arrayString(s []string) string {
	if len(s) == 0 {
		return "{}"
	}
	return "{" + strings.Join(s, ",") + "}"
}

func nullableString(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func parseArray(s *string) []string {
	if s == nil || *s == "" || *s == "{}" {
		return nil
	}
	trimmed := strings.Trim(*s, "{}")
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, ",")
}
