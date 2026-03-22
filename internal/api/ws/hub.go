package ws

import (
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type Topic string

const (
	TopicBastions Topic = "bastions"
	TopicSessions Topic = "sessions"
	TopicTunnels  Topic = "tunnels"
	TopicMetrics  Topic = "metrics"
)

type Client struct {
	Topic Topic
	Conn  *websocket.Conn
	Send  chan []byte
}

type Hub struct {
	mu         sync.RWMutex
	clients    map[Topic]map[*Client]struct{}
	register   chan *Client
	unregister chan *Client
	broadcast  chan Message
}

type Message struct {
	Topic Topic
	Data  []byte
}

func NewHub() *Hub {
	return &Hub{
		clients: map[Topic]map[*Client]struct{}{
			TopicBastions: make(map[*Client]struct{}),
			TopicSessions: make(map[*Client]struct{}),
			TopicTunnels:  make(map[*Client]struct{}),
			TopicMetrics:  make(map[*Client]struct{}),
		},
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan Message, 2048),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client.Topic][client] = struct{}{}
			h.mu.Unlock()
		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client.Topic][client]; ok {
				delete(h.clients[client.Topic], client)
				close(client.Send)
			}
			h.mu.Unlock()
		case message := <-h.broadcast:
			h.mu.RLock()
			targets := make([]*Client, 0, len(h.clients[message.Topic]))
			for client := range h.clients[message.Topic] {
				targets = append(targets, client)
			}
			h.mu.RUnlock()

			stale := make([]*Client, 0)
			for _, client := range targets {
				select {
				case client.Send <- message.Data:
				default:
					stale = append(stale, client)
				}
			}

			if len(stale) > 0 {
				h.mu.Lock()
				for _, client := range stale {
					if _, ok := h.clients[client.Topic][client]; ok {
						delete(h.clients[client.Topic], client)
						close(client.Send)
					}
				}
				h.mu.Unlock()
			}
		}
	}
}

func (h *Hub) Register(client *Client) {
	h.register <- client
}

func (h *Hub) Unregister(client *Client) {
	h.unregister <- client
}

func (h *Hub) Broadcast(topic Topic, payload []byte) {
	h.broadcast <- Message{Topic: topic, Data: payload}
}

func (h *Hub) Count(topic Topic) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients[topic])
}

func (c *Client) WritePump(onClose func()) {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		onClose()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			_ = c.Conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if !ok {
				_ = c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.Conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *Client) ReadPump(onClose func()) {
	defer func() {
		onClose()
		c.Conn.Close()
	}()
	c.Conn.SetReadLimit(1024)
	_ = c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.Conn.SetPongHandler(func(string) error {
		_ = c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		if _, _, err := c.Conn.ReadMessage(); err != nil {
			return
		}
	}
}
