package engine

import (
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/gokins/gokins/model"
)

// TestRun_EmptyTasks verifies run() handles an empty task map safely.
func TestRun_EmptyTasks(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	// Should not panic with no tasks
	te.run()
}

// TestRun_WithFutureTicks verifies run() skips tasks whose tick is in the future.
func TestRun_WithFutureTicks(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	future := time.Now().Add(time.Hour)
	te.tasks["future-1"] = &timerExec{
		tt:   &model.TTrigger{Id: "future-1", Name: "future-1", Types: "timer"},
		typ:  1,
		tick: future,
	}
	te.tasks["future-2"] = &timerExec{
		tt:   &model.TTrigger{Id: "future-2", Name: "future-2", Types: "timer"},
		typ:  2,
		tick: future,
	}

	// run() should iterate but execItem should skip future ticks
	te.run()

	// Verify tasks still exist and ticks unchanged
	if len(te.tasks) != 2 {
		t.Errorf("expected 2 tasks, got %d", len(te.tasks))
	}
	if !te.tasks["future-1"].tick.Equal(future) {
		t.Error("future-1 tick should not change")
	}
}

// TestExecItem_Type0_PastTick_DeletesTask verifies that a one-shot timer (type 0)
// with a past tick spawns a delete goroutine.
func TestExecItem_Type0_PastTick_DeletesTask(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	past := time.Now().Add(-time.Second)
	task := &timerExec{
		tt:   &model.TTrigger{Id: "once-1", Name: "once-1", Types: "timer"},
		typ:  0,
		tick: past,
	}
	te.tasks["once-1"] = task

	// execItem should spawn a goroutine to delete the task
	te.execItem(task)

	// Give the goroutine time to execute
	time.Sleep(50 * time.Millisecond)

	// The task should be deleted
	te.tasklk.RLock()
	_, exists := te.tasks["once-1"]
	te.tasklk.RUnlock()

	if exists {
		t.Error("type 0 task with past tick should be deleted")
	}
}

// TestExecItem_Type1_PastTick_AdvancesTick verifies that a minute-recurring timer
// (type 1) with a past tick advances the tick by 1 minute.
func TestExecItem_Type1_PastTick_AdvancesTick(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	past := time.Now().Add(-time.Minute)
	task := &timerExec{
		tt:   &model.TTrigger{Id: "minute-1", Name: "minute-1", Types: "timer"},
		typ:  1,
		tick: past,
	}

	before := time.Now()
	te.execItem(task)

	// Tick should advance by 1 minute
	expectedMin := before.Add(time.Minute)
	if task.tick.Before(expectedMin.Add(-time.Second)) || task.tick.After(expectedMin.Add(time.Second)) {
		t.Errorf("type 1 tick should be ~%v, got %v", expectedMin, task.tick)
	}
}

// TestExecItem_Type2_PastTick_AdvancesTick verifies that an hour-recurring timer
// (type 2) with a past tick advances the tick by 1 hour.
func TestExecItem_Type2_PastTick_AdvancesTick(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	past := time.Now().Add(-time.Hour)
	task := &timerExec{
		tt:   &model.TTrigger{Id: "hour-1", Name: "hour-1", Types: "timer"},
		typ:  2,
		tick: past,
	}

	before := time.Now()
	te.execItem(task)

	// Tick should advance by 1 hour
	expectedMin := before.Add(time.Hour)
	if task.tick.Before(expectedMin.Add(-time.Second)) || task.tick.After(expectedMin.Add(time.Second)) {
		t.Errorf("type 2 tick should be ~%v, got %v", expectedMin, task.tick)
	}
}

// TestExecItem_Type3_PastTick_AdvancesTick verifies that a day-recurring timer
// (type 3) with a past tick advances the tick by 24 hours.
func TestExecItem_Type3_PastTick_AdvancesTick(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	past := time.Now().Add(-24 * time.Hour)
	task := &timerExec{
		tt:   &model.TTrigger{Id: "day-1", Name: "day-1", Types: "timer"},
		typ:  3,
		tick: past,
	}

	before := time.Now()
	te.execItem(task)

	// Tick should advance by 24 hours
	expectedMin := before.Add(24 * time.Hour)
	if task.tick.Before(expectedMin.Add(-time.Second)) || task.tick.After(expectedMin.Add(time.Second)) {
		t.Errorf("type 3 tick should be ~%v, got %v", expectedMin, task.tick)
	}
}

