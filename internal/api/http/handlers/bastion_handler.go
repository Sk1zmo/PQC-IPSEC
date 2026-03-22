package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"pqc-platform/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type BastionHandler struct {
	service *service.BastionService
}

func NewBastionHandler(service *service.BastionService) *BastionHandler {
	return &BastionHandler{service: service}
}

func (h *BastionHandler) List(c *gin.Context) {
	limit, offset := pagination(c, 200)
	items, err := h.service.List(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list bastions"})
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *BastionHandler) Get(c *gin.Context) {
	item, err := h.service.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "bastion not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch bastion"})
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *BastionHandler) Live(c *gin.Context) {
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
			items, err := h.service.List(c.Request.Context(), 200, 0)
			if err != nil {
				c.SSEvent("error", "failed to fetch bastions")
				return true
			}
			bytes, _ := json.Marshal(items)
			c.SSEvent("bastions", string(bytes))
			return true
		}
	})
}
