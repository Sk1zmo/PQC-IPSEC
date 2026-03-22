package service

import (
	"context"

	"pqc-platform/internal/data/repository"
	"pqc-platform/internal/domain"
)

type TunnelService struct {
	repo repository.TunnelRepository
}

func NewTunnelService(repo repository.TunnelRepository) *TunnelService {
	return &TunnelService{repo: repo}
}

func (s *TunnelService) List(ctx context.Context, limit, offset int) ([]domain.Tunnel, error) {
	items, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	for i := range items {
		items[i].SALifetimeRemaining = humanDuration(items[i].SALifetimeRemainingS)
	}
	return items, nil
}
