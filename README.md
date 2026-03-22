# Enterprise PQC Security Platform Backend

Production-grade backend for an Enterprise Post-Quantum Cryptography (PQC) Security Platform.

- Stack: Go + Gin, PostgreSQL, Redis, WebSockets
- Observability: OpenTelemetry traces + Prometheus metrics
- Security: JWT auth, RBAC-ready role checks, rate limiting, audit logs
- Architecture: modular microservice-ready monolith (clean boundaries)

## Features

- Bastion management (`/bastions`, `/bastions/:id`, `/bastions/live`, `/ws/bastions`)
- Session tracking (`/sessions`, `/sessions/live`, `/ws/sessions`)
- IPsec tunnel monitoring (`/tunnels`, `/tunnels/live`, `/ws/tunnels`)
- Telemetry engine (`/metrics/summary`, `/metrics/timeseries`, `/ws/metrics`, `/prometheus`)
- Policy engine (`/policies`, `/policies/evaluate`)
- Simulation mode for enterprise-like traffic (10,000+ nodes)
- Pluggable external ingestion interfaces for SSH/IPsec/TLS sources

## Project Structure

```text
cmd/
  server/
  simulate/
  seed/
  migrate/
internal/
  api/
    http/
    ws/
  app/
  config/
  data/
    db/
    repository/
  domain/
  ingestion/
  policy/
  service/
  simulation/
  telemetry/
migrations/
postman/
```

## Quick Start (Docker)

1. Start all services:

```bash
docker compose up --build
```

2. Health check:

```bash
curl http://localhost:8080/health
```

3. Get JWT token:

```bash
curl -X POST http://localhost:8080/auth/token \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","role":"admin"}'
```

4. Call APIs:

```bash
curl http://localhost:8080/sessions -H "Authorization: Bearer <TOKEN>"
```

## Local Run

1. Copy env:

```bash
cp .env.example .env
```

2. Ensure PostgreSQL + Redis are available and env URLs match.

3. Run migration:

```bash
go run ./cmd/migrate
```

4. Seed initial data:

```bash
go run ./cmd/seed
```

5. Start API server with simulation:

```bash
go run ./cmd/server
```

6. Run simulation-only worker:

```bash
go run ./cmd/simulate
```

## Windows Scripts

- `scripts/seed.ps1` (migrate + seed)
- `scripts/simulate.ps1` (simulation worker)

## API Endpoints

### Auth
- `POST /auth/token`

### Health
- `GET /health`

### Bastions
- `GET /bastions`
- `GET /bastions/:id`
- `GET /bastions/live` (SSE)

### Sessions
- `GET /sessions`
- `GET /sessions/live` (SSE)

### Tunnels
- `GET /tunnels`
- `GET /tunnels/live` (SSE)

### Metrics
- `GET /metrics/summary`
- `GET /metrics/timeseries`
- `GET /prometheus`

### Policies
- `GET /policies`
- `POST /policies`
- `POST /policies/evaluate`

### Audit
- `GET /audit/logs`

## WebSocket Channels

- `GET /ws/bastions`
- `GET /ws/sessions`
- `GET /ws/tunnels`
- `GET /ws/metrics`

All channels push update payloads every 1s in simulation mode.

## Frontend Contract (Session Response Shape)

`GET /sessions` returns data matching UI mock keys:

```json
{
  "session_id": "ssh-9579d3dc",
  "user": "admin",
  "bastion": "BASTION-01",
  "target": "prod-web-01",
  "auth_algo": "Dilithium3",
  "kex": "Kyber768",
  "mode": "PQC-only",
  "duration": "3h 28m",
  "status": "active"
}
```

## Database Schema

Tables:
- `bastions`
- `sessions`
- `tunnels`
- `metrics_timeseries` (time-range partitioned)
- `policies`
- `audit_logs`

Migrations are in `migrations/` and auto-run on startup.

## Postman

Import:
- `postman/pqc-platform.postman_collection.json`

## Performance Notes

- Batch upserts for high-throughput simulated updates
- Topic-based WebSocket fanout
- Indexed query paths for real-time API reads
- 10,000-node default simulation profile (`SIMULATION_NODES=10000`)

## External Ingestion (Pluggable)

Interfaces are defined under `internal/ingestion`:
- `SSHAgentIngestor`
- `IPsecGatewayIngestor`
- `TLSProxyIngestor`

Use `ingestion.Manager` to ingest normalized events into repositories + real-time channels.
