CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS bastions (
    id TEXT PRIMARY KEY,
    region TEXT NOT NULL,
    hostname TEXT NOT NULL UNIQUE,
    active_sessions INTEGER NOT NULL DEFAULT 0,
    auth_algorithm TEXT NOT NULL,
    kex_algorithm TEXT NOT NULL,
    cpu_usage DOUBLE PRECISION NOT NULL,
    uptime_seconds BIGINT NOT NULL DEFAULT 0,
    pqc_coverage_pct DOUBLE PRECISION NOT NULL,
    status TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_bastions_region ON bastions(region);
CREATE INDEX IF NOT EXISTS idx_bastions_updated_at ON bastions(updated_at DESC);

CREATE TABLE IF NOT EXISTS sessions (
    session_id TEXT PRIMARY KEY,
    username TEXT NOT NULL,
    bastion_id TEXT NOT NULL REFERENCES bastions(id) ON DELETE CASCADE,
    target TEXT NOT NULL,
    auth_algo TEXT NOT NULL,
    kex_algo TEXT NOT NULL,
    mode TEXT NOT NULL,
    duration_sec BIGINT NOT NULL DEFAULT 0,
    status TEXT NOT NULL,
    started_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_sessions_bastion_status ON sessions(bastion_id, status);
CREATE INDEX IF NOT EXISTS idx_sessions_updated_at ON sessions(updated_at DESC);
CREATE INDEX IF NOT EXISTS idx_sessions_mode ON sessions(mode);

CREATE TABLE IF NOT EXISTS tunnels (
    tunnel_id TEXT PRIMARY KEY,
    source TEXT NOT NULL,
    destination TEXT NOT NULL,
    kem TEXT NOT NULL,
    auth TEXT NOT NULL,
    mode TEXT NOT NULL,
    data_transferred_mb DOUBLE PRECISION NOT NULL DEFAULT 0,
    sa_lifetime_remaining_s BIGINT NOT NULL,
    status TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_tunnels_updated_at ON tunnels(updated_at DESC);
CREATE INDEX IF NOT EXISTS idx_tunnels_status ON tunnels(status);
CREATE INDEX IF NOT EXISTS idx_tunnels_mode ON tunnels(mode);

CREATE TABLE IF NOT EXISTS metrics_timeseries (
    bucket_ts TIMESTAMPTZ NOT NULL,
    handshake_latency_ms DOUBLE PRECISION NOT NULL,
    auth_latency_ms DOUBLE PRECISION NOT NULL,
    throughput_mbps DOUBLE PRECISION NOT NULL,
    failure_rate DOUBLE PRECISION NOT NULL,
    pqc_adoption_pct DOUBLE PRECISION NOT NULL
) PARTITION BY RANGE(bucket_ts);

CREATE TABLE IF NOT EXISTS metrics_timeseries_default
PARTITION OF metrics_timeseries DEFAULT;

CREATE INDEX IF NOT EXISTS idx_metrics_timeseries_bucket_ts ON metrics_timeseries(bucket_ts DESC);

CREATE TABLE IF NOT EXISTS policies (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    min_pqc_coverage_pct DOUBLE PRECISION NOT NULL,
    max_failure_rate DOUBLE PRECISION NOT NULL,
    fail_open BOOLEAN NOT NULL DEFAULT false,
    hybrid_canary_pct DOUBLE PRECISION NOT NULL DEFAULT 0,
    priority_order TEXT[] NOT NULL,
    default_mode TEXT NOT NULL,
    fallback_mode TEXT NOT NULL,
    enforce_mode TEXT NOT NULL DEFAULT '',
    created_by TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_policies_created_at ON policies(created_at DESC);

CREATE TABLE IF NOT EXISTS audit_logs (
    id TEXT PRIMARY KEY,
    actor TEXT NOT NULL,
    action TEXT NOT NULL,
    target_type TEXT NOT NULL,
    target_id TEXT NOT NULL,
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at ON audit_logs(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_logs_action ON audit_logs(action);
