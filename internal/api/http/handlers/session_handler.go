package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"pqc-platform/internal/domain"
	"pqc-platform/internal/service"

	"github.com/gin-gonic/gin"
)

type SessionHandler struct {
	service *service.SessionService
}

func NewSessionHandler(service *service.SessionService) *SessionHandler {
	return &SessionHandler{service: service}
}

type sessionResponse struct {
	SessionID string `json:"session_id"`
	User      string `json:"user"`
	Bastion   string `json:"bastion"`
	Target    string `json:"target"`
	AuthAlgo  string `json:"auth_algo"`
	KEX       string `json:"kex"`
	Mode      string `json:"mode"`
	Duration  string `json:"duration"`
	Status    string `json:"status"`
}

func (h *SessionHandler) List(c *gin.Context) {
	limit, offset := pagination(c, 500)
	actor := "system"
	if userAny, ok := c.Get("user"); ok {
		if user, ok := userAny.(string); ok {
			actor = user
		}
	}

	items, err := h.service.List(c.Request.Context(), actor, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list sessions"})
		return
	}
	responses := make([]sessionResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, mapSession(item))
	}
	c.JSON(http.StatusOK, responses)
}

func (h *SessionHandler) Live(c *gin.Context) {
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
			items, err := h.service.List(c.Request.Context(), "stream", 500, 0)
			if err != nil {
				c.SSEvent("error", "failed to fetch sessions")
				return true
			}
			responses := make([]sessionResponse, 0, len(items))
			for _, item := range items {
				responses = append(responses, mapSession(item))
			}
			bytes, _ := json.Marshal(responses)
			c.SSEvent("sessions", string(bytes))
			return true
		}
	})
}

func mapSession(item domain.Session) sessionResponse {
	return sessionResponse{
		SessionID: item.SessionID,
		User:      item.User,
		Bastion:   item.Bastion,
		Target:    item.Target,
		AuthAlgo:  item.AuthAlgo,
		KEX:       item.KEX,
		Mode:      item.Mode,
		Duration:  item.Duration,
		Status:    item.Status,
	}
}
