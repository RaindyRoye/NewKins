package engine

import (
	"testing"
	"time"

	"github.com/gokins/gokins/model"
)

// TestTimerEngineExecItemOnceNoBlocking verifies that execItem for a one-time
// timer (typ=0) completes without blocking on a time.Sleep.
func TestTimerEngineExecItemOnceNoBlocking(t *testing.T) {
	te := &TimerEngine{tasks: make(map[string]*timerExec)}

	// Add a one-time timer that should fire immediately (tick in the past)
	te.tasks["test-once"] = &timerExec{
		tt: &model.TTrigger{
			Id:   "test-once",
			Name: "once-timer",
		},
		typ:  0,
		tick: time.Now().Add(-time.Minute), // In the past
	}

	start := time.Now()
	// execItem should return quickly without blocking
	// The actual service.TriggerTimer will fail (no DB), but the delete goroutine
	// should be launched without blocking the main loop.
	te.execItem(te.tasks["test-once"])
	elapsed := time.Since(start)

	// If execItem blocks on time.Sleep(10ms), it would take at least 10ms.
	// With the fix, it should return almost immediately (< 5ms).
	if elapsed > 5*time.Millisecond {
		t.Errorf("execItem took too long (%v), suggesting it's still blocking", elapsed)
	}

	// Give the delete goroutine time to complete
	time.Sleep(20 * time.Millisecond)

	// Verify the task was deleted
	te.tasklk.RLock()
	_, exists := te.tasks["test-once"]
	te.tasklk.RUnlock()
	if exists {
		t.Error("expected one-time timer to be deleted after execution")
	}
}
