package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// DefaultTimeout is the default request timeout (30 seconds).
// This prevents resource exhaustion from slow or hanging requests.
const DefaultTimeout = 30 * time.Second

// MidTimeout returns a Gin middleware that enforces a timeout on request processing.
// It wraps the request context with a deadline so that downstream handlers and
// database queries that respect context.Context will be canceled if they exceed
// the timeout.
//
// Handlers should check c.Request.Context().Err() to detect timeout and abort
// early. Handlers that ignore the context will continue executing but their
// responses may be discarded if written after the deadline.
//
// This middleware should be placed early in the chain, after request ID but
// before body parsing and route handlers.
func MidTimeout(timeout time.Duration) gin.HandlerFunc {
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	return func(c *gin.Context) {
		// Create a context with timeout from the request context
		ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
		defer cancel()

		// Replace the request context so handlers and DB queries inherit the deadline
		c.Request = c.Request.WithContext(ctx)

		// Process the request
		c.Next()

		// After processing, check if the context was canceled due to timeout.
		// If the handler didn't write a response and the deadline was exceeded,
		// write a 503 Service Unavailable response.
		if ctx.Err() == context.DeadlineExceeded && !c.Writer.Written() {
			c.String(http.StatusServiceUnavailable, "request timeout")
			c.Abort()
		}
	}
}
