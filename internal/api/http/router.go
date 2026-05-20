package http

import "github.com/wb-go/wbf/ginext"

func NewRouter(handler *Handler) *ginext.Engine {
	engine := ginext.New("release")
	engine.Use(ginext.Logger(), ginext.Recovery())

	engine.GET("/", func(c *ginext.Context) {
		c.File("web/index.html")
	})
	engine.GET("/healthz", func(c *ginext.Context) {
		c.String(200, "ok")
	})

	engine.POST("/comments", handler.Create)
	engine.GET("/comments", handler.Tree)
	engine.DELETE("/comments/:id", handler.Delete)
	engine.GET("/comments/search", handler.Search)

	return engine
}
