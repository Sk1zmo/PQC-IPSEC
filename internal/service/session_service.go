package service

import (
	"context"
	"encoding/json"
	"time"

	"pqc-platform/internal/data/repository"
	"pqc-platform/internal/domain"

	"github.com/google/uuid"
)

type SessionService struct {
	repo      repository.SessionRepository
	auditRepo repository.AuditRepository
}

func NewSessionService(repo repository.SessionRepository, auditRepo repository.AuditRepository) *SessionService {
	return &SessionService{repo: repo, auditRepo: auditRepo}
}

func (s *SessionService) List(ctx context.Context, actor string, limit, offset int) ([]domain.Session, error) {
	items, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	for i := range items {
		items[i].Duration = humanDuration(items[i].DurationSec)
		items[i].KEX = items[i].KEXAlgo
	}

	if actor != "stream" {
		payload, _ := json.Marshal(map[string]any{"limit": limit, "offset": offset})
		_ = s.auditRepo.Insert(ctx, domain.AuditLog{
			ID:         uuid.NewString(),
			Actor:      actor,
			Action:     "session.list",
			TargetType: "sessions",
			TargetID:   "*",
			Payload:    string(payload),
			CreatedAt:  time.Now().UTC(),
		})
	}

	return items, nil
}
