package middleware

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
)

// DefaultMaxBodySize is the default maximum request body size (10 MiB).
// This prevents DoS attacks via oversized payloads while accommodating
// typical API requests including JSON and small file uploads.
const DefaultMaxBodySize = 10 << 20 // 10 MiB

// MidBodySizeLimit returns a Gin middleware that rejects requests with bodies
// larger than maxBytes. It wraps the request body in an io.LimitReader so that
// the handler cannot accidentally read beyond the limit, and returns 413
// Request Entity Too Large if the limit is exceeded.
//
// This middleware should be placed early in the chain, before body parsing.
func MidBodySizeLimit(maxBytes int64) gin.HandlerFunc {
	if maxBytes <= 0 {
		maxBytes = DefaultMaxBodySize
	}
	return func(c *gin.Context) {
		// Only check methods that typically have bodies
		switch c.Request.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch:
			// Check Content-Length header first as a fast path
			if c.Request.ContentLength > maxBytes {
				c.String(http.StatusRequestEntityTooLarge, "request body too large")
				c.Abort()
				return
			}
			// Wrap the body with a limit reader to enforce at read time
			c.Request.Body = &limitReadCloser{
				ReadCloser: c.Request.Body,
				lr:         io.LimitReader(c.Request.Body, maxBytes+1),
				maxBytes:   maxBytes,
			}
		}
		c.Next()
	}
}

// limitReadCloser wraps an io.ReadCloser with a size limit.
// If the reader exceeds the limit, subsequent reads return an error.
type limitReadCloser struct {
	io.ReadCloser
	lr       io.Reader
	maxBytes int64
	read     int64
}

// Read implements io.Reader with size tracking.
func (l *limitReadCloser) Read(p []byte) (n int, err error) {
	n, err = l.lr.Read(p)
	l.read += int64(n)
	if l.read > l.maxBytes {
		return n, ErrRequestBodyTooLarge
	}
	return
}

// ErrRequestBodyTooLarge is returned when a request body exceeds the configured limit.
// Middleware and handlers can use errors.Is to check for this condition.
var ErrRequestBodyTooLarge = errorString("request body exceeds maximum allowed size")

// errorString is a simple error type that implements the error interface.
type errorString string

func (e errorString) Error() string {
	return string(e)
}
