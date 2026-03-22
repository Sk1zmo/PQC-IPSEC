package middleware

import (
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type rateState struct {
	Count       int
	WindowStart time.Time
}

type RateLimiter struct {
	mu              sync.Mutex
	requestsPerMin  int
	clients         map[string]*rateState
	cleanupInterval time.Duration
}

func NewRateLimiter(requestsPerMin int) *RateLimiter {
	rl := &RateLimiter{
		requestsPerMin:  requestsPerMin,
		clients:         make(map[string]*rateState),
		cleanupInterval: 3 * time.Minute,
	}
	go rl.cleanupLoop()
	return rl
}

func (r *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := clientIP(c)
		now := time.Now().UTC()

		r.mu.Lock()
		state, ok := r.clients[ip]
		if !ok {
			state = &rateState{WindowStart: now, Count: 0}
			r.clients[ip] = state
		}

		if now.Sub(state.WindowStart) >= time.Minute {
			state.WindowStart = now
			state.Count = 0
		}
		state.Count++
		allowed := state.Count <= r.requestsPerMin
		r.mu.Unlock()

		if !allowed {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "rate limit exceeded"})
			return
		}
		c.Next()
	}
}

func (r *RateLimiter) cleanupLoop() {
	ticker := time.NewTicker(r.cleanupInterval)
	defer ticker.Stop()
	for range ticker.C {
		cutoff := time.Now().UTC().Add(-10 * time.Minute)
		r.mu.Lock()
		for ip, state := range r.clients {
			if state.WindowStart.Before(cutoff) {
				delete(r.clients, ip)
			}
		}
		r.mu.Unlock()
	}
}

func clientIP(c *gin.Context) string {
	if h := c.GetHeader("X-Forwarded-For"); h != "" {
		return h
	}
	ip, _, err := net.SplitHostPort(c.Request.RemoteAddr)
	if err != nil {
		return c.ClientIP()
	}
	return ip
}
