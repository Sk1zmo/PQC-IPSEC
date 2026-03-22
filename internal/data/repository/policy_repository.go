package repository

import (
	"context"
	"fmt"

	"pqc-platform/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PolicyRepository interface {
	List(ctx context.Context) ([]domain.Policy, error)
	GetByID(ctx context.Context, id string) (domain.Policy, error)
	Create(ctx context.Context, policy domain.Policy) (domain.Policy, error)
	Latest(ctx context.Context) (domain.Policy, error)
}

type policyRepository struct {
	pool *pgxpool.Pool
}

func NewPolicyRepository(pool *pgxpool.Pool) PolicyRepository {
	return &policyRepository{pool: pool}
}

func (r *policyRepository) List(ctx context.Context) ([]domain.Policy, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, min_pqc_coverage_pct, max_failure_rate, fail_open,
		       hybrid_canary_pct, priority_order, default_mode, fallback_mode,
		       enforce_mode, created_by, updated_at, created_at
		FROM policies
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("list policies: %w", err)
	}
	defer rows.Close()

	out := make([]domain.Policy, 0)
	for rows.Next() {
		var p domain.Policy
		if err := rows.Scan(
			&p.ID,
			&p.Name,
			&p.MinPQCCoveragePct,
			&p.MaxFailureRate,
			&p.FailOpen,
			&p.HybridCanaryPct,
			&p.PriorityOrder,
			&p.DefaultMode,
			&p.FallbackMode,
			&p.EnforceMode,
			&p.CreatedBy,
			&p.UpdatedAt,
			&p.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan policy: %w", err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate policies: %w", err)
	}
	return out, nil
}

func (r *policyRepository) GetByID(ctx context.Context, id string) (domain.Policy, error) {
	var p domain.Policy
	err := r.pool.QueryRow(ctx, `
		SELECT id, name, min_pqc_coverage_pct, max_failure_rate, fail_open,
		       hybrid_canary_pct, priority_order, default_mode, fallback_mode,
		       enforce_mode, created_by, updated_at, created_at
		FROM policies
		WHERE id = $1
	`, id).Scan(
		&p.ID,
		&p.Name,
		&p.MinPQCCoveragePct,
		&p.MaxFailureRate,
		&p.FailOpen,
		&p.HybridCanaryPct,
		&p.PriorityOrder,
		&p.DefaultMode,
		&p.FallbackMode,
		&p.EnforceMode,
		&p.CreatedBy,
		&p.UpdatedAt,
		&p.CreatedAt,
	)
	if err != nil {
		return domain.Policy{}, err
	}
	return p, nil
}

func (r *policyRepository) Create(ctx context.Context, policy domain.Policy) (domain.Policy, error) {
	var p domain.Policy
	err := r.pool.QueryRow(ctx, `
		INSERT INTO policies(
			id, name, min_pqc_coverage_pct, max_failure_rate, fail_open,
			hybrid_canary_pct, priority_order, default_mode, fallback_mode,
			enforce_mode, created_by
		)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
		RETURNING id, name, min_pqc_coverage_pct, max_failure_rate, fail_open,
		          hybrid_canary_pct, priority_order, default_mode, fallback_mode,
		          enforce_mode, created_by, updated_at, created_at
	`, policy.ID,
		policy.Name,
		policy.MinPQCCoveragePct,
		policy.MaxFailureRate,
		policy.FailOpen,
		policy.HybridCanaryPct,
		policy.PriorityOrder,
		policy.DefaultMode,
		policy.FallbackMode,
		policy.EnforceMode,
		policy.CreatedBy,
	).Scan(
		&p.ID,
		&p.Name,
		&p.MinPQCCoveragePct,
		&p.MaxFailureRate,
		&p.FailOpen,
		&p.HybridCanaryPct,
		&p.PriorityOrder,
		&p.DefaultMode,
		&p.FallbackMode,
		&p.EnforceMode,
		&p.CreatedBy,
		&p.UpdatedAt,
		&p.CreatedAt,
	)
	if err != nil {
		return domain.Policy{}, fmt.Errorf("create policy: %w", err)
	}
	return p, nil
}

func (r *policyRepository) Latest(ctx context.Context) (domain.Policy, error) {
	var p domain.Policy
	err := r.pool.QueryRow(ctx, `
		SELECT id, name, min_pqc_coverage_pct, max_failure_rate, fail_open,
		       hybrid_canary_pct, priority_order, default_mode, fallback_mode,
		       enforce_mode, created_by, updated_at, created_at
		FROM policies
		ORDER BY created_at DESC
		LIMIT 1
	`).Scan(
		&p.ID,
		&p.Name,
		&p.MinPQCCoveragePct,
		&p.MaxFailureRate,
		&p.FailOpen,
		&p.HybridCanaryPct,
		&p.PriorityOrder,
		&p.DefaultMode,
		&p.FallbackMode,
		&p.EnforceMode,
		&p.CreatedBy,
		&p.UpdatedAt,
		&p.CreatedAt,
	)
	if err != nil {
		return domain.Policy{}, err
	}
	return p, nil
}
