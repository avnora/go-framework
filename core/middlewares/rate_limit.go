package middlewares

import (
	"fmt"
	"sync"
	"time"

	"github.com/avnora/go-framework/core"
)

func RateLimit(maxAttempts int, window time.Duration) core.MiddlewareFunc {
	var mu sync.Mutex
	hits := map[string]int{}
	return func(c *core.Context, next func()) {
		key := c.IP() + ":" + c.R.URL.Path
		mu.Lock()
		hits[key]++
		count := hits[key]
		mu.Unlock()
		c.W.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", maxAttempts))
		c.W.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", maxAttempts-count))
		if count > maxAttempts {
			c.JSON(429, map[string]string{"message": "Too Many Requests."})
			return
		}
		next()
	}
}