// TestExecItem_Type4_PastTick_AdvancesTick verifies that a week-recurring timer
// (type 4) with a past tick advances the tick by 7 days.
func TestExecItem_Type4_PastTick_AdvancesTick(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	past := time.Now().Add(-7 * 24 * time.Hour)
	task := &timerExec{
		tt:   &model.TTrigger{Id: "week-1", Name: "week-1", Types: "timer"},
		typ:  4,
		tick: past,
	}

	before := time.Now()
	te.execItem(task)

	// Tick should advance by 7 days
	expectedMin := before.Add(7 * 24 * time.Hour)
	if task.tick.Before(expectedMin.Add(-time.Second)) || task.tick.After(expectedMin.Add(time.Second)) {
		t.Errorf("type 4 tick should be ~%v, got %v", expectedMin, task.tick)
	}
}

// TestExecItem_Type5_PastTick_AdvancesTick verifies that a month-recurring timer
// (type 5) with a past tick advances the tick by 30 days.
func TestExecItem_Type5_PastTick_AdvancesTick(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	past := time.Now().Add(-30 * 24 * time.Hour)
	task := &timerExec{
		tt:   &model.TTrigger{Id: "month-1", Name: "month-1", Types: "timer"},
		typ:  5,
		tick: past,
	}

	before := time.Now()
	te.execItem(task)

	// Tick should advance by 30 days
	expectedMin := before.Add(30 * 24 * time.Hour)
	if task.tick.Before(expectedMin.Add(-time.Second)) || task.tick.After(expectedMin.Add(time.Second)) {
		t.Errorf("type 5 tick should be ~%v, got %v", expectedMin, task.tick)
	}
}

// TestRun_MultipleTasks_MixedTicks verifies run() processes multiple tasks with
// both past and future ticks correctly.
func TestRun_MultipleTasks_MixedTicks(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	past := time.Now().Add(-time.Minute)
	future := time.Now().Add(time.Hour)

	// Past tick - should execute
	te.tasks["past-1"] = &timerExec{
		tt:   &model.TTrigger{Id: "past-1", Name: "past-1", Types: "timer"},
		typ:  1,
		tick: past,
	}

	// Future tick - should skip
	te.tasks["future-1"] = &timerExec{
		tt:   &model.TTrigger{Id: "future-1", Name: "future-1", Types: "timer"},
		typ:  1,
		tick: future,
	}

	te.run()

	// Past tick should have advanced
	if te.tasks["past-1"].tick.Equal(past) {
		t.Error("past-1 tick should have advanced")
	}

	// Future tick should remain unchanged
	if !te.tasks["future-1"].tick.Equal(future) {
		t.Error("future-1 tick should not change")
	}
}

// TestRun_ConcurrentAccess verifies run() can be called concurrently without race conditions.
func TestRun_ConcurrentAccess(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	// Add some tasks
	for i := 0; i < 10; i++ {
		id := "task-" + string(rune('a'+i))
		te.tasks[id] = &timerExec{
			tt:   &model.TTrigger{Id: id, Name: id, Types: "timer"},
			typ:  int64(i%5 + 1),
			tick: time.Now().Add(time.Duration(i) * time.Second),
		}
	}

	var wg sync.WaitGroup
	// Run multiple goroutines calling run() concurrently
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			te.run()
		}()
	}

	wg.Wait()
}

// TestResetOne_AllTypes verifies resetOne handles all timer types correctly.
func TestResetOne_AllTypes(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	future := time.Now().Add(time.Hour)
	types := []int64{0, 1, 2, 3, 4, 5}

	for _, typ := range types {
		id := "type-" + string(rune('0'+typ))
		params := map[string]interface{}{
			"timerType": typ,
			"dates":     future.Format(time.RFC3339Nano),
		}
		paramsJSON, _ := json.Marshal(params)

		tmr := &model.TTrigger{
			Id:      id,
			Name:    id,
			Types:   "timer",
			Params:  string(paramsJSON),
			Enabled: 1,
		}

		err := te.resetOne(tmr)
		if err != nil {
			t.Errorf("resetOne for type %d failed: %v", typ, err)
			continue
		}

		te.tasklk.RLock()
		task, exists := te.tasks[id]
		te.tasklk.RUnlock()

		if !exists {
			t.Errorf("task %s should exist after resetOne", id)
			continue
		}

		if task.typ != typ {
			t.Errorf("task %s type should be %d, got %d", id, typ, task.typ)
		}
	}
}

