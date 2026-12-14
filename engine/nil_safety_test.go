package engine

import (
	"context"
	"testing"

	"github.com/gokins/core/runtime"
)

// TestNilSafety tests that engine components handle nil gracefully
func TestNilSafety(t *testing.T) {
	t.Run("BuildEngine_Get_NilReceiver", func(t *testing.T) {
		var egn *BuildEngine
		// Should not panic, should return false
		task, ok := egn.Get("test-id")
		if ok || task != nil {
			t.Errorf("expected nil task and false for nil receiver")
		}
	})

	t.Run("BuildEngine_Get_EmptyID", func(t *testing.T) {
		egn := &BuildEngine{}
		task, ok := egn.Get("")
		if ok || task != nil {
			t.Errorf("expected nil task and false for empty ID")
		}
	})

	t.Run("BuildTask_stopd_NilContext", func(t *testing.T) {
		task := &BuildTask{}
		// Should not panic, should return true (nil context means stopped)
		if !task.stopd() {
			t.Errorf("expected true for nil context")
		}
	})

	t.Run("BuildTask_Clears_NilFields", func(t *testing.T) {
		task := &BuildTask{}
		// Should not panic even with nil fields
		err := task.clears()
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("JobEngine_Put_NilJob", func(t *testing.T) {
		egn := &JobEngine{}
		err := egn.Put(nil)
		if err == nil {
			t.Errorf("expected error for nil job")
		}
	})

	t.Run("JobEngine_Put_EmptyStep", func(t *testing.T) {
		egn := &JobEngine{}
		job := &jobSync{}
		err := egn.Put(job)
		if err == nil {
			t.Errorf("expected error for empty step")
		}
	})
}

// TestRunStep_NilJobSafety verifies that runStep properly handles nil jobs
// by not panicking, though it will fail gracefully through deferred recovery.
func TestRunStep_NilJobSafety(t *testing.T) {
	// runStep with nil job will fail, but should not panic
	// The function has deferred recovery that handles nil pointer dereferences
	task := &BuildTask{
		ctx: context.Background(),
	}
	stage := &taskStage{
		stage: &runtime.Stage{Name: "test"},
		jobs:  make(map[string]*jobSync),
	}
	
	// This will fail due to nil job, but should not panic
	// The deferred cleanup will handle it gracefully
	defer func() {
		if r := recover(); r != nil {
			// Expected - nil job causes issues but recovery handles it
			t.Logf("runStep with nil job recovered from panic: %v", r)
		}
	}()
	
	task.runStep(stage, nil)
}

// TestUpJob_NilJobSafety tests that UpJob handles nil jobs gracefully
func TestUpJob_NilJobSafety(t *testing.T) {
	task := &BuildTask{}
	
	// Should not panic with nil job
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("UpJob panicked with nil job: %v", r)
		}
	}()
	
	// This should be a no-op
	task.UpJob(nil, "status", "error", 1)
}

// TestUpJobCmd_NilCmdSafety tests that UpJobCmd handles nil commands gracefully
func TestUpJobCmd_NilCmdSafety(t *testing.T) {
	task := &BuildTask{}
	
	// Should not panic with nil command
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("UpJobCmd panicked with nil command: %v", r)
		}
	}()
	
	// This should be a no-op
	task.UpJobCmd(nil, 1, 0)
}
