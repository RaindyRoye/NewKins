package service

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// TestCurrUserCacheCtx_NilGinContext tests that CurrUserCacheCtx returns false
// when the gin.Context parameter is nil.
func TestCurrUserCacheCtx_NilGinContext(t *testing.T) {
	_, ok := CurrUserCacheCtx(context.Background(), nil)
	if ok {
		t.Error("CurrUserCacheCtx with nil gin context should return false")
	}
}

// TestCurrUserCacheCtx_NoToken tests that CurrUserCacheCtx returns false
// when there is no authentication token in the request.
func TestCurrUserCacheCtx_NoToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/test", nil)

	_, ok := CurrUserCacheCtx(context.Background(), c)
	if ok {
		t.Error("CurrUserCacheCtx without token should return false")
	}
}

// TestCurrUserCacheCtx_EmptyUID tests that CurrUserCacheCtx returns false
// when the token contains an empty uid.
func TestCurrUserCacheCtx_EmptyUID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/test", nil)

	// Simulate a token with empty uid by setting context value
	c.Set("uid", "")

	_, ok := CurrUserCacheCtx(context.Background(), c)
	if ok {
		t.Error("CurrUserCacheCtx with empty uid should return false")
	}
}
