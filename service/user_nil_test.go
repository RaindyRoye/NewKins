package service

import (
	"context"
	"testing"

	"github.com/gokins/gokins/comm"
	"github.com/gokins/gokins/model"
)

// TestUserNilGuards verifies that user service functions handle nil comm.Db gracefully
// without panicking, returning appropriate zero values.

func TestGetUserCtx_NilDb(t *testing.T) {
	if comm.Db != nil {
		t.Skip("skipping: comm.Db is initialized")
	}
	user, ok := GetUserCtx(context.Background(), "test-user")
	if ok {
		t.Error("GetUserCtx should return false when Db is nil")
	}
	if user != nil {
		t.Error("GetUserCtx should return nil user when Db is nil")
	}
}

func TestGetUserInfoCtx_NilDb(t *testing.T) {
	if comm.Db != nil {
		t.Skip("skipping: comm.Db is initialized")
	}
	info, ok := GetUserInfoCtx(context.Background(), "test-user")
	if ok {
		t.Error("GetUserInfoCtx should return false when Db is nil")
	}
	if info != nil {
		t.Error("GetUserInfoCtx should return nil info when Db is nil")
	}
}

func TestFindUserNameCtx_NilDb(t *testing.T) {
	if comm.Db != nil {
		t.Skip("skipping: comm.Db is initialized")
	}
	user, ok := FindUserNameCtx(context.Background(), "test-name")
	if ok {
		t.Error("FindUserNameCtx should return false when Db is nil")
	}
	if user != nil {
		t.Error("FindUserNameCtx should return nil user when Db is nil")
	}
}

func TestGetUserOrgCtx_NilDb(t *testing.T) {
	if comm.Db != nil {
		t.Skip("skipping: comm.Db is initialized")
	}
	org, ok := GetUserOrgCtx(context.Background(), "user1", "org1")
	if ok {
		t.Error("GetUserOrgCtx should return false when Db is nil")
	}
	if org != nil {
		t.Error("GetUserOrgCtx should return nil org when Db is nil")
	}
}

func TestNewOrgPermCtx_NilDb(t *testing.T) {
	if comm.Db != nil {
		t.Skip("skipping: comm.Db is initialized")
	}
	perm := NewOrgPermCtx(context.Background(), &model.TUser{Id: "user1"}, "org1")
	if perm == nil {
		t.Fatal("NewOrgPermCtx should return non-nil perm even when Db is nil")
	}
	if perm.Org() != nil {
		t.Error("NewOrgPermCtx should return perm with nil org when Db is nil")
	}
}

func TestNewPipePermCtx_NilDb(t *testing.T) {
	if comm.Db != nil {
		t.Skip("skipping: comm.Db is initialized")
	}
	perm := NewPipePermCtx(context.Background(), &model.TUser{Id: "user1"}, "pipe1")
	if perm == nil {
		t.Fatal("NewPipePermCtx should return non-nil perm even when Db is nil")
	}
	if perm.Pipeline() != nil {
		t.Error("NewPipePermCtx should return perm with nil pipeline when Db is nil")
	}
}
