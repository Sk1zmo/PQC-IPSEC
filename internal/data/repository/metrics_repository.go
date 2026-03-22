package repository

import (
	"context"
	"fmt"
	"time"

	"pqc-platform/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MetricsRepository interface {
	InsertPoints(ctx context.Context, points []domain.MetricPoint) error
	LatestSummary(ctx context.Context) (domain.MetricsSummary, error)
	TimeSeries(ctx context.Context, since, until time.Time, limit int) ([]domain.MetricPoint, error)
}

type metricsRepository struct {
	pool *pgxpool.Pool
}

func NewMetricsRepository(pool *pgxpool.Pool) MetricsRepository {
	return &metricsRepository{pool: pool}
}

func (r *metricsRepository) InsertPoints(ctx context.Context, points []domain.MetricPoint) error {
	if len(points) == 0 {
		return nil
	}
	batch := &pgx.Batch{}
	for _, point := range points {
		batch.Queue(`
			INSERT INTO metrics_timeseries(bucket_ts, handshake_latency_ms, auth_latency_ms, throughput_mbps, failure_rate, pqc_adoption_pct)
			VALUES($1,$2,$3,$4,$5,$6)
		`, point.BucketTs, point.HandshakeLatencyMs, point.AuthLatencyMs, point.ThroughputMbps, point.FailureRate, point.PQCAdoptionPct)
	}

	res := r.pool.SendBatch(ctx, batch)
	defer res.Close()
	for range points {
		if _, err := res.Exec(); err != nil {
			return fmt.Errorf("insert metrics points: %w", err)
		}
	}
	return nil
}

func (r *metricsRepository) LatestSummary(ctx context.Context) (domain.MetricsSummary, error) {
	var s domain.MetricsSummary
	err := r.pool.QueryRow(ctx, `
		SELECT bucket_ts, handshake_latency_ms, auth_latency_ms, throughput_mbps, failure_rate, pqc_adoption_pct
		FROM metrics_timeseries
		ORDER BY bucket_ts DESC
		LIMIT 1
	`).Scan(&s.UpdatedAt, &s.HandshakeLatencyMs, &s.AuthLatencyMs, &s.ThroughputMbps, &s.FailureRate, &s.PQCAdoptionPct)
	if err != nil {
		return domain.MetricsSummary{}, err
	}
	return s, nil
}

func (r *metricsRepository) TimeSeries(ctx context.Context, since, until time.Time, limit int) ([]domain.MetricPoint, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT bucket_ts, handshake_latency_ms, auth_latency_ms, throughput_mbps, failure_rate, pqc_adoption_pct
		FROM metrics_timeseries
		WHERE bucket_ts >= $1 AND bucket_ts <= $2
		ORDER BY bucket_ts DESC
		LIMIT $3
	`, since, until, limit)
	if err != nil {
		return nil, fmt.Errorf("query timeseries: %w", err)
	}
	defer rows.Close()

	out := make([]domain.MetricPoint, 0, limit)
	for rows.Next() {
		var p domain.MetricPoint
		if err := rows.Scan(&p.BucketTs, &p.HandshakeLatencyMs, &p.AuthLatencyMs, &p.ThroughputMbps, &p.FailureRate, &p.PQCAdoptionPct); err != nil {
			return nil, fmt.Errorf("scan timeseries: %w", err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate timeseries: %w", err)
	}
	return out, nil
}
