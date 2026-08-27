package service

import (
	"context"

	"certlifecycle/internal/repository"
)

// Stats aggregates certificate counts across teams, statuses and expiry windows.
type Stats struct {
	ByTeam   []repository.TeamStat   `json:"by_team"`
	ByStatus []repository.StatusStat `json:"by_status"`
	ByWindow []repository.WindowStat `json:"by_window"`
}

// GetStats returns the full expiry aggregation for reporting.
func (s *Service) GetStats(ctx context.Context) (*Stats, error) {
	team, err := s.store.StatsByTeam(ctx)
	if err != nil {
		return nil, err
	}
	status, err := s.store.StatsByStatus(ctx)
	if err != nil {
		return nil, err
	}
	window, err := s.store.StatsByWindow(ctx)
	if err != nil {
		return nil, err
	}
	return &Stats{ByTeam: team, ByStatus: status, ByWindow: window}, nil
}
