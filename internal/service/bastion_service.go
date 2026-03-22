package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"pqc-platform/internal/data/repository"
	"pqc-platform/internal/domain"

	"github.com/redis/go-redis/v9"
)

type BastionService struct {
	repo  repository.BastionRepository
	cache *redis.Client
}

func NewBastionService(repo repository.BastionRepository, cache *redis.Client) *BastionService {
	return &BastionService{repo: repo, cache: cache}
}

func (s *BastionService) List(ctx context.Context, limit, offset int) ([]domain.Bastion, error) {
	cacheKey := fmt.Sprintf("bastions:list:%d:%d", limit, offset)
	if s.cache != nil {
		if val, err := s.cache.Get(ctx, cacheKey).Result(); err == nil {
			var cached []domain.Bastion
			if err := json.Unmarshal([]byte(val), &cached); err == nil {
				return cached, nil
			}
		}
	}

	items, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		return nil, err
	}

	if s.cache != nil {
		if bytes, err := json.Marshal(items); err == nil {
			_ = s.cache.Set(ctx, cacheKey, string(bytes), 3*time.Second).Err()
		}
	}
	return items, nil
}

func (s *BastionService) GetByID(ctx context.Context, id string) (domain.Bastion, error) {
	return s.repo.GetByID(ctx, id)
}
