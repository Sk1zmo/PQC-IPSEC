package ingestion

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"pqc-platform/internal/api/ws"
	"pqc-platform/internal/data/repository"
	"pqc-platform/internal/domain"
)

type Manager struct {
	sessionRepo repository.SessionRepository
	tunnelRepo  repository.TunnelRepository
	metricsRepo repository.MetricsRepository
	hub         *ws.Hub
}

func NewManager(sessionRepo repository.SessionRepository, tunnelRepo repository.TunnelRepository, metricsRepo repository.MetricsRepository, hub *ws.Hub) *Manager {
	return &Manager{sessionRepo: sessionRepo, tunnelRepo: tunnelRepo, metricsRepo: metricsRepo, hub: hub}
}

func (m *Manager) IngestSSH(ctx context.Context, events []SSHEvent) error {
	if len(events) == 0 {
		return nil
	}
	now := time.Now().UTC()
	sessions := make([]domain.Session, 0, len(events))
	for _, event := range events {
		sessions = append(sessions, domain.Session{
			SessionID:   event.SessionID,
			User:        "agent",
			BastionID:   event.BastionID,
			Bastion:     event.BastionID,
			Target:      event.Target,
			AuthAlgo:    event.AuthAlgo,
			KEXAlgo:     event.KEXAlgo,
			KEX:         event.KEXAlgo,
			Mode:        event.Mode,
			DurationSec: 1,
			Status:      event.Status,
			StartedAt:   now,
			UpdatedAt:   now,
		})
	}
	if err := m.sessionRepo.UpsertBatch(ctx, sessions); err != nil {
		return fmt.Errorf("ingest ssh events: %w", err)
	}
	if m.hub != nil {
		payload, _ := json.Marshal(map[string]any{"ts": now, "data": sessions})
		m.hub.Broadcast(ws.TopicSessions, payload)
	}
	return nil
}

func (m *Manager) IngestTunnels(ctx context.Context, events []TunnelEvent) error {
	if len(events) == 0 {
		return nil
	}
	now := time.Now().UTC()
	tunnels := make([]domain.Tunnel, 0, len(events))
	for _, event := range events {
		tunnels = append(tunnels, domain.Tunnel{
			TunnelID:             event.TunnelID,
			Source:               event.Source,
			Destination:          event.Destination,
			KEM:                  event.KEM,
			Auth:                 event.Auth,
			Mode:                 event.Mode,
			DataTransferredMB:    0,
			SALifetimeRemainingS: 3600,
			Status:               event.Status,
			UpdatedAt:            now,
		})
	}
	if err := m.tunnelRepo.UpsertBatch(ctx, tunnels); err != nil {
		return fmt.Errorf("ingest tunnel events: %w", err)
	}
	if m.hub != nil {
		payload, _ := json.Marshal(map[string]any{"ts": now, "data": tunnels})
		m.hub.Broadcast(ws.TopicTunnels, payload)
	}
	return nil
}

func (m *Manager) IngestMetrics(ctx context.Context, events []MetricsEvent) error {
	if len(events) == 0 {
		return nil
	}
	now := time.Now().UTC()
	points := make([]domain.MetricPoint, 0, len(events))
	for _, event := range events {
		points = append(points, domain.MetricPoint{
			BucketTs:           now,
			HandshakeLatencyMs: event.HandshakeLatencyMs,
			AuthLatencyMs:      event.AuthLatencyMs,
			ThroughputMbps:     event.ThroughputMbps,
			FailureRate:        event.FailureRate,
			PQCAdoptionPct:     event.PQCAdoptionPct,
		})
	}
	if err := m.metricsRepo.InsertPoints(ctx, points); err != nil {
		return fmt.Errorf("ingest metrics events: %w", err)
	}
	if m.hub != nil {
		payload, _ := json.Marshal(map[string]any{"ts": now, "data": points[len(points)-1]})
		m.hub.Broadcast(ws.TopicMetrics, payload)
	}
	return nil
}
