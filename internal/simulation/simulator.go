package simulation

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"
	"sync"
	"time"

	"pqc-platform/internal/api/ws"
	"pqc-platform/internal/config"
	"pqc-platform/internal/data/repository"
	"pqc-platform/internal/domain"
	"pqc-platform/internal/service"
	"pqc-platform/internal/telemetry"
)

var (
	kemAlgos  = []string{"Kyber512", "Kyber768", "Kyber1024"}
	authAlgos = []string{"Dilithium2", "Dilithium3", "Dilithium5", "Falcon", "SPHINCS+", "Ed25519"}
	regions   = []string{"us-east-1", "us-west-2", "eu-central-1", "ap-south-1", "sa-east-1"}
	users     = []string{"admin", "devops", "sre", "secops", "platform"}
	targets   = []string{"prod-web-01", "prod-web-02", "prod-db-01", "prod-api-01", "dr-cache-01", "siem-collector"}
)

type Simulator struct {
	cfg            config.Config
	bastionRepo    repository.BastionRepository
	sessionRepo    repository.SessionRepository
	tunnelRepo     repository.TunnelRepository
	metricsService *service.MetricsService
	policyService  *service.PolicyService
	hub            *ws.Hub
	metrics        *telemetry.Metrics

	mu                 sync.Mutex
	rng                *rand.Rand
	initialized        bool
	bastions           []domain.Bastion
	sessions           map[string]domain.Session
	tunnels            []domain.Tunnel
	bastionSessionCnt  map[string]int
	lastEnforcedMode   string
}

func NewSimulator(
	cfg config.Config,
	bastionRepo repository.BastionRepository,
	sessionRepo repository.SessionRepository,
	tunnelRepo repository.TunnelRepository,
	metricsService *service.MetricsService,
	policyService *service.PolicyService,
	hub *ws.Hub,
	metrics *telemetry.Metrics,
) *Simulator {
	return &Simulator{
		cfg:               cfg,
		bastionRepo:       bastionRepo,
		sessionRepo:       sessionRepo,
		tunnelRepo:        tunnelRepo,
		metricsService:    metricsService,
		policyService:     policyService,
		hub:               hub,
		metrics:           metrics,
		rng:               rand.New(rand.NewSource(time.Now().UnixNano())),
		sessions:          make(map[string]domain.Session),
		bastionSessionCnt: make(map[string]int),
		lastEnforcedMode:  string(domain.ModeHybrid),
	}
}

func (s *Simulator) Seed(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.buildInitialState()
	if err := s.persistAll(ctx); err != nil {
		return err
	}
	s.initialized = true

	summary := s.currentSummary(time.Now().UTC())
	if err := s.metricsService.RecordPoints(ctx, []domain.MetricPoint{summaryToPoint(summary)}); err != nil {
		return err
	}
	s.broadcastState(summary, nil, nil, nil)
	return nil
}

func (s *Simulator) Start(ctx context.Context) error {
	if !s.initialized {
		if err := s.Seed(ctx); err != nil {
			return err
		}
	}

	ticker := time.NewTicker(s.cfg.SimulationTick)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := s.tick(ctx); err != nil {
				return err
			}
		}
	}
}

func (s *Simulator) tick(ctx context.Context) error {
	s.mu.Lock()
	now := time.Now().UTC()

	changedSessions := s.mutateSessions(now)
	changedBastions := s.mutateBastions(now)
	changedTunnels := s.mutateTunnels(now)
	summary := s.currentSummary(now)
	point := summaryToPoint(summary)

	evalReq := domain.PolicyEvaluationRequest{
		PQCCoverage:   summary.PQCAdoptionPct,
		FailureRate:   summary.FailureRate,
		CurrentMode:   s.lastEnforcedMode,
		CurrentAlgo:   "Kyber768",
		NodeID:        "sim-cluster",
		ConnectionRef: fmt.Sprintf("tick-%d", now.Unix()),
	}
	if result, err := s.policyService.Evaluate(ctx, evalReq); err == nil {
		s.lastEnforcedMode = result.EnforcedMode
		s.applyEnforcedMode(result.EnforcedMode, changedSessions, changedTunnels)
	}
	s.mu.Unlock()

	s.metrics.SimulationTicks.Inc()

	if err := s.persistTick(ctx, changedBastions, changedSessions, changedTunnels, point); err != nil {
		return err
	}

	s.broadcastState(summary, changedBastions, changedSessions, changedTunnels)
	return nil
}

