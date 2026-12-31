package engine

import (
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/gokins/gokins/model"
)

// TestTimerEngineRunExecutesDueTimers tests that run() executes timers that are due
func TestTimerEngineRunExecutesDueTimers(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	// Create a timer that is already due
	dueTime := time.Now().Add(-1 * time.Minute)
	te.tasks["timer1"] = &timerExec{
		tt: &model.TTrigger{
			Id:      "timer1",
			Name:    "Due Timer",
			Types:   "timer",
			Enabled: 1,
		},
		typ:  1, // minute timer
		tms:  dueTime,
		tick: dueTime,
	}

	// Call run - it should execute the due timer
	// Note: This will try to call service.TriggerTimer which may fail without DB,
	// but we're testing that the execution path is reached
	te.run()

	// Verify the tick was updated (timer rescheduled)
	timer := te.tasks["timer1"]
	if timer == nil {
		t.Fatal("timer should still exist after run")
	}
	
	// For type 1 (minute), tick should be updated to next minute
	if !timer.tick.After(dueTime) {
		t.Errorf("expected tick to be updated, got %v", timer.tick)
	}
}

// TestTimerEngineRunSkipsNotDueTimers tests that run() skips timers that are not yet due
func TestTimerEngineRunSkipsNotDueTimers(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	// Create a timer that is not yet due
	futureTime := time.Now().Add(1 * time.Hour)
	te.tasks["timer1"] = &timerExec{
		tt: &model.TTrigger{
			Id:      "timer1",
			Name:    "Future Timer",
			Types:   "timer",
			Enabled: 1,
		},
		typ:  1,
		tms:  futureTime,
		tick: futureTime,
	}

	originalTick := te.tasks["timer1"].tick

	// Call run - it should skip the future timer
	te.run()

	// Verify the tick was NOT updated
	timer := te.tasks["timer1"]
	if timer.tick != originalTick {
		t.Errorf("expected tick to remain %v, got %v", originalTick, timer.tick)
	}
}

// TestTimerEngineExecItemHandlesOneShotTimer tests that execItem handles one-shot timers (type 0)
func TestTimerEngineExecItemHandlesOneShotTimer(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	dueTime := time.Now().Add(-1 * time.Second)
	te.tasks["oneshot"] = &timerExec{
		tt: &model.TTrigger{
			Id:      "oneshot",
			Name:    "One Shot",
			Types:   "timer",
			Enabled: 1,
		},
		typ:  0, // one-shot
		tms:  dueTime,
		tick: dueTime,
	}

	// Call execItem directly
	te.execItem(te.tasks["oneshot"])

	// Give the delete goroutine time to execute
	time.Sleep(50 * time.Millisecond)

	// One-shot timer should be deleted
	if _, exists := te.tasks["oneshot"]; exists {
		t.Error("one-shot timer should be deleted after execution")
	}
}

// TestTimerEngineExecItemReschedulesMinuteTimer tests that execItem reschedules minute timers
func TestTimerEngineExecItemReschedulesMinuteTimer(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	dueTime := time.Now().Add(-1 * time.Second)
	te.tasks["minute"] = &timerExec{
		tt: &model.TTrigger{
			Id:      "minute",
			Name:    "Minute Timer",
			Types:   "timer",
			Enabled: 1,
		},
		typ:  1, // minute
		tms:  dueTime,
		tick: dueTime,
	}

	before := time.Now()
	te.execItem(te.tasks["minute"])

	// Tick should be updated to next minute
	timer := te.tasks["minute"]
	if timer == nil {
		t.Fatal("timer should still exist")
	}

	expectedNext := before.Add(time.Minute)
	tolerance := 2 * time.Second
	
	if timer.tick.Before(expectedNext.Add(-tolerance)) || timer.tick.After(expectedNext.Add(tolerance)) {
		t.Errorf("expected tick around %v, got %v", expectedNext, timer.tick)
	}
}

// TestTimerEngineExecItemReschedulesHourTimer tests that execItem reschedules hour timers
func TestTimerEngineExecItemReschedulesHourTimer(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	dueTime := time.Now().Add(-1 * time.Second)
	te.tasks["hour"] = &timerExec{
		tt: &model.TTrigger{
			Id:      "hour",
			Name:    "Hour Timer",
			Types:   "timer",
			Enabled: 1,
		},
		typ:  2, // hour
		tms:  dueTime,
		tick: dueTime,
	}

	before := time.Now()
	te.execItem(te.tasks["hour"])

	timer := te.tasks["hour"]
	if timer == nil {
		t.Fatal("timer should still exist")
	}

	expectedNext := before.Add(time.Hour)
	tolerance := 2 * time.Second
	
	if timer.tick.Before(expectedNext.Add(-tolerance)) || timer.tick.After(expectedNext.Add(tolerance)) {
		t.Errorf("expected tick around %v, got %v", expectedNext, timer.tick)
	}
}

