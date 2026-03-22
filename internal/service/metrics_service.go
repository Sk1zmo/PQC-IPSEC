package service

import (
	"context"
	"errors"
	"time"

	"pqc-platform/internal/data/repository"
	"pqc-platform/internal/domain"
	"pqc-platform/internal/telemetry"

	"github.com/jackc/pgx/v5"
)

type MetricsService struct {
	repo        repository.MetricsRepository
	sessionRepo repository.SessionRepository
	tunnelRepo  repository.TunnelRepository
	metrics     *telemetry.Metrics
}

func NewMetricsService(repo repository.MetricsRepository, sessionRepo repository.SessionRepository, tunnelRepo repository.TunnelRepository, metrics *telemetry.Metrics) *MetricsService {
	return &MetricsService{repo: repo, sessionRepo: sessionRepo, tunnelRepo: tunnelRepo, metrics: metrics}
}

func (s *MetricsService) Summary(ctx context.Context) (domain.MetricsSummary, error) {
	summary, err := s.repo.LatestSummary(ctx)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return domain.MetricsSummary{}, err
		}
		summary.UpdatedAt = time.Now().UTC()
	}

	activeSessions, err := s.sessionRepo.CountActive(ctx)
	if err != nil {
		return domain.MetricsSummary{}, err
	}
	activeTunnels, err := s.tunnelRepo.CountActive(ctx)
	if err != nil {
		return domain.MetricsSummary{}, err
	}

	summary.ActiveSessions = activeSessions
	summary.ActiveTunnels = activeTunnels
	return summary, nil
}

func (s *MetricsService) TimeSeries(ctx context.Context, since, until time.Time, limit int) ([]domain.MetricPoint, error) {
	return s.repo.TimeSeries(ctx, since, until, limit)
}

func (s *MetricsService) RecordPoints(ctx context.Context, points []domain.MetricPoint) error {
	if len(points) == 0 {
		return nil
	}
	latest := points[len(points)-1]
	s.metrics.SetSummary(latest.PQCAdoptionPct, latest.FailureRate, latest.HandshakeLatencyMs, latest.AuthLatencyMs, latest.ThroughputMbps)
	return s.repo.InsertPoints(ctx, points)
}
