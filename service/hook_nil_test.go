package service

import (
	"context"
	"net/http"
	"testing"

	"github.com/gokins/gokins/comm"
	"github.com/gokins/gokins/model"
)

// TestHookNilGuards verifies that hook service functions handle nil comm.Db gracefully
// without panicking, returning ErrDbNotReady errors.

func TestTriggerHookCtx_NilDb(t *testing.T) {
	if comm.Db != nil {
		t.Skip("skipping: comm.Db is initialized")
	}
	req := &http.Request{}
	trigger := &model.TTrigger{Id: "trigger1"}
	_, err := TriggerHookCtx(context.Background(), trigger, req)
	if err != ErrDbNotReady {
		t.Errorf("TriggerHookCtx should return ErrDbNotReady, got %v", err)
	}
}

func TestTriggerWeb_NilDb(t *testing.T) {
	if comm.Db != nil {
		t.Skip("skipping: comm.Db is initialized")
	}
	trigger := &model.TTrigger{Id: "trigger1"}
	_, err := TriggerWeb(context.Background(), trigger, "secret")
	if err != ErrDbNotReady {
		t.Errorf("TriggerWeb should return ErrDbNotReady, got %v", err)
	}
}

func TestTriggerTimer_NilDb(t *testing.T) {
	if comm.Db != nil {
		t.Skip("skipping: comm.Db is initialized")
	}
	trigger := &model.TTrigger{Id: "trigger1"}
	_, err := TriggerTimer(context.Background(), trigger)
	if err != ErrDbNotReady {
		t.Errorf("TriggerTimer should return ErrDbNotReady, got %v", err)
	}
}
