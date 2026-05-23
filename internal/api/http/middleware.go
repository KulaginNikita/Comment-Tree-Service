package http

import (
	"context"
	"net/http"
	"time"

	"github.com/wb-go/wbf/ginext"
)

func timeoutMiddleware(timeout time.Duration) ginext.HandlerFunc {
	return func(c *ginext.Context) {
		if timeout <= 0 {
			c.Next()
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
		defer cancel()

		c.Request = c.Request.WithContext(ctx)
		c.Next()

		if ctx.Err() == context.DeadlineExceeded && !c.Writer.Written() {
			c.JSON(http.StatusGatewayTimeout, ErrorResponse{Error: "request timeout"})
		}
	}
}
