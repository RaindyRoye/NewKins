package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestMidTimeout(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		timeout    time.Duration
		handler    gin.HandlerFunc
		wantStatus int
	}{
		{
			name:    "fast handler passes",
			timeout: 100 * time.Millisecond,
			handler: func(c *gin.Context) {
				c.String(http.StatusOK, "OK")
			},
			wantStatus: http.StatusOK,
		},
		{
			name:    "handler checks context deadline",
			timeout: 50 * time.Millisecond,
			handler: func(c *gin.Context) {
				// Simulate a handler that respects context cancellation
				select {
				case <-time.After(200 * time.Millisecond):
					c.String(http.StatusOK, "OK")
				case <-c.Request.Context().Done():
					c.String(http.StatusServiceUnavailable, "timeout")
				}
			},
			wantStatus: http.StatusServiceUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()
			router.Use(MidTimeout(tt.timeout))
			router.GET("/test", tt.handler)

			req := httptest.NewRequest("GET", "/test", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status = %v, want %v", w.Code, tt.wantStatus)
			}
		})
	}
}

func TestMidTimeout_ContextCancellation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(MidTimeout(50 * time.Millisecond))
	router.GET("/test", func(c *gin.Context) {
		// Check that context is properly set
		ctx := c.Request.Context()
		if ctx == nil {
			t.Error("request context should not be nil")
		}

		// Simulate checking context deadline
		_, ok := ctx.Deadline()
		if !ok {
			t.Error("request context should have a deadline")
		}

		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status = %v, want %v", w.Code, http.StatusOK)
	}
}

func TestMidTimeout_DefaultValue(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Test with zero value (should use default)
	router := gin.New()
	router.Use(MidTimeout(0))
	router.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status = %v, want %v", w.Code, http.StatusOK)
	}
}

func TestMidTimeout_ContextPropagation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(MidTimeout(1 * time.Second))
	router.GET("/test", func(c *gin.Context) {
		// Verify context is propagated
		ctx := c.Request.Context()
		if ctx == context.Background() {
			t.Error("context should not be the background context")
		}
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status = %v, want %v", w.Code, http.StatusOK)
	}
}