// TestResetOne_UpdateExistingTask verifies resetOne updates an existing task
// rather than creating a duplicate.
func TestResetOne_UpdateExistingTask(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	future1 := time.Now().Add(time.Hour)
	params1 := map[string]interface{}{
		"timerType": 1,
		"dates":     future1.Format(time.RFC3339Nano),
	}
	paramsJSON1, _ := json.Marshal(params1)

	tmr1 := &model.TTrigger{
		Id:      "update-test",
		Name:    "update-test",
		Types:   "timer",
		Params:  string(paramsJSON1),
		Enabled: 1,
	}

	err := te.resetOne(tmr1)
	if err != nil {
		t.Fatalf("first resetOne failed: %v", err)
	}

	te.tasklk.RLock()
	task1 := te.tasks["update-test"]
	te.tasklk.RUnlock()

	// Now update with a different type
	future2 := time.Now().Add(2 * time.Hour)
	params2 := map[string]interface{}{
		"timerType": 2,
		"dates":     future2.Format(time.RFC3339Nano),
	}
	paramsJSON2, _ := json.Marshal(params2)

	tmr2 := &model.TTrigger{
		Id:      "update-test",
		Name:    "update-test-v2",
		Types:   "timer",
		Params:  string(paramsJSON2),
		Enabled: 1,
	}

	err = te.resetOne(tmr2)
	if err != nil {
		t.Fatalf("second resetOne failed: %v", err)
	}

	te.tasklk.RLock()
	task2 := te.tasks["update-test"]
	count := len(te.tasks)
	te.tasklk.RUnlock()

	// Should still be only one task
	if count != 1 {
		t.Errorf("expected 1 task, got %d", count)
	}

	// Should be the same task object (updated in place)
	if task1 != task2 {
		t.Error("resetOne should update existing task, not create new one")
	}

	// Type should be updated
	if task2.typ != 2 {
		t.Errorf("task type should be updated to 2, got %d", task2.typ)
	}

	// Note: resetOne does NOT update the embedded trigger pointer (task2.tt),
	// only typ/tms/tick fields. The trigger object passed in is a new one, but
	// the map stores the original pointer. This is the current design.
}

// TestDelete_NonexistentTask verifies Delete() is safe to call on non-existent tasks.
func TestDelete_NonexistentTask(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	// Should not panic
	te.Delete("nonexistent")
}

// TestDelete_ExistingTask verifies Delete() removes a task from the map.
func TestDelete_ExistingTask(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	te.tasks["to-delete"] = &timerExec{
		tt:   &model.TTrigger{Id: "to-delete", Name: "to-delete", Types: "timer"},
		typ:  1,
		tick: time.Now().Add(time.Hour),
	}

	te.Delete("to-delete")

	te.tasklk.RLock()
	_, exists := te.tasks["to-delete"]
	te.tasklk.RUnlock()

	if exists {
		t.Error("task should be deleted")
	}
}

// TestExecItem_NilTask verifies execItem handles nil task safely.
func TestExecItem_NilTask(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	// Should not panic (recover should catch it)
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("execItem(nil) should not panic, got: %v", r)
		}
	}()

	te.execItem(nil)
}

// TestExecItem_NilTrigger verifies execItem handles nil trigger safely.
func TestExecItem_NilTrigger(t *testing.T) {
	te := &TimerEngine{
		tasks: make(map[string]*timerExec),
	}

	task := &timerExec{
		tt:   nil, // nil trigger
		typ:  1,
		tick: time.Now().Add(-time.Minute),
	}

	// Should not panic (recover should catch it)
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("execItem with nil trigger should not panic, got: %v", r)
		}
	}()

	te.execItem(task)
}
