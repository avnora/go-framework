package routes

import (
	"github.com/avnora/go-framework/app/controllers"
	"github.com/avnora/go-framework/core"
	"github.com/avnora/go-framework/core/middlewares"
)

func Register(rt *core.Router) {
	rt.Use(core.RequestIDMiddleware)
	rt.Use(core.TimingMiddleware)
	rt.Use(core.RecoveryMiddleware)
	rt.Use(middlewares.CORS("*"))

	rt.Get("/", controllers.HomeIndex).Name("home")
	rt.Get("/health", controllers.HealthCheck).Name("health")
	rt.Get("/sitemap.xml", func(c *core.Context) {
		c.Header("Content-Type", "application/xml").Text(200, core.SitemapXML(rt, "https://avnora.dev"))
	})
	rt.Get("/robots.txt", func(c *core.Context) {
		c.Text(200, core.RobotsTxt("/sitemap.xml"))
	})
}
