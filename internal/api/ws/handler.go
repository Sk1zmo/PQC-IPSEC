package ws

import (
	"net/http"

	"pqc-platform/internal/telemetry"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type Handler struct {
	hub      *Hub
	metrics  *telemetry.Metrics
	upgrader websocket.Upgrader
}

func NewHandler(hub *Hub, metrics *telemetry.Metrics) *Handler {
	return &Handler{
		hub:     hub,
		metrics: metrics,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(*http.Request) bool {
				return true
			},
		},
	}
}

func (h *Handler) ServeTopic(topic Topic) gin.HandlerFunc {
	return func(c *gin.Context) {
		conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "websocket upgrade failed"})
			return
		}

		client := &Client{
			Topic: topic,
			Conn:  conn,
			Send:  make(chan []byte, 512),
		}
		h.hub.Register(client)
		h.metrics.WSConnections.WithLabelValues(string(topic)).Set(float64(h.hub.Count(topic)))

		onClose := func() {
			h.hub.Unregister(client)
			h.metrics.WSConnections.WithLabelValues(string(topic)).Set(float64(h.hub.Count(topic)))
		}

		go client.WritePump(onClose)
		go client.ReadPump(onClose)
	}
}