func (s *Simulator) buildInitialState() {
	now := time.Now().UTC()
	nodes := s.cfg.SimulationNodes
	s.bastions = make([]domain.Bastion, 0, nodes)
	s.tunnels = make([]domain.Tunnel, 0, max(500, nodes/4))
	s.sessions = make(map[string]domain.Session, nodes*2)
	s.bastionSessionCnt = make(map[string]int, nodes)

	for i := 0; i < nodes; i++ {
		id := fmt.Sprintf("bst-%05d", i+1)
		hostname := fmt.Sprintf("BASTION-%05d", i+1)
		coverage := clamp(58+s.rng.Float64()*40, 0, 100)
		mode := s.sampleMode(coverage)
		b := domain.Bastion{
			ID:             id,
			Region:         pick(s.rng, regions),
			Hostname:       hostname,
			ActiveSessions: 0,
			AuthAlgorithm:  pick(s.rng, authAlgos),
			KEXAlgorithm:   pick(s.rng, kemAlgos),
			CPUUsage:       clamp(20+s.rng.Float64()*60, 1, 99),
			UptimeSeconds:  int64(3600 + s.rng.Intn(3600*24*20)),
			PQCCoveragePct: coverage,
			Status:         statusFromMode(mode),
			UpdatedAt:      now,
		}
		s.bastions = append(s.bastions, b)

		sessionCount := 1 + s.rng.Intn(4)
		for j := 0; j < sessionCount; j++ {
			duration := int64(90 + s.rng.Intn(3600*5))
			started := now.Add(-time.Duration(duration) * time.Second)
			sessionMode := s.sampleMode(coverage)
			status := statusFromMode(sessionMode)
			if s.rng.Float64() < 0.2 {
				status = string(domain.StatusIdle)
			}
			session := domain.Session{
				SessionID:   fmt.Sprintf("ssh-%08x", s.rng.Uint32()),
				User:        pick(s.rng, users),
				BastionID:   id,
				Bastion:     hostname,
				Target:      pick(s.rng, targets),
				AuthAlgo:    pick(s.rng, authAlgos),
				KEXAlgo:     pick(s.rng, kemAlgos),
				KEX:         "",
				Mode:        sessionMode,
				DurationSec: duration,
				Status:      status,
				StartedAt:   started,
				UpdatedAt:   now,
			}
			s.sessionNormalize(&session)
			s.sessions[session.SessionID] = session
			if status == string(domain.StatusActive) {
				s.bastionSessionCnt[id]++
			}
		}
	}

	for i := range s.bastions {
		s.bastions[i].ActiveSessions = s.bastionSessionCnt[s.bastions[i].ID]
	}

	tunnelCount := max(700, nodes/5)
	for i := 0; i < tunnelCount; i++ {
		source := fmt.Sprintf("edge-%03d", 1+s.rng.Intn(400))
		destination := fmt.Sprintf("core-%03d", 1+s.rng.Intn(500))
		mode := s.sampleMode(75 + s.rng.Float64()*20)
		tunnel := domain.Tunnel{
			TunnelID:             fmt.Sprintf("ipsec-%08x", s.rng.Uint32()),
			Source:               source,
			Destination:          destination,
			KEM:                  pick(s.rng, kemAlgos),
			Auth:                 pick(s.rng, authAlgos),
			Mode:                 mode,
			DataTransferredMB:    500 + s.rng.Float64()*30000,
			SALifetimeRemainingS: int64(1800 + s.rng.Intn(3600*8)),
			Status:               string(domain.StatusActive),
			UpdatedAt:            now,
		}
		s.tunnels = append(s.tunnels, tunnel)
	}
}

func (s *Simulator) mutateBastions(now time.Time) []domain.Bastion {
	if len(s.bastions) == 0 {
		return nil
	}
	updates := max(200, len(s.bastions)/45)
	if updates > 2500 {
		updates = 2500
	}

	changedIdx := make(map[int]struct{}, updates)
	for len(changedIdx) < updates {
		changedIdx[s.rng.Intn(len(s.bastions))] = struct{}{}
	}
	changed := make([]domain.Bastion, 0, len(changedIdx))
	for idx := range changedIdx {
		b := s.bastions[idx]
		b.CPUUsage = clamp(b.CPUUsage+(s.rng.Float64()*16-8), 2, 99)
		b.PQCCoveragePct = clamp(b.PQCCoveragePct+(s.rng.Float64()*3-1.5), 35, 100)
		b.AuthAlgorithm = driftAlgo(s.rng, b.AuthAlgorithm, authAlgos, 0.08)
		b.KEXAlgorithm = driftAlgo(s.rng, b.KEXAlgorithm, kemAlgos, 0.12)
		b.UptimeSeconds += int64(s.cfg.SimulationTick.Seconds())
		if s.rng.Float64() < 0.01 {
			b.Status = string(domain.StatusDegraded)
		} else {
			b.Status = string(domain.StatusActive)
		}
		b.ActiveSessions = s.bastionSessionCnt[b.ID]
		b.UpdatedAt = now
		s.bastions[idx] = b
		changed = append(changed, b)
	}
	sort.Slice(changed, func(i, j int) bool { return changed[i].Hostname < changed[j].Hostname })
	return changed
}

