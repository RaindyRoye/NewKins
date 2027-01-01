package service

import (
	"context"
	"testing"

	"github.com/gokins/gokins/comm"
	"github.com/gokins/gokins/model"
)

// TestDbNilGuards verifies that service functions handle nil comm.Db gracefully
// without panicking, returning appropriate zero values or ErrDbNotReady errors.

func TestGetIdOrAidCtx_NilDb(t *testing.T) {
	if comm.Db != nil {
		t.Skip("skipping: comm.Db is initialized")
	}
	result := GetIdOrAidCtx(context.Background(), "test-id", &model.TUser{})
	if result {
		t.Error("GetIdOrAidCtx should return false when Db is nil")
	}
}

func TestGetIdOrAidECtx_NilDb(t *testing.T) {
	if comm.Db != nil {
		t.Skip("skipping: comm.Db is initialized")
	}
	result, err := GetIdOrAidECtx(context.Background(), "test-id", &model.TUser{})
	if result {
		t.Error("GetIdOrAidECtx should return false when Db is nil")
	}
	if err != ErrDbNotReady {
		t.Errorf("GetIdOrAidECtx should return ErrDbNotReady, got %v", err)
	}
}

func TestBatchOrgPipeCounts_NilDb(t *testing.T) {
	if comm.Db != nil {
		t.Skip("skipping: comm.Db is initialized")
	}
	_, err := BatchOrgPipeCounts(context.Background(), []string{"org1"})
	if err != ErrDbNotReady {
		t.Errorf("BatchOrgPipeCounts should return ErrDbNotReady, got %v", err)
	}
}

func TestBatchOrgUserCounts_NilDb(t *testing.T) {
	if comm.Db != nil {
		t.Skip("skipping: comm.Db is initialized")
	}
	_, err := BatchOrgUserCounts(context.Background(), []string{"org1"})
	if err != ErrDbNotReady {
		t.Errorf("BatchOrgUserCounts should return ErrDbNotReady, got %v", err)
	}
}
