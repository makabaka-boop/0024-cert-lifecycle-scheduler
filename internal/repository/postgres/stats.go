package postgres

import (
	"context"

	"certlifecycle/internal/repository"
)

// StatsByTeam aggregates certificate counts grouped by owning team.
func (r *Repo) StatsByTeam(ctx context.Context) ([]repository.TeamStat, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT COALESCE(d.owner_team, ''), COUNT(c.id) AS total,
		        COUNT(*) FILTER (WHERE c.status='ACTIVE') AS active,
		        COUNT(*) FILTER (WHERE c.status='EXPIRING') AS expiring,
		        COUNT(*) FILTER (WHERE c.status='REVOKED') AS revoked,
		        COUNT(*) FILTER (WHERE c.status='EXPIRED') AS expired
		 FROM certificate c JOIN domain d ON d.id = c.domain_id
		 GROUP BY d.owner_team ORDER BY d.owner_team ASC`)
	if err != nil {
		return nil, fmtError("stats by team", err)
	}
	defer rows.Close()
	var out []repository.TeamStat
	for rows.Next() {
		var s repository.TeamStat
		if err := rows.Scan(&s.Team, &s.Total, &s.Active, &s.Expiring, &s.Revoked, &s.Expired); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// StatsByStatus aggregates certificate counts grouped by status.
func (r *Repo) StatsByStatus(ctx context.Context) ([]repository.StatusStat, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT status, COUNT(*) FROM certificate GROUP BY status ORDER BY status ASC`)
	if err != nil {
		return nil, fmtError("stats by status", err)
	}
	defer rows.Close()
	var out []repository.StatusStat
	for rows.Next() {
		var s repository.StatusStat
		if err := rows.Scan(&s.Status, &s.Count); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// StatsByWindow aggregates certificates by proximity of not_after to now.
func (r *Repo) StatsByWindow(ctx context.Context) ([]repository.WindowStat, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT
		    CASE
		      WHEN not_after < now() THEN 'expired'
		      WHEN not_after < now() + interval '30 days' THEN '30d'
		      WHEN not_after < now() + interval '90 days' THEN '90d'
		      ELSE 'beyond_90d'
		    END AS win,
		    COUNT(*)
		 FROM certificate
		 WHERE status IN ('ISSUED','ACTIVE','EXPIRING')
		 GROUP BY 1 ORDER BY 1 ASC`)
	if err != nil {
		return nil, fmtError("stats by window", err)
	}
	defer rows.Close()
	var out []repository.WindowStat
	for rows.Next() {
		var s repository.WindowStat
		if err := rows.Scan(&s.Window, &s.Count); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