func (s *Simulator) mutateSessions(now time.Time) []domain.Session {
	if len(s.sessions) == 0 {
		return nil
	}

	sessionTarget := max(s.cfg.SimulationNodes, int(float64(s.cfg.SimulationNodes)*1.5+s.rng.Float64()*1200-600))
	if len(s.sessions) < sessionTarget {
		toAdd := min(1200, sessionTarget-len(s.sessions))
		for i := 0; i < toAdd; i++ {
			b := s.bastions[s.rng.Intn(len(s.bastions))]
			mode := s.sampleMode(b.PQCCoveragePct)
			session := domain.Session{
				SessionID:   fmt.Sprintf("ssh-%08x", s.rng.Uint32()),
				User:        pick(s.rng, users),
				BastionID:   b.ID,
				Bastion:     b.Hostname,
				Target:      pick(s.rng, targets),
				AuthAlgo:    pick(s.rng, authAlgos),
				KEXAlgo:     pick(s.rng, kemAlgos),
				Mode:        mode,
				DurationSec: int64(20 + s.rng.Intn(300)),
				Status:      string(domain.StatusActive),
				StartedAt:   now,
				UpdatedAt:   now,
			}
			s.sessionNormalize(&session)
			s.sessions[session.SessionID] = session
		}
	}

	updateBudget := min(2500, max(200, len(s.sessions)/40))
	changed := make([]domain.Session, 0, updateBudget)
	removed := make([]string, 0)
	for id, session := range s.sessions {
		if len(changed) >= updateBudget {
			break
		}
		if s.rng.Float64() > 0.15 {
			continue
		}
		session.DurationSec += int64(s.cfg.SimulationTick.Seconds())
		if s.rng.Float64() < 0.18 {
			session.Status = string(domain.StatusIdle)
		} else {
			session.Status = string(domain.StatusActive)
		}
		if s.rng.Float64() < 0.04 {
			session.Mode = s.sampleMode(55 + s.rng.Float64()*40)
		}
		session.UpdatedAt = now
		s.sessionNormalize(&session)
		s.sessions[id] = session
		changed = append(changed, session)

		if len(s.sessions) > sessionTarget && s.rng.Float64() < 0.03 {
			removed = append(removed, id)
		}
	}

	for _, id := range removed {
		delete(s.sessions, id)
	}

	s.recalculateBastionSessionCount()
	if len(changed) > 1600 {
		changed = changed[:1600]
	}
	return changed
}

func (s *Simulator) mutateTunnels(now time.Time) []domain.Tunnel {
	if len(s.tunnels) == 0 {
		return nil
	}
	updates := max(120, len(s.tunnels)/30)
	if updates > 1200 {
		updates = 1200
	}
	changed := make([]domain.Tunnel, 0, updates)
	for i := 0; i < updates; i++ {
		idx := s.rng.Intn(len(s.tunnels))
		t := s.tunnels[idx]
		t.DataTransferredMB += 20 + s.rng.Float64()*400
		t.SALifetimeRemainingS -= int64(s.cfg.SimulationTick.Seconds())
		if t.SALifetimeRemainingS <= 0 {
			t.SALifetimeRemainingS = int64(1800 + s.rng.Intn(3600*6))
			t.Mode = s.sampleMode(60 + s.rng.Float64()*30)
			t.KEM = pick(s.rng, kemAlgos)
			t.Auth = pick(s.rng, authAlgos)
		}
		if s.rng.Float64() < 0.015 {
			t.Status = string(domain.StatusDegraded)
		} else {
			t.Status = string(domain.StatusActive)
		}
		t.UpdatedAt = now
		s.tunnels[idx] = t
		changed = append(changed, t)
	}
	return changed
}

