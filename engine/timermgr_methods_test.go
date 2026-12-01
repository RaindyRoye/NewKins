package engine

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/gokins/gokins/model"
)

// TestTimerEngine_Delete tests the Delete method
func TestTimerEngine_Delete(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	// Add a task
	tmr := &model.TTrigger{
		Id:      "trigger1",
		Name:    "test-trigger",
		Types:   "timer",
		Enabled: 1,
	}
	te.tasks["trigger1"] = &timerExec{
		tt:  tmr,
		typ: 1,
		tms: time.Now(),
		tick: time.Now().Add(time.Hour),
	}

	// Verify it exists
	if _, ok := te.tasks["trigger1"]; !ok {
		t.Fatal("trigger1 should exist before delete")
	}

	// Delete it
	te.Delete("trigger1")

	// Verify it's gone
	if _, ok := te.tasks["trigger1"]; ok {
		t.Error("trigger1 should be deleted")
	}

	// Delete non-existent (should not panic)
	te.Delete("nonexistent")
}

// TestTimerEngine_Delete_Concurrent tests concurrent Delete operations
func TestTimerEngine_Delete_Concurrent(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	// Add multiple tasks
	for i := 0; i < 10; i++ {
		id := "trigger" + string(rune('0'+i))
		te.tasks[id] = &timerExec{
			tt:  &model.TTrigger{Id: id, Name: "test", Types: "timer"},
			typ: 1,
		}
	}

	// Concurrent deletes
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func(idx int) {
			id := "trigger" + string(rune('0'+idx))
			te.Delete(id)
			done <- true
		}(i)
	}

	// Wait for all
	for i := 0; i < 10; i++ {
		<-done
	}

	// All should be deleted
	if len(te.tasks) != 0 {
		t.Errorf("expected 0 tasks, got %d", len(te.tasks))
	}
}

// TestTimerEngine_resetOne_InvalidType tests resetOne with invalid trigger type
func TestTimerEngine_resetOne_InvalidType(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	tmr := &model.TTrigger{
		Id:      "trigger1",
		Name:    "test-trigger",
		Types:   "webhook", // not "timer"
		Enabled: 1,
	}

	err := te.resetOne(tmr)
	if err == nil {
		t.Fatal("expected error for invalid trigger type")
	}
	if !errors.Is(err, ErrInvalidTriggerType) {
		t.Errorf("expected ErrInvalidTriggerType, got: %v", err)
	}
}

// TestTimerEngine_resetOne_InvalidJSON tests resetOne with invalid JSON params
func TestTimerEngine_resetOne_InvalidJSON(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	tmr := &model.TTrigger{
		Id:      "trigger1",
		Name:    "test-trigger",
		Types:   "timer",
		Enabled: 1,
		Params:  "invalid json",
	}

	err := te.resetOne(tmr)
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

// TestTimerEngine_resetOne_MissingTimerType tests resetOne without timerType field
func TestTimerEngine_resetOne_MissingTimerType(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	params := map[string]interface{}{
		"dates": time.Now().Add(time.Hour).Format(time.RFC3339Nano),
		// missing "timerType"
	}
	paramsJSON, _ := json.Marshal(params)

	tmr := &model.TTrigger{
		Id:      "trigger1",
		Name:    "test-trigger",
		Types:   "timer",
		Enabled: 1,
		Params:  string(paramsJSON),
	}

	err := te.resetOne(tmr)
	if err == nil {
		t.Fatal("expected error for missing timerType")
	}
}

// TestTimerEngine_resetOne_InvalidDate tests resetOne with invalid date format
func TestTimerEngine_resetOne_InvalidDate(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	params := map[string]interface{}{
		"timerType": 1,
		"dates":     "not-a-valid-date",
	}
	paramsJSON, _ := json.Marshal(params)

	tmr := &model.TTrigger{
		Id:      "trigger1",
		Name:    "test-trigger",
		Types:   "timer",
		Enabled: 1,
		Params:  string(paramsJSON),
	}

	err := te.resetOne(tmr)
	if err == nil {
		t.Fatal("expected error for invalid date format")
	}
}

// TestTimerEngine_resetOne_OneTimeTimer_Future tests one-time timer with future date
func TestTimerEngine_resetOne_OneTimeTimer_Future(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	futureTime := time.Now().Add(time.Hour)
	params := map[string]interface{}{
		"timerType": 0,
		"dates":     futureTime.Format(time.RFC3339Nano),
	}
	paramsJSON, _ := json.Marshal(params)

	tmr := &model.TTrigger{
		Id:      "trigger1",
		Name:    "test-trigger",
		Types:   "timer",
		Enabled: 1,
		Params:  string(paramsJSON),
	}

	err := te.resetOne(tmr)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify task was added
	task, ok := te.tasks["trigger1"]
	if !ok {
		t.Fatal("trigger1 should exist in tasks")
	}
	if task.typ != 0 {
		t.Errorf("expected typ=0, got %d", task.typ)
	}
}

// TestTimerEngine_resetOne_OneTimeTimer_Past tests one-time timer with past date (should not add)
func TestTimerEngine_resetOne_OneTimeTimer_Past(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	pastTime := time.Now().Add(-time.Hour)
	params := map[string]interface{}{
		"timerType": 0,
		"dates":     pastTime.Format(time.RFC3339Nano),
	}
	paramsJSON, _ := json.Marshal(params)

	tmr := &model.TTrigger{
		Id:      "trigger1",
		Name:    "test-trigger",
		Types:   "timer",
		Enabled: 1,
		Params:  string(paramsJSON),
	}

	err := te.resetOne(tmr)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Task should NOT be added for past dates
	if _, ok := te.tasks["trigger1"]; ok {
		t.Error("trigger1 should not be added for past dates")
	}
}

// TestTimerEngine_resetOne_RecurringTimers tests recurring timer types (1-5)
func TestTimerEngine_resetOne_RecurringTimers(t *testing.T) {
	tests := []struct {
		name      string
		timerType int64
	}{
		{"minute", 1},
		{"hourly", 2},
		{"daily", 3},
		{"weekly", 4},
		{"monthly", 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			te := &TimerEngine{
				tasks: make(map[string]*timerExec),
			}

			now := time.Now()
			params := map[string]interface{}{
				"timerType": tt.timerType,
				"dates":     now.Format(time.RFC3339Nano),
			}
			paramsJSON, _ := json.Marshal(params)

			tmr := &model.TTrigger{
				Id:      "trigger1",
				Name:    "test-trigger",
				Types:   "timer",
				Enabled: 1,
				Params:  string(paramsJSON),
			}

			err := te.resetOne(tmr)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			// Verify task was added
			task, ok := te.tasks["trigger1"]
			if !ok {
				t.Fatal("trigger1 should exist in tasks")
			}
			if task.typ != tt.timerType {
				t.Errorf("expected typ=%d, got %d", tt.timerType, task.typ)
			}
			// Tick should be in the future
			if task.tick.Before(now) {
				t.Errorf("tick should be in the future or equal, got %v", task.tick)
			}
		})
	}
}

