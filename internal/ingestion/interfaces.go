package ingestion

import "context"

type SSHEvent struct {
	SessionID string
	BastionID string
	Target    string
	AuthAlgo  string
	KEXAlgo   string
	Mode      string
	Status    string
}

type TunnelEvent struct {
	TunnelID    string
	Source      string
	Destination string
	KEM         string
	Auth        string
	Mode        string
	Status      string
}

type MetricsEvent struct {
	HandshakeLatencyMs float64
	AuthLatencyMs      float64
	ThroughputMbps     float64
	FailureRate        float64
	PQCAdoptionPct     float64
}

type SSHAgentIngestor interface {
	Start(context.Context, chan<- SSHEvent) error
}

type IPsecGatewayIngestor interface {
	Start(context.Context, chan<- TunnelEvent) error
}

type TLSProxyIngestor interface {
	Start(context.Context, chan<- MetricsEvent) error
}
