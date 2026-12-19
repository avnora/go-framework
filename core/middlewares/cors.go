package middlewares

import "github.com/avnora/go-framework/core"

func CORS(origin string) core.MiddlewareFunc {
	return func(c *core.Context, next func()) {
		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With, X-CSRF-TOKEN")
		if c.R.Method == "OPTIONS" {
			c.Status(204)
			return
		}
		next()
	}
}