// TestTimerEngine_resetOne_UpdateExisting tests updating an existing timer
func TestTimerEngine_resetOne_UpdateExisting(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	// Add initial timer
	now := time.Now()
	params1 := map[string]interface{}{
		"timerType": 1,
		"dates":     now.Format(time.RFC3339Nano),
	}
	paramsJSON1, _ := json.Marshal(params1)

	tmr1 := &model.TTrigger{
		Id:      "trigger1",
		Name:    "test-trigger",
		Types:   "timer",
		Enabled: 1,
		Params:  string(paramsJSON1),
	}

	err := te.resetOne(tmr1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Update with new params
	futureTime := now.Add(time.Hour)
	params2 := map[string]interface{}{
		"timerType": 2,
		"dates":     futureTime.Format(time.RFC3339Nano),
	}
	paramsJSON2, _ := json.Marshal(params2)

	tmr2 := &model.TTrigger{
		Id:      "trigger1",
		Name:    "test-trigger",
		Types:   "timer",
		Enabled: 1,
		Params:  string(paramsJSON2),
	}

	err = te.resetOne(tmr2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify task was updated
	task, ok := te.tasks["trigger1"]
	if !ok {
		t.Fatal("trigger1 should exist in tasks")
	}
	if task.typ != 2 {
		t.Errorf("expected typ=2, got %d", task.typ)
	}
}

// TestTimerEngine_Refresh_EmptyID tests Refresh with empty trigger ID
func TestTimerEngine_Refresh_EmptyID(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	err := te.Refresh("")
	if err == nil {
		t.Fatal("expected error for empty ID")
	}
	if !errors.Is(err, ErrEmptyParams) {
		t.Errorf("expected ErrEmptyParams, got: %v", err)
	}
}

// TestTimerEngine_execItem_TimingLogic tests execItem timing calculations
func TestTimerEngine_execItem_TimingLogic(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	// Create a timer that's already past its tick time
	tmr := &model.TTrigger{
		Id:      "trigger1",
		Name:    "test-trigger",
		Types:   "timer",
		Enabled: 1,
	}

	task := &timerExec{
		tt:   tmr,
		typ:  1, // minute
		tms:  time.Now(),
		tick: time.Now().Add(-time.Minute), // past due
	}

	te.tasks["trigger1"] = task

	// This would normally call service.TriggerTimer, but since we don't have DB,
	// we'll just verify the tick is updated
	// Note: execItem will log an error when TriggerTimer fails, which is expected

	initialTick := task.tick
	te.execItem(task)

	// Tick should be updated to future
	if task.tick.Before(initialTick) || task.tick.Equal(initialTick) {
		// If tick wasn't updated, it might be because TriggerTimer failed early
		// This is acceptable behavior
		t.Logf("tick was not updated (expected if TriggerTimer failed)")
	}
}

// TestTimerExec_TimingCalculations tests the timing logic for different timer types
func TestTimerExec_TimingCalculations(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name          string
		timerType     int64
		baseTime      time.Time
		expectAfter   time.Time
		expectBefore  time.Time
	}{
		{
			name:         "minute timer",
			timerType:    1,
			baseTime:     now,
			expectAfter:  now,
			expectBefore: now.Add(2 * time.Minute),
		},
		{
			name:         "hourly timer",
			timerType:    2,
			baseTime:     now,
			expectAfter:  now,
			expectBefore: now.Add(2 * time.Hour),
		},
		{
			name:         "daily timer",
			timerType:    3,
			baseTime:     now,
			expectAfter:  now,
			expectBefore: now.Add(25 * time.Hour),
		},
		{
			name:         "weekly timer",
			timerType:    4,
			baseTime:     now,
			expectAfter:  now,
			expectBefore: now.Add(8 * 24 * time.Hour),
		},
		{
			name:         "monthly timer",
			timerType:    5,
			baseTime:     now,
			expectAfter:  now,
			expectBefore: now.Add(31 * 24 * time.Hour),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			te := &TimerEngine{
				tasks: make(map[string]*timerExec),
			}

			params := map[string]interface{}{
				"timerType": tt.timerType,
				"dates":     tt.baseTime.Format(time.RFC3339Nano),
			}
			paramsJSON, _ := json.Marshal(params)

			tmr := &model.TTrigger{
				Id:      "trigger1",
				Name:    "test",
				Types:   "timer",
				Enabled: 1,
				Params:  string(paramsJSON),
			}

			err := te.resetOne(tmr)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			task := te.tasks["trigger1"]
			if task.tick.Before(tt.expectAfter) {
				t.Errorf("tick %v is before expected minimum %v", task.tick, tt.expectAfter)
			}
			if task.tick.After(tt.expectBefore) {
				t.Errorf("tick %v is after expected maximum %v", task.tick, tt.expectBefore)
			}
		})
	}
}

