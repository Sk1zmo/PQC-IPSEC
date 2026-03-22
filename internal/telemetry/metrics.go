package telemetry

import (
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Metrics struct {
	HTTPRequests        *prometheus.CounterVec
	HTTPDuration        *prometheus.HistogramVec
	WSConnections       *prometheus.GaugeVec
	SimulationTicks     prometheus.Counter
	PolicyEvaluations   prometheus.Counter
	PQCAdoption         prometheus.Gauge
	FailureRate         prometheus.Gauge
	HandshakeLatencyMs  prometheus.Gauge
	AuthLatencyMs       prometheus.Gauge
	ThroughputMbps      prometheus.Gauge
}

func NewMetrics() *Metrics {
	m := &Metrics{
		HTTPRequests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "pqc",
			Subsystem: "http",
			Name:      "requests_total",
			Help:      "Total HTTP requests",
		}, []string{"method", "path", "status"}),
		HTTPDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: "pqc",
			Subsystem: "http",
			Name:      "request_duration_seconds",
			Help:      "HTTP request latency",
			Buckets:   []float64{0.005, 0.01, 0.025, 0.05, 0.075, 0.1, 0.2, 0.5, 1, 2},
		}, []string{"method", "path", "status"}),
		WSConnections: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: "pqc",
			Subsystem: "ws",
			Name:      "connections",
			Help:      "Current WebSocket connections",
		}, []string{"channel"}),
		SimulationTicks: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "pqc",
			Subsystem: "sim",
			Name:      "ticks_total",
			Help:      "Simulation ticks executed",
		}),
		PolicyEvaluations: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "pqc",
			Subsystem: "policy",
			Name:      "evaluations_total",
			Help:      "Policy evaluations",
		}),
		PQCAdoption: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "pqc",
			Subsystem: "metrics",
			Name:      "adoption_pct",
			Help:      "Current PQC adoption percentage",
		}),
		FailureRate: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "pqc",
			Subsystem: "metrics",
			Name:      "failure_rate",
			Help:      "Current failure rate",
		}),
		HandshakeLatencyMs: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "pqc",
			Subsystem: "metrics",
			Name:      "handshake_latency_ms",
			Help:      "Current handshake latency",
		}),
		AuthLatencyMs: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "pqc",
			Subsystem: "metrics",
			Name:      "auth_latency_ms",
			Help:      "Current authentication latency",
		}),
		ThroughputMbps: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "pqc",
			Subsystem: "metrics",
			Name:      "throughput_mbps",
			Help:      "Current throughput",
		}),
	}

	prometheus.MustRegister(
		m.HTTPRequests,
		m.HTTPDuration,
		m.WSConnections,
		m.SimulationTicks,
		m.PolicyEvaluations,
		m.PQCAdoption,
		m.FailureRate,
		m.HandshakeLatencyMs,
		m.AuthLatencyMs,
		m.ThroughputMbps,
	)

	return m
}

func (m *Metrics) PrometheusHandler() http.Handler {
	return promhttp.Handler()
}

func (m *Metrics) ObserveRequest(method, path, status string, dur time.Duration) {
	m.HTTPRequests.WithLabelValues(method, path, status).Inc()
	m.HTTPDuration.WithLabelValues(method, path, status).Observe(dur.Seconds())
}

func (m *Metrics) SetSummary(adoptionPct, failureRate, handshakeMs, authMs, throughput float64) {
	m.PQCAdoption.Set(adoptionPct)
	m.FailureRate.Set(failureRate)
	m.HandshakeLatencyMs.Set(handshakeMs)
	m.AuthLatencyMs.Set(authMs)
	m.ThroughputMbps.Set(throughput)
}