func (s *Simulator) currentSummary(now time.Time) domain.MetricsSummary {
	if len(s.bastions) == 0 {
		return domain.MetricsSummary{UpdatedAt: now}
	}

	var coverage float64
	degraded := 0
	for _, b := range s.bastions {
		coverage += b.PQCCoveragePct
		if b.Status == string(domain.StatusDegraded) {
			degraded++
		}
	}
	coverage /= float64(len(s.bastions))

	failureBase := float64(degraded) / float64(len(s.bastions))
	failureRate := clamp(0.003+failureBase*0.75+s.rng.Float64()*0.012, 0, 0.5)
	handshake := clamp(20+s.rng.Float64()*28+failureRate*120, 8, 300)
	auth := clamp(8+s.rng.Float64()*22+failureRate*95, 4, 250)
	throughput := clamp(1300+s.rng.Float64()*2600-failureRate*950, 100, 12000)

	if s.rng.Float64() < 0.03 {
		spike := 40 + s.rng.Float64()*120
		handshake += spike
		auth += spike * 0.7
		failureRate = clamp(failureRate+0.02+s.rng.Float64()*0.03, 0, 1)
	}

	return domain.MetricsSummary{
		HandshakeLatencyMs: handshake,
		AuthLatencyMs:      auth,
		ThroughputMbps:     throughput,
		FailureRate:        failureRate,
		PQCAdoptionPct:     coverage,
		ActiveSessions:     s.activeSessionsCount(),
		ActiveTunnels:      s.activeTunnelsCount(),
		UpdatedAt:          now,
	}
}

func (s *Simulator) persistAll(ctx context.Context) error {
	if err := upsertBastionsChunked(ctx, s.bastionRepo, s.bastions, 1000); err != nil {
		return err
	}
	if err := upsertSessionsChunked(ctx, s.sessionRepo, mapToSlice(s.sessions), 1000); err != nil {
		return err
	}
	if err := upsertTunnelsChunked(ctx, s.tunnelRepo, s.tunnels, 1000); err != nil {
		return err
	}
	return nil
}

func (s *Simulator) persistTick(ctx context.Context, bastions []domain.Bastion, sessions []domain.Session, tunnels []domain.Tunnel, point domain.MetricPoint) error {
	if err := upsertBastionsChunked(ctx, s.bastionRepo, bastions, 500); err != nil {
		return err
	}
	if err := upsertSessionsChunked(ctx, s.sessionRepo, sessions, 500); err != nil {
		return err
	}
	if err := upsertTunnelsChunked(ctx, s.tunnelRepo, tunnels, 500); err != nil {
		return err
	}
	if err := s.metricsService.RecordPoints(ctx, []domain.MetricPoint{point}); err != nil {
		return err
	}
	return nil
}

func (s *Simulator) applyEnforcedMode(mode string, sessions []domain.Session, tunnels []domain.Tunnel) {
	mode = strings.TrimSpace(mode)
	if mode == "" {
		return
	}
	for i := range sessions {
		if s.rng.Float64() < 0.2 {
			sessions[i].Mode = mode
			s.sessions[sessions[i].SessionID] = sessions[i]
		}
	}
	if len(s.tunnels) == 0 {
		return
	}
	for i := range tunnels {
		if s.rng.Float64() < 0.2 {
			updated := tunnels[i]
			updated.Mode = mode
			tunnels[i] = updated
			for j := range s.tunnels {
				if s.tunnels[j].TunnelID == updated.TunnelID {
					s.tunnels[j] = updated
					break
				}
			}
		}
	}
}

func (s *Simulator) recalculateBastionSessionCount() {
	s.bastionSessionCnt = make(map[string]int, len(s.bastionSessionCnt))
	for _, session := range s.sessions {
		if session.Status == string(domain.StatusActive) {
			s.bastionSessionCnt[session.BastionID]++
		}
	}
}

func (s *Simulator) activeSessionsCount() int {
	count := 0
	for _, session := range s.sessions {
		if session.Status == string(domain.StatusActive) {
			count++
		}
	}
	return count
}

func (s *Simulator) activeTunnelsCount() int {
	count := 0
	for _, t := range s.tunnels {
		if t.Status == string(domain.StatusActive) {
			count++
		}
	}
	return count
}

func (s *Simulator) sessionNormalize(session *domain.Session) {
	session.KEX = session.KEXAlgo
	session.Duration = humanizeDuration(session.DurationSec)
}

