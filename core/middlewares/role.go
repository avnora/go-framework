package middlewares

import "github.com/avnora/go-framework/core"

func Role(allowed ...string) core.MiddlewareFunc {
	allowedSet := map[string]bool{}
	for _, r := range allowed {
		allowedSet[r] = true
	}
	return func(c *core.Context, next func()) {
		role := c.HeaderValue("X-User-Role")
		if !allowedSet[role] {
			c.JSON(403, map[string]string{"message": "Forbidden."})
			return
		}
		next()
	}
}
