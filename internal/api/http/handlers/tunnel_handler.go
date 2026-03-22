package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"pqc-platform/internal/service"

	"github.com/gin-gonic/gin"
)

type TunnelHandler struct {
	service *service.TunnelService
}

func NewTunnelHandler(service *service.TunnelService) *TunnelHandler {
	return &TunnelHandler{service: service}
}

func (h *TunnelHandler) List(c *gin.Context) {
	limit, offset := pagination(c, 500)
	items, err := h.service.List(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list tunnels"})
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *TunnelHandler) Live(c *gin.Context) {
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	c.Stream(func(w io.Writer) bool {
		select {
		case <-c.Request.Context().Done():
			return false
		case <-ticker.C:
			items, err := h.service.List(c.Request.Context(), 500, 0)
			if err != nil {
				c.SSEvent("error", "failed to fetch tunnels")
				return true
			}
			bytes, _ := json.Marshal(items)
			c.SSEvent("tunnels", string(bytes))
			return true
		}
	})
}
