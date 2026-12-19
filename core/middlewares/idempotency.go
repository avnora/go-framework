package middlewares

import "github.com/avnora/go-framework/core"

func Idempotency() core.MiddlewareFunc {
	return func(c *core.Context, next func()) {
		if c.R.Method != "POST" && c.R.Method != "PUT" && c.R.Method != "PATCH" {
			next()
			return
		}
		if c.R.Header.Get("Idempotency-Key") == "" {
			next()
			return
		}
		next()
	}
}
