package policy

import (
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"sort"
	"strings"
	"time"

	"pqc-platform/internal/domain"
)

type Engine struct{}

func NewEngine() *Engine {
	return &Engine{}
}

func (e *Engine) Evaluate(policy domain.Policy, req domain.PolicyEvaluationRequest) domain.PolicyEvaluationResult {
	result := domain.PolicyEvaluationResult{
		PolicyID:      policy.ID,
		EvaluatedAt:   time.Now().UTC(),
		FailOpen:      policy.FailOpen,
		ConnectionRef: req.ConnectionRef,
		AppliedAlgo:   firstOr(policy.PriorityOrder, req.CurrentAlgo),
	}

	if req.FailureRate > policy.MaxFailureRate {
		if policy.FailOpen {
			result.Decision = "fallback"
			result.EnforcedMode = policy.FallbackMode
			result.Reason = fmt.Sprintf("failure_rate %.3f above threshold %.3f (fail-open fallback)", req.FailureRate, policy.MaxFailureRate)
			return result
		}
		result.Decision = "fail_closed"
		result.EnforcedMode = string(domain.ModeClassical)
		result.Reason = fmt.Sprintf("failure_rate %.3f above threshold %.3f (fail-closed)", req.FailureRate, policy.MaxFailureRate)
		return result
	}

	if req.PQCCoverage < policy.MinPQCCoveragePct {
		result.Decision = "enforce_hybrid"
		result.EnforcedMode = string(domain.ModeHybrid)
		result.Reason = fmt.Sprintf("pqc_coverage %.2f below threshold %.2f", req.PQCCoverage, policy.MinPQCCoveragePct)
		return result
	}

	if policy.EnforceMode != "" {
		result.Decision = "enforce"
		result.EnforcedMode = policy.EnforceMode
		result.Reason = "enforce_mode configured"
		return result
	}

	if policy.HybridCanaryPct > 0 && shouldCanary(req.ConnectionRef+req.NodeID, policy.HybridCanaryPct) {
		result.Decision = "canary"
		result.EnforcedMode = string(domain.ModeHybrid)
		result.Reason = fmt.Sprintf("connection selected in %.2f%% canary rollout", policy.HybridCanaryPct)
		return result
	}

	result.Decision = "allow"
	if req.CurrentMode != "" {
		result.EnforcedMode = req.CurrentMode
	} else {
		result.EnforcedMode = policy.DefaultMode
	}
	result.Reason = "within policy thresholds"
	return result
}

func firstOr(values []string, fallback string) string {
	if len(values) > 0 {
		sorted := append([]string(nil), values...)
		sort.Strings(sorted)
		return sorted[0]
	}
	return fallback
}

func shouldCanary(key string, pct float64) bool {
	if pct <= 0 {
		return false
	}
	if pct >= 100 {
		return true
	}
	h := sha1.Sum([]byte(strings.ToLower(strings.TrimSpace(key))))
	val := binary.BigEndian.Uint32(h[:4]) % 10000
	threshold := uint32(pct * 100)
	return val < threshold
}
