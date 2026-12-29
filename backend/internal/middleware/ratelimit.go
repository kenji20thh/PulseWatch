package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// RateLimit allows max requests per client IP in each window. Counts are kept
// in memory, so they reset on restart and are not shared between instances.
func RateLimit(max int, window time.Duration) gin.HandlerFunc {
	var mu sync.Mutex
	counts := map[string]int{}
	reset := time.Now().Add(window)
	return func(c *gin.Context) {
		mu.Lock()
		if time.Now().After(reset) {
			counts = map[string]int{}
			reset = time.Now().Add(window)
		}
		counts[c.ClientIP()]++
		blocked := counts[c.ClientIP()] > max
		mu.Unlock()
		if blocked {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "too many attempts, try again later"})
			return
		}
		c.Next()
	}
}
