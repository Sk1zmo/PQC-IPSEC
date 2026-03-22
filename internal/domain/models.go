package domain

import "time"

type CryptoMode string

const (
	ModePQCOnly   CryptoMode = "PQC-only"
	ModeHybrid    CryptoMode = "Hybrid"
	ModeClassical CryptoMode = "Classical"
)

type Status string

const (
	StatusActive   Status = "active"
	StatusIdle     Status = "idle"
	StatusDegraded Status = "degraded"
	StatusDown     Status = "down"
)

type Bastion struct {
	ID               string    `json:"id"`
	Region           string    `json:"region"`
	Hostname         string    `json:"hostname"`
	ActiveSessions   int       `json:"active_sessions"`
	AuthAlgorithm    string    `json:"auth_algorithm"`
	KEXAlgorithm     string    `json:"kex_algorithm"`
	CPUUsage         float64   `json:"cpu_usage"`
	UptimeSeconds    int64     `json:"uptime_seconds"`
	PQCCoveragePct   float64   `json:"pqc_coverage_pct"`
	Status           string    `json:"status"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type Session struct {
	SessionID   string    `json:"session_id"`
	User        string    `json:"user"`
	BastionID   string    `json:"bastion_id"`
	Bastion     string    `json:"bastion"`
	Target      string    `json:"target"`
	AuthAlgo    string    `json:"auth_algo"`
	KEXAlgo     string    `json:"kex_algo"`
	KEX         string    `json:"kex"`
	Mode        string    `json:"mode"`
	Duration    string    `json:"duration"`
	DurationSec int64     `json:"duration_sec"`
	Status      string    `json:"status"`
	StartedAt   time.Time `json:"started_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Tunnel struct {
	TunnelID             string    `json:"tunnel_id"`
	Source               string    `json:"source"`
	Destination          string    `json:"destination"`
	KEM                  string    `json:"kem"`
	Auth                 string    `json:"auth"`
	Mode                 string    `json:"mode"`
	DataTransferredMB    float64   `json:"data_transferred_mb"`
	SALifetimeRemainingS int64     `json:"sa_lifetime_remaining_s"`
	SALifetimeRemaining  string    `json:"sa_lifetime_remaining"`
	Status               string    `json:"status"`
	UpdatedAt            time.Time `json:"updated_at"`
}

type MetricsSummary struct {
	HandshakeLatencyMs float64   `json:"handshake_latency_ms"`
	AuthLatencyMs      float64   `json:"auth_latency_ms"`
	ThroughputMbps     float64   `json:"throughput_mbps"`
	FailureRate        float64   `json:"failure_rate"`
	PQCAdoptionPct     float64   `json:"pqc_adoption_pct"`
	ActiveSessions     int       `json:"active_sessions"`
	ActiveTunnels      int       `json:"active_tunnels"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type MetricPoint struct {
	BucketTs           time.Time `json:"bucket_ts"`
	HandshakeLatencyMs float64   `json:"handshake_latency_ms"`
	AuthLatencyMs      float64   `json:"auth_latency_ms"`
	ThroughputMbps     float64   `json:"throughput_mbps"`
	FailureRate        float64   `json:"failure_rate"`
	PQCAdoptionPct     float64   `json:"pqc_adoption_pct"`
}

type Policy struct {
	ID                      string    `json:"id"`
	Name                    string    `json:"name"`
	MinPQCCoveragePct       float64   `json:"min_pqc_coverage_pct"`
	MaxFailureRate          float64   `json:"max_failure_rate"`
	FailOpen                bool      `json:"fail_open"`
	HybridCanaryPct         float64   `json:"hybrid_canary_pct"`
	PriorityOrder           []string  `json:"priority_order"`
	DefaultMode             string    `json:"default_mode"`
	FallbackMode            string    `json:"fallback_mode"`
	EnforceMode             string    `json:"enforce_mode"`
	CreatedBy               string    `json:"created_by"`
	UpdatedAt               time.Time `json:"updated_at"`
	CreatedAt               time.Time `json:"created_at"`
}

type PolicyEvaluationRequest struct {
	PolicyID      string  `json:"policy_id"`
	PQCCoverage   float64 `json:"pqc_coverage_pct"`
	FailureRate   float64 `json:"failure_rate"`
	CurrentMode   string  `json:"current_mode"`
	CurrentAlgo   string  `json:"current_algo"`
	NodeID        string  `json:"node_id"`
	ConnectionRef string  `json:"connection_ref"`
}

type PolicyEvaluationResult struct {
	PolicyID      string    `json:"policy_id"`
	Decision      string    `json:"decision"`
	EnforcedMode  string    `json:"enforced_mode"`
	Reason        string    `json:"reason"`
	AppliedAlgo   string    `json:"applied_algo"`
	FailOpen      bool      `json:"fail_open"`
	EvaluatedAt   time.Time `json:"evaluated_at"`
	ConnectionRef string    `json:"connection_ref"`
}

type AuditLog struct {
	ID         string    `json:"id"`
	Actor      string    `json:"actor"`
	Action     string    `json:"action"`
	TargetType string    `json:"target_type"`
	TargetID   string    `json:"target_id"`
	Payload    string    `json:"payload"`
	CreatedAt  time.Time `json:"created_at"`
}