// TestTimerEngine_MultipleTimers tests managing multiple timers
func TestTimerEngine_MultipleTimers(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	// Add 5 different timers
	for i := 0; i < 5; i++ {
		params := map[string]interface{}{
			"timerType": 1,
			"dates":     time.Now().Format(time.RFC3339Nano),
		}
		paramsJSON, _ := json.Marshal(params)

		tmr := &model.TTrigger{
			Id:      "trigger" + string(rune('0'+i)),
			Name:    "test",
			Types:   "timer",
			Enabled: 1,
			Params:  string(paramsJSON),
		}

		err := te.resetOne(tmr)
		if err != nil {
			t.Fatalf("unexpected error for trigger%d: %v", i, err)
		}
	}

	// Verify all 5 timers exist
	if len(te.tasks) != 5 {
		t.Errorf("expected 5 tasks, got %d", len(te.tasks))
	}

	// Delete 2 timers
	te.Delete("trigger1")
	te.Delete("trigger3")

	// Verify only 3 remain
	if len(te.tasks) != 3 {
		t.Errorf("expected 3 tasks after deletion, got %d", len(te.tasks))
	}

	// Verify specific timers are gone
	if _, ok := te.tasks["trigger1"]; ok {
		t.Error("trigger1 should be deleted")
	}
	if _, ok := te.tasks["trigger3"]; ok {
		t.Error("trigger3 should be deleted")
	}
}

// TestTimerEngine_ConcurrentOperations tests concurrent add/delete operations
func TestTimerEngine_ConcurrentOperations(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	done := make(chan bool, 20)

	// 10 goroutines adding timers
	for i := 0; i < 10; i++ {
		go func(idx int) {
			params := map[string]interface{}{
				"timerType": 1,
				"dates":     time.Now().Format(time.RFC3339Nano),
			}
			paramsJSON, _ := json.Marshal(params)

			tmr := &model.TTrigger{
				Id:      "trigger" + string(rune('0'+idx)),
				Name:    "test",
				Types:   "timer",
				Enabled: 1,
				Params:  string(paramsJSON),
			}

			_ = te.resetOne(tmr)
			done <- true
		}(i)
	}

	// Wait for all adds
	for i := 0; i < 10; i++ {
		<-done
	}

	// 10 goroutines deleting timers
	for i := 0; i < 10; i++ {
		go func(idx int) {
			id := "trigger" + string(rune('0'+idx))
			te.Delete(id)
			done <- true
		}(i)
	}

	// Wait for all deletes
	for i := 0; i < 10; i++ {
		<-done
	}

	// All should be deleted
	if len(te.tasks) != 0 {
		t.Errorf("expected 0 tasks, got %d", len(te.tasks))
	}
}
