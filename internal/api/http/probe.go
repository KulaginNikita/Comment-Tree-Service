package http

import (
	"context"
	"net/http"

	"github.com/wb-go/wbf/ginext"
)

type ReadinessProbe func(ctx context.Context) error

func liveProbe(c *ginext.Context) {
	c.JSON(http.StatusOK, ginext.H{"status": "ok"})
}

func readyProbe(check ReadinessProbe) ginext.HandlerFunc {
	return func(c *ginext.Context) {
		if check == nil {
			c.JSON(http.StatusOK, ginext.H{"status": "ok"})
			return
		}

		if err := check(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, ginext.H{
				"status": "unavailable",
				"error":  err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, ginext.H{"status": "ok"})
	}
}
