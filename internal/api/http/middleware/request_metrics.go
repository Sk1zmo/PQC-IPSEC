package middleware

import (
	"strconv"
	"time"

	"pqc-platform/internal/telemetry"

	"github.com/gin-gonic/gin"
)

func RequestMetrics(metrics *telemetry.Metrics) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		status := strconv.Itoa(c.Writer.Status())
		metrics.ObserveRequest(c.Request.Method, c.FullPath(), status, time.Since(start))
	}
}
