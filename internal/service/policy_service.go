package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"pqc-platform/internal/data/repository"
	"pqc-platform/internal/domain"
	"pqc-platform/internal/policy"
	"pqc-platform/internal/telemetry"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type PolicyService struct {
	repo      repository.PolicyRepository
	auditRepo repository.AuditRepository
	engine    *policy.Engine
	metrics   *telemetry.Metrics
}

func NewPolicyService(repo repository.PolicyRepository, auditRepo repository.AuditRepository, engine *policy.Engine, metrics *telemetry.Metrics) *PolicyService {
	return &PolicyService{repo: repo, auditRepo: auditRepo, engine: engine, metrics: metrics}
}

func (s *PolicyService) List(ctx context.Context) ([]domain.Policy, error) {
	return s.repo.List(ctx)
}

func (s *PolicyService) Create(ctx context.Context, actor string, input domain.Policy) (domain.Policy, error) {
	if strings.TrimSpace(input.Name) == "" {
		return domain.Policy{}, errors.New("name is required")
	}
	if input.MinPQCCoveragePct < 0 || input.MinPQCCoveragePct > 100 {
		return domain.Policy{}, errors.New("min_pqc_coverage_pct must be between 0 and 100")
	}
	if input.MaxFailureRate < 0 || input.MaxFailureRate > 1 {
		return domain.Policy{}, errors.New("max_failure_rate must be between 0 and 1")
	}
	if input.HybridCanaryPct < 0 || input.HybridCanaryPct > 100 {
		return domain.Policy{}, errors.New("hybrid_canary_pct must be between 0 and 100")
	}

	input.ID = uuid.NewString()
	if input.DefaultMode == "" {
		input.DefaultMode = string(domain.ModePQCOnly)
	}
	if input.FallbackMode == "" {
		input.FallbackMode = string(domain.ModeClassical)
	}
	if len(input.PriorityOrder) == 0 {
		input.PriorityOrder = []string{"Kyber1024", "Kyber768", "Kyber512"}
	}
	input.CreatedBy = actor

	created, err := s.repo.Create(ctx, input)
	if err != nil {
		return domain.Policy{}, err
	}

	payload, _ := json.Marshal(created)
	_ = s.auditRepo.Insert(ctx, domain.AuditLog{
		ID:         uuid.NewString(),
		Actor:      actor,
		Action:     "policy.create",
		TargetType: "policy",
		TargetID:   created.ID,
		Payload:    string(payload),
		CreatedAt:  time.Now().UTC(),
	})

	return created, nil
}

func (s *PolicyService) Evaluate(ctx context.Context, req domain.PolicyEvaluationRequest) (domain.PolicyEvaluationResult, error) {
	var (
		p   domain.Policy
		err error
	)
	if strings.TrimSpace(req.PolicyID) != "" {
		p, err = s.repo.GetByID(ctx, req.PolicyID)
	} else {
		p, err = s.repo.Latest(ctx)
	}
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.PolicyEvaluationResult{}, fmt.Errorf("no policy configured")
		}
		return domain.PolicyEvaluationResult{}, err
	}

	result := s.engine.Evaluate(p, req)
	s.metrics.PolicyEvaluations.Inc()
	return result, nil
}
