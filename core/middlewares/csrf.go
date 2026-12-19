package middlewares

import (
	"crypto/subtle"

	"github.com/avnora/go-framework/core"
)

func CSRF() core.MiddlewareFunc {
	return func(c *core.Context, next func()) {
		if c.R.Method == "GET" || c.R.Method == "HEAD" || c.R.Method == "OPTIONS" {
			next()
			return
		}
		provided := c.R.Header.Get("X-CSRF-TOKEN")
		expected := c.R.Header.Get("X-CSRF-EXPECTED")
		if provided == "" || expected == "" || subtle.ConstantTimeCompare([]byte(expected), []byte(provided)) != 1 {
			c.JSON(419, map[string]string{"message": "CSRF token mismatch."})
			return
		}
		next()
	}
}
