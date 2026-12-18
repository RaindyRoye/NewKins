package middleware

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestMidBodySizeLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		maxBytes   int64
		bodySize   int
		method     string
		wantStatus int
	}{
		{
			name:       "small request passes",
			maxBytes:   1024,
			bodySize:   100,
			method:     "POST",
			wantStatus: http.StatusOK,
		},
		{
			name:       "oversized request rejected",
			maxBytes:   100,
			bodySize:   200,
			method:     "POST",
			wantStatus: http.StatusRequestEntityTooLarge,
		},
		{
			name:       "GET request not limited",
			maxBytes:   10,
			bodySize:   0,
			method:     "GET",
			wantStatus: http.StatusOK,
		},
		{
			name:       "PUT request limited",
			maxBytes:   50,
			bodySize:   100,
			method:     "PUT",
			wantStatus: http.StatusRequestEntityTooLarge,
		},
		{
			name:       "PATCH request limited",
			maxBytes:   50,
			bodySize:   100,
			method:     "PATCH",
			wantStatus: http.StatusRequestEntityTooLarge,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()
			router.Use(MidBodySizeLimit(tt.maxBytes))
			router.Handle(tt.method, "/test", func(c *gin.Context) {
				// Try to read the body
				if tt.method != "GET" {
					_, err := io.ReadAll(c.Request.Body)
					if err != nil && !strings.Contains(err.Error(), "too large") {
						t.Errorf("unexpected error: %v", err)
					}
				}
				c.String(http.StatusOK, "OK")
			})

			var req *http.Request
			if tt.bodySize > 0 {
				body := bytes.Repeat([]byte("a"), tt.bodySize)
				req = httptest.NewRequest(tt.method, "/test", bytes.NewReader(body))
				req.Header.Set("Content-Length", string(rune(tt.bodySize)))
			} else {
				req = httptest.NewRequest(tt.method, "/test", nil)
			}

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status = %v, want %v", w.Code, tt.wantStatus)
			}
		})
	}
}

func TestMidBodySizeLimit_ContentLengthHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(MidBodySizeLimit(100))
	router.POST("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	// Request with Content-Length header exceeding limit
	body := bytes.Repeat([]byte("a"), 50)
	req := httptest.NewRequest("POST", "/test", bytes.NewReader(body))
	req.ContentLength = 200 // Lie about the size

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("status = %v, want %v", w.Code, http.StatusRequestEntityTooLarge)
	}
}

func TestMidBodySizeLimit_DefaultValue(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Test with zero value (should use default)
	router := gin.New()
	router.Use(MidBodySizeLimit(0))
	router.POST("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	// Small request should pass
	body := bytes.Repeat([]byte("a"), 100)
	req := httptest.NewRequest("POST", "/test", bytes.NewReader(body))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status = %v, want %v", w.Code, http.StatusOK)
	}
}
