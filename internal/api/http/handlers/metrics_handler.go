package handlers

import (
	"net/http"
	"strconv"
	"time"

	"pqc-platform/internal/service"

	"github.com/gin-gonic/gin"
)

type MetricsHandler struct {
	service *service.MetricsService
}

func NewMetricsHandler(service *service.MetricsService) *MetricsHandler {
	return &MetricsHandler{service: service}
}

func (h *MetricsHandler) Summary(c *gin.Context) {
	summary, err := h.service.Summary(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load metrics summary"})
		return
	}
	c.JSON(http.StatusOK, summary)
}

func (h *MetricsHandler) TimeSeries(c *gin.Context) {
	until := time.Now().UTC()
	since := until.Add(-30 * time.Minute)

	if raw := c.Query("since"); raw != "" {
		if parsed, err := time.Parse(time.RFC3339, raw); err == nil {
			since = parsed
		}
	}
	if raw := c.Query("until"); raw != "" {
		if parsed, err := time.Parse(time.RFC3339, raw); err == nil {
			until = parsed
		}
	}

	limit := 600
	if raw := c.Query("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 && parsed <= 5000 {
			limit = parsed
		}
	}

	series, err := h.service.TimeSeries(c.Request.Context(), since, until, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load metrics timeseries"})
		return
	}
	c.JSON(http.StatusOK, series)
}
