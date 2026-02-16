package middleware

import (
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type RateLimiter struct {
	mu      sync.Mutex
	records map[string]time.Time
}

func NewRateLimiter() *RateLimiter {
	return &RateLimiter{
		records: make(map[string]time.Time),
	}
}

func (rl *RateLimiter) Limit(duration time.Duration, keyFunc func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := keyFunc(c)

		rl.mu.Lock()
		last, exists := rl.records[key]

		if exists && time.Since(last) < duration {
			rl.mu.Unlock()
			c.JSON(429, gin.H{"error": "Too many requests. Please wait."})
			c.Abort()
			return
		}

		rl.records[key] = time.Now()
		rl.mu.Unlock()

		c.Next()
	}
}
