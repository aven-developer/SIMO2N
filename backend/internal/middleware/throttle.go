package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"o2sn-backend/internal/response"
)

type visitor struct {
	count    int
	lastSeen time.Time
}

// Throttle creates a rate-limiting middleware.
// maxAttempts is the maximum number of requests allowed per window duration.
func Throttle(maxAttempts int, window time.Duration) gin.HandlerFunc {
	var mu sync.Mutex
	visitors := make(map[string]*visitor)

	// Background cleanup goroutine to prevent memory leaks.
	go func() {
		for {
			time.Sleep(window * 2)
			mu.Lock()
			for ip, v := range visitors {
				if time.Since(v.lastSeen) > window {
					delete(visitors, ip)
				}
			}
			mu.Unlock()
		}
	}()

	return func(c *gin.Context) {
		ip := c.ClientIP()

		mu.Lock()
		v, exists := visitors[ip]
		if !exists || time.Since(v.lastSeen) > window {
			visitors[ip] = &visitor{count: 1, lastSeen: time.Now()}
			mu.Unlock()
			c.Next()
			return
		}

		v.count++
		v.lastSeen = time.Now()

		if v.count > maxAttempts {
			mu.Unlock()
			response.Error(c, http.StatusTooManyRequests,
				"Terlalu banyak percobaan. Silakan tunggu beberapa saat.",
				nil,
			)
			c.Abort()
			return
		}
		mu.Unlock()

		c.Next()
	}
}