func (s *Simulator) broadcastState(summary domain.MetricsSummary, bastions []domain.Bastion, sessions []domain.Session, tunnels []domain.Tunnel) {
	if s.hub == nil {
		return
	}

	if len(bastions) > 0 {
		payload := map[string]any{"ts": time.Now().UTC(), "data": bastions}
		if bytes, err := json.Marshal(payload); err == nil {
			s.hub.Broadcast(ws.TopicBastions, bytes)
		}
	}
	if len(sessions) > 0 {
		trimmed := sessions
		if len(trimmed) > 400 {
			trimmed = trimmed[:400]
		}
		streamItems := make([]map[string]any, 0, len(trimmed))
		for _, item := range trimmed {
			streamItems = append(streamItems, map[string]any{
				"session_id": item.SessionID,
				"user":       item.User,
				"bastion":    item.Bastion,
				"target":     item.Target,
				"auth_algo":  item.AuthAlgo,
				"kex":        item.KEXAlgo,
				"mode":       item.Mode,
				"duration":   humanizeDuration(item.DurationSec),
				"status":     item.Status,
			})
		}
		payload := map[string]any{"ts": time.Now().UTC(), "data": streamItems}
		if bytes, err := json.Marshal(payload); err == nil {
			s.hub.Broadcast(ws.TopicSessions, bytes)
		}
	}
	if len(tunnels) > 0 {
		payload := map[string]any{"ts": time.Now().UTC(), "data": tunnels}
		if bytes, err := json.Marshal(payload); err == nil {
			s.hub.Broadcast(ws.TopicTunnels, bytes)
		}
	}
	if bytes, err := json.Marshal(map[string]any{"ts": time.Now().UTC(), "data": summary}); err == nil {
		s.hub.Broadcast(ws.TopicMetrics, bytes)
	}
}

func upsertBastionsChunked(ctx context.Context, repo repository.BastionRepository, items []domain.Bastion, size int) error {
	for start := 0; start < len(items); start += size {
		end := min(len(items), start+size)
		if err := repo.UpsertBatch(ctx, items[start:end]); err != nil {
			return err
		}
	}
	return nil
}

func upsertSessionsChunked(ctx context.Context, repo repository.SessionRepository, items []domain.Session, size int) error {
	for start := 0; start < len(items); start += size {
		end := min(len(items), start+size)
		if err := repo.UpsertBatch(ctx, items[start:end]); err != nil {
			return err
		}
	}
	return nil
}

func upsertTunnelsChunked(ctx context.Context, repo repository.TunnelRepository, items []domain.Tunnel, size int) error {
	for start := 0; start < len(items); start += size {
		end := min(len(items), start+size)
		if err := repo.UpsertBatch(ctx, items[start:end]); err != nil {
			return err
		}
	}
	return nil
}

func mapToSlice(m map[string]domain.Session) []domain.Session {
	out := make([]domain.Session, 0, len(m))
	for _, item := range m {
		out = append(out, item)
	}
	return out
}

func summaryToPoint(summary domain.MetricsSummary) domain.MetricPoint {
	return domain.MetricPoint{
		BucketTs:           summary.UpdatedAt,
		HandshakeLatencyMs: summary.HandshakeLatencyMs,
		AuthLatencyMs:      summary.AuthLatencyMs,
		ThroughputMbps:     summary.ThroughputMbps,
		FailureRate:        summary.FailureRate,
		PQCAdoptionPct:     summary.PQCAdoptionPct,
	}
}

func pick(rng *rand.Rand, options []string) string {
	return options[rng.Intn(len(options))]
}

func clamp(v, minVal, maxVal float64) float64 {
	return math.Max(minVal, math.Min(maxVal, v))
}

func statusFromMode(mode string) string {
	if mode == string(domain.ModeClassical) {
		return string(domain.StatusIdle)
	}
	return string(domain.StatusActive)
}

func driftAlgo(rng *rand.Rand, current string, options []string, probability float64) string {
	if rng.Float64() < probability {
		return pick(rng, options)
	}
	return current
}

func (s *Simulator) sampleMode(coverage float64) string {
	roll := s.rng.Float64() * 100
	if coverage >= 85 {
		if roll < 60 {
			return string(domain.ModePQCOnly)
		}
		if roll < 95 {
			return string(domain.ModeHybrid)
		}
		return string(domain.ModeClassical)
	}
	if coverage >= 60 {
		if roll < 25 {
			return string(domain.ModePQCOnly)
		}
		if roll < 88 {
			return string(domain.ModeHybrid)
		}
		return string(domain.ModeClassical)
	}
	if roll < 15 {
		return string(domain.ModePQCOnly)
	}
	if roll < 70 {
		return string(domain.ModeHybrid)
	}
	return string(domain.ModeClassical)
}

func humanizeDuration(seconds int64) string {
	h := seconds / 3600
	m := (seconds % 3600) / 60
	s := seconds % 60
	if h > 0 {
		return fmt.Sprintf("%dh %dm", h, m)
	}
	if m > 0 {
		return fmt.Sprintf("%dm %ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

