package engine

import (
	"testing"

	"github.com/gokins/core/runtime"
)

// TestBuildEngine_Put tests the Put method
func TestBuildEngine_Put(t *testing.T) {
	e := StartBuildEngine()
	defer e.Stop()
	
	build := &runtime.Build{
		Id: "test-build-1",
		PipelineId: "pipe-1",
	}
	
	// Put should not panic
	e.Put(build)
	
	// Verify the build is in the queue
	e.tskwlk.RLock()
	if e.taskw.Len() != 1 {
		t.Errorf("Expected task queue length 1, got %d", e.taskw.Len())
	}
	e.tskwlk.RUnlock()
	
	// Put another build
	build2 := &runtime.Build{
		Id: "test-build-2",
		PipelineId: "pipe-2",
	}
	e.Put(build2)
	
	e.tskwlk.RLock()
	if e.taskw.Len() != 2 {
		t.Errorf("Expected task queue length 2, got %d", e.taskw.Len())
	}
	e.tskwlk.RUnlock()
}

// TestBuildEngine_Get tests the Get method
func TestBuildEngine_Get(t *testing.T) {
	e := StartBuildEngine()
	
	// Get from empty engine should return nil, false
	task, ok := e.Get("nonexistent")
	if ok {
		t.Error("Expected Get to return false for nonexistent build")
	}
	if task != nil {
		t.Error("Expected Get to return nil for nonexistent build")
	}
	
	// Get with empty string
	task, ok = e.Get("")
	if ok {
		t.Error("Expected Get to return false for empty string")
	}
	
	// Add a task manually
	build := &runtime.Build{Id: "test-build-1"}
	btask := NewBuildTask(e, build)
	e.tskslk.Lock()
	e.tasks["test-build-1"] = btask
	e.tskslk.Unlock()
	
	// Get existing build
	task, ok = e.Get("test-build-1")
	if !ok {
		t.Error("Expected Get to return true for existing build")
	}
	if task == nil {
		t.Error("Expected Get to return non-nil task")
	}
	if task != btask {
		t.Error("Expected Get to return the correct task")
	}
}

// TestBuildEngine_Stop tests the Stop method
func TestBuildEngine_Stop(t *testing.T) {
	e := StartBuildEngine()
	
	// Stop should not panic even with no running builds
	e.Stop()
	
	// Add some tasks
	for i := 0; i < 3; i++ {
		build := &runtime.Build{Id: "build-" + string(rune('0'+i))}
		btask := NewBuildTask(e, build)
		e.tskslk.Lock()
		e.tasks[build.Id] = btask
		e.tskslk.Unlock()
	}
	
	// Stop should handle multiple tasks
	e.Stop()
	
	// Verify all tasks were stopped
	e.tskslk.RLock()
	for id, task := range e.tasks {
		if !task.stopd() {
			t.Errorf("Task %s was not stopped", id)
		}
	}
	e.tskslk.RUnlock()
}

// TestBuildEngine_ConcurrentAccess tests concurrent Put and Get operations
func TestBuildEngine_ConcurrentAccess(t *testing.T) {
	e := StartBuildEngine()
	
	done := make(chan bool)
	
	// Concurrent Put
	go func() {
		for i := 0; i < 100; i++ {
			build := &runtime.Build{Id: "build-" + string(rune('A'+i%26)) + string(rune('0'+i/26))}
			e.Put(build)
		}
		done <- true
	}()
	
	// Concurrent Get
	go func() {
		for i := 0; i < 100; i++ {
			e.Get("build-A0")
		}
		done <- true
	}()
	
	// Wait for both goroutines
	<-done
	<-done
	
	// Should complete without panic or deadlock
}
