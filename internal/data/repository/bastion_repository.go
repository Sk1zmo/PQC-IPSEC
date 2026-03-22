package repository

import (
	"context"
	"fmt"

	"pqc-platform/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BastionRepository interface {
	List(ctx context.Context, limit, offset int) ([]domain.Bastion, error)
	GetByID(ctx context.Context, id string) (domain.Bastion, error)
	UpsertBatch(ctx context.Context, bastions []domain.Bastion) error
	Count(ctx context.Context) (int, error)
}

type bastionRepository struct {
	pool *pgxpool.Pool
}

func NewBastionRepository(pool *pgxpool.Pool) BastionRepository {
	return &bastionRepository{pool: pool}
}

func (r *bastionRepository) List(ctx context.Context, limit, offset int) ([]domain.Bastion, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, region, hostname, active_sessions, auth_algorithm, kex_algorithm,
		       cpu_usage, uptime_seconds, pqc_coverage_pct, status, updated_at
		FROM bastions
		ORDER BY hostname ASC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list bastions: %w", err)
	}
	defer rows.Close()

	out := make([]domain.Bastion, 0, limit)
	for rows.Next() {
		var b domain.Bastion
		if err := rows.Scan(&b.ID, &b.Region, &b.Hostname, &b.ActiveSessions, &b.AuthAlgorithm, &b.KEXAlgorithm, &b.CPUUsage, &b.UptimeSeconds, &b.PQCCoveragePct, &b.Status, &b.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan bastion: %w", err)
		}
		out = append(out, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate bastions: %w", err)
	}
	return out, nil
}

func (r *bastionRepository) GetByID(ctx context.Context, id string) (domain.Bastion, error) {
	var b domain.Bastion
	err := r.pool.QueryRow(ctx, `
		SELECT id, region, hostname, active_sessions, auth_algorithm, kex_algorithm,
		       cpu_usage, uptime_seconds, pqc_coverage_pct, status, updated_at
		FROM bastions WHERE id = $1
	`, id).Scan(&b.ID, &b.Region, &b.Hostname, &b.ActiveSessions, &b.AuthAlgorithm, &b.KEXAlgorithm, &b.CPUUsage, &b.UptimeSeconds, &b.PQCCoveragePct, &b.Status, &b.UpdatedAt)
	if err != nil {
		return domain.Bastion{}, err
	}
	return b, nil
}

func (r *bastionRepository) UpsertBatch(ctx context.Context, bastions []domain.Bastion) error {
	if len(bastions) == 0 {
		return nil
	}

	batch := &pgx.Batch{}
	for _, b := range bastions {
		batch.Queue(`
			INSERT INTO bastions(id, region, hostname, active_sessions, auth_algorithm, kex_algorithm, cpu_usage, uptime_seconds, pqc_coverage_pct, status, updated_at)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
			ON CONFLICT(id) DO UPDATE SET
				region = EXCLUDED.region,
				hostname = EXCLUDED.hostname,
				active_sessions = EXCLUDED.active_sessions,
				auth_algorithm = EXCLUDED.auth_algorithm,
				kex_algorithm = EXCLUDED.kex_algorithm,
				cpu_usage = EXCLUDED.cpu_usage,
				uptime_seconds = EXCLUDED.uptime_seconds,
				pqc_coverage_pct = EXCLUDED.pqc_coverage_pct,
				status = EXCLUDED.status,
				updated_at = EXCLUDED.updated_at
		`, b.ID, b.Region, b.Hostname, b.ActiveSessions, b.AuthAlgorithm, b.KEXAlgorithm, b.CPUUsage, b.UptimeSeconds, b.PQCCoveragePct, b.Status, b.UpdatedAt)
	}

	res := r.pool.SendBatch(ctx, batch)
	defer res.Close()
	for range bastions {
		if _, err := res.Exec(); err != nil {
			return fmt.Errorf("upsert bastions batch: %w", err)
		}
	}
	return nil
}

func (r *bastionRepository) Count(ctx context.Context) (int, error) {
	var count int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM bastions`).Scan(&count); err != nil {
		return 0, fmt.Errorf("count bastions: %w", err)
	}
	return count, nil
}
