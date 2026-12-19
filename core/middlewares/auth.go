package middlewares

import "github.com/avnora/go-framework/core"

func AuthMiddleware(next func()) core.MiddlewareFunc {
	return func(c *core.Context, cont func()) {
		if c.HeaderValue("Authorization") == "" {
			c.JSON(401, map[string]string{"message": "Unauthenticated."})
			return
		}
		cont()
	}
}
