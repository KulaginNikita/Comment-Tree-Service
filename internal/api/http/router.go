package http

import (
	"time"

	"github.com/wb-go/wbf/ginext"
)

func NewRouter(handler *Handler, responseTimeout time.Duration, readiness ReadinessProbe) *ginext.Engine {
	engine := ginext.New("release")
	engine.Use(ginext.Logger(), ginext.Recovery(), timeoutMiddleware(responseTimeout))

	engine.GET("/", func(c *ginext.Context) {
		c.File("web/index.html")
	})
	engine.GET("/healthz", liveProbe)
	engine.GET("/livez", liveProbe)
	engine.GET("/readyz", readyProbe(readiness))

	engine.POST("/comments", handler.Create)
	engine.GET("/comments", handler.Tree)
	engine.DELETE("/comments/:id", handler.Delete)
	engine.GET("/comments/search", handler.Search)

	return engine
}
