package service

import (
	"context"
	"testing"

	"github.com/gokins/gokins/comm"
)

// TestParamNilGuards verifies that param service functions handle nil comm.Db gracefully
// without panicking, returning ErrDbNotReady errors.

func TestFindParamCtx_NilDb(t *testing.T) {
	if comm.Db != nil {
		t.Skip("skipping: comm.Db is initialized")
	}
	param, ok := FindParamCtx(context.Background(), "test-key")
	if ok {
		t.Error("FindParamCtx should return false when Db is nil")
	}
	if param != nil {
		t.Error("FindParamCtx should return nil param when Db is nil")
	}
}

func TestSetParamCtx_NilDb(t *testing.T) {
	if comm.Db != nil {
		t.Skip("skipping: comm.Db is initialized")
	}
	err := SetParamCtx(context.Background(), "test-key", []byte("data"))
	if err != ErrDbNotReady {
		t.Errorf("SetParamCtx should return ErrDbNotReady, got %v", err)
	}
}
