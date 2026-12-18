package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// MidLogging returns a Gin middleware that logs structured information about each request.
// It captures method, path, status code, latency, client IP, and request ID for
// debugging, monitoring, and audit purposes.
//
// This middleware should be placed early in the chain, after request ID generation
// but before route handlers.
func MidLogging() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		// Process request
		c.Next()

		// Calculate latency
		latency := time.Since(start)

		// Extract request ID if available
		reqID := GetRequestID(c)

		// Determine log level based on status code
		status := c.Writer.Status()
		var logEntry *logrus.Entry

		// Build structured log entry
		fields := logrus.Fields{
			"status":  status,
			"method":  c.Request.Method,
			"path":    path,
			"query":   query,
			"ip":      c.ClientIP(),
			"latency": latency.String(),
			"agent":   c.Request.UserAgent(),
		}

		if reqID != "" {
			fields["request_id"] = reqID
		}

		// Add error if present
		if len(c.Errors) > 0 {
			fields["errors"] = c.Errors.ByType(gin.ErrorTypePrivate).String()
		}

		// Select log level based on status code
		switch {
		case status >= 500:
			logEntry = logrus.WithFields(fields)
			logEntry.Error("Server error")
		case status >= 400:
			logEntry = logrus.WithFields(fields)
			logEntry.Warn("Client error")
		case status >= 300:
			logEntry = logrus.WithFields(fields)
			logEntry.Info("Redirect")
		default:
			logEntry = logrus.WithFields(fields)
			logEntry.Info("Request completed")
		}
	}
}
