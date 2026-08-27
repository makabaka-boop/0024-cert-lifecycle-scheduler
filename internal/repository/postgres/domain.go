package postgres

import (
	"context"

	"certlifecycle/internal/domain"
	"certlifecycle/internal/repository"
)

// CreateDomain inserts a new domain.
func (r *Repo) CreateDomain(ctx context.Context, d *domain.Domain) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO domain (id, name, owner_team, description, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6)`,
		d.ID, d.Name, d.OwnerTeam, d.Description, d.CreatedAt, d.UpdatedAt)
	return fmtError("create domain", err)
}

// GetDomainByID fetches a domain by ID.
func (r *Repo) GetDomainByID(ctx context.Context, id string) (*domain.Domain, error) {
	return r.getDomain(ctx, `SELECT id,name,owner_team,description,created_at,updated_at FROM domain WHERE id=$1`, id)
}

// GetDomainByName fetches a domain by unique name.
func (r *Repo) GetDomainByName(ctx context.Context, name string) (*domain.Domain, error) {
	return r.getDomain(ctx, `SELECT id,name,owner_team,description,created_at,updated_at FROM domain WHERE name=$1`, name)
}

func (r *Repo) getDomain(ctx context.Context, q string, arg any) (*domain.Domain, error) {
	row := r.db.QueryRowContext(ctx, q, arg)
	var d domain.Domain
	var desc *string
	err := row.Scan(&d.ID, &d.Name, &d.OwnerTeam, &desc, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		return nil, scanError(err)
	}
	if desc != nil {
		d.Description = *desc
	}
	return &d, nil
}

// ListDomains returns domains with pagination.
func (r *Repo) ListDomains(ctx context.Context, p repository.Page) ([]*domain.Domain, error) {
	if p.PageSize <= 0 {
		p.PageSize = 20
	}
	if p.Page <= 0 {
		p.Page = 1
	}
	offset := (p.Page - 1) * p.PageSize
	rows, err := r.db.QueryContext(ctx,
		`SELECT id,name,owner_team,description,created_at,updated_at
		 FROM domain ORDER BY created_at DESC LIMIT $1 OFFSET $2`, p.PageSize, offset)
	if err != nil {
		return nil, fmtError("list domains", err)
	}
	defer rows.Close()
	var out []*domain.Domain
	for rows.Next() {
		var d domain.Domain
		var desc *string
		if err := rows.Scan(&d.ID, &d.Name, &d.OwnerTeam, &desc, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, err
		}
		if desc != nil {
			d.Description = *desc
		}
		out = append(out, &d)
	}
	return out, rows.Err()
}