// TestTimerEngineRunConcurrentAccess tests that run() is safe for concurrent access
func TestTimerEngineRunConcurrentAccess(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	// Add several timers
	for i := 0; i < 10; i++ {
		timerID := string(rune('A' + i))
		te.tasks[timerID] = &timerExec{
			tt: &model.TTrigger{
				Id:      timerID,
				Name:    "Timer " + timerID,
				Types:   "timer",
				Enabled: 1,
			},
			typ:  1,
			tms:  time.Now().Add(-1 * time.Second),
			tick: time.Now().Add(-1 * time.Second),
		}
	}

	var wg sync.WaitGroup
	// Run multiple goroutines calling run() concurrently
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				te.run()
				time.Sleep(time.Millisecond)
			}
		}()
	}

	wg.Wait()
	// Test passes if no race detector errors
}

// TestTimerEngineResetOneParsesTimerParams tests that resetOne correctly parses timer parameters
func TestTimerEngineResetOneParsesTimerParams(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	// Create trigger with valid JSON params
	futureTime := time.Now().Add(1 * time.Hour)
	params := map[string]interface{}{
		"timerType": 1,
		"dates":     futureTime.Format(time.RFC3339Nano),
	}
	paramsJSON, _ := json.Marshal(params)

	tmr := &model.TTrigger{
		Id:      "test-timer",
		Name:    "Test Timer",
		Types:   "timer",
		Enabled: 1,
		Params:  string(paramsJSON),
	}

	err := te.resetOne(tmr)
	if err != nil {
		t.Fatalf("resetOne failed: %v", err)
	}

	// Verify timer was added
	timer := te.tasks["test-timer"]
	if timer == nil {
		t.Fatal("timer should be added to tasks")
	}

	if timer.typ != 1 {
		t.Errorf("expected type 1, got %d", timer.typ)
	}

	if timer.tt.Id != "test-timer" {
		t.Errorf("expected ID 'test-timer', got %s", timer.tt.Id)
	}
}

// TestTimerEngineResetOneHandlesInvalidJSON tests that resetOne handles invalid JSON gracefully
func TestTimerEngineResetOneHandlesInvalidJSON(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	tmr := &model.TTrigger{
		Id:      "bad-timer",
		Name:    "Bad Timer",
		Types:   "timer",
		Enabled: 1,
		Params:  "invalid json",
	}

	err := te.resetOne(tmr)
	if err == nil {
		t.Error("expected error for invalid JSON")
	}

	// Timer should not be added
	if _, exists := te.tasks["bad-timer"]; exists {
		t.Error("timer with invalid params should not be added")
	}
}

// TestTimerEngineResetOneHandlesMissingParams tests that resetOne handles missing parameters
func TestTimerEngineResetOneHandlesMissingParams(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	// Valid JSON but missing required fields
	params := map[string]interface{}{
		"someOtherField": "value",
	}
	paramsJSON, _ := json.Marshal(params)

	tmr := &model.TTrigger{
		Id:      "missing-params",
		Name:    "Missing Params",
		Types:   "timer",
		Enabled: 1,
		Params:  string(paramsJSON),
	}

	err := te.resetOne(tmr)
	if err == nil {
		t.Error("expected error for missing timerType")
	}

	// Timer should not be added
	if _, exists := te.tasks["missing-params"]; exists {
		t.Error("timer with missing params should not be added")
	}
}

// TestTimerEngineResetOneUpdatesExistingTimer tests that resetOne updates existing timers
func TestTimerEngineResetOneUpdatesExistingTimer(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	// Add initial timer
	oldTime := time.Now().Add(-1 * time.Hour)
	te.tasks["update-timer"] = &timerExec{
		tt: &model.TTrigger{
			Id:      "update-timer",
			Name:    "Old Timer",
			Types:   "timer",
			Enabled: 1,
		},
		typ:  1,
		tms:  oldTime,
		tick: oldTime,
	}

	// Update with new params
	newTime := time.Now().Add(2 * time.Hour)
	params := map[string]interface{}{
		"timerType": 2, // Change to hour timer
		"dates":     newTime.Format(time.RFC3339Nano),
	}
	paramsJSON, _ := json.Marshal(params)

	tmr := &model.TTrigger{
		Id:      "update-timer",
		Name:    "Updated Timer",
		Types:   "timer",
		Enabled: 1,
		Params:  string(paramsJSON),
	}

	err := te.resetOne(tmr)
	if err != nil {
		t.Fatalf("resetOne failed: %v", err)
	}

	// Verify timer was updated
	timer := te.tasks["update-timer"]
	if timer == nil {
		t.Fatal("timer should still exist")
	}

	if timer.typ != 2 {
		t.Errorf("expected type to be updated to 2, got %d", timer.typ)
	}

	if timer.tt.Name != "Updated Timer" {
		t.Errorf("expected name to be updated, got %s", timer.tt.Name)
	}
}
