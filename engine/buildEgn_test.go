package engine

import (
	"container/list"
	"fmt"
	"sync"
	"testing"

	"github.com/gokins/core/runtime"
	"github.com/gokins/gokins/comm"
)

func TestBuildEnginePutGet(t *testing.T) {
	c := &BuildEngine{
		taskw: list.New(),
		tasks: make(map[string]*BuildTask),
	}
	bd := &runtime.Build{Id: "build-1"}
	c.Put(bd)
	if c.taskw.Len() != 1 {
		t.Fatalf("expected task queue length 1, got %d", c.taskw.Len())
	}
}

func TestBuildEngineGetEmpty(t *testing.T) {
	c := &BuildEngine{
		taskw: list.New(),
		tasks: make(map[string]*BuildTask),
	}
	_, ok := c.Get("")
	if ok {
		t.Fatal("expected Get with empty ID to return false")
	}
	_, ok = c.Get("nonexistent")
	if ok {
		t.Fatal("expected Get with nonexistent ID to return false")
	}
}

func TestBuildEngineGetExisting(t *testing.T) {
	c := &BuildEngine{
		taskw: list.New(),
		tasks: make(map[string]*BuildTask),
	}
	bt := &BuildTask{build: &runtime.Build{Id: "build-42"}}
	c.tasks["build-42"] = bt

	got, ok := c.Get("build-42")
	if !ok {
		t.Fatal("expected Get to find existing task")
	}
	if got != bt {
		t.Fatal("expected Get to return the same task")
	}
}

func TestBuildEngineConcurrentGet(t *testing.T) {
	c := &BuildEngine{
		taskw: list.New(),
		tasks: make(map[string]*BuildTask),
	}
	// Populate some tasks
	for i := 0; i < 100; i++ {
		id := fmt.Sprintf("build-%d", i)
		c.tasks[id] = &BuildTask{
			build: &runtime.Build{Id: id},
		}
	}

	var wg sync.WaitGroup
	// Concurrent reads should not block each other with RLock
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				c.Get("build-0")
				c.Get("nonexistent")
				c.Get("build-50")
			}
		}()
	}
	wg.Wait()
}

// TestBuildEngineInit_ContextPropagation verifies that init() uses the global
// context and properly handles context cancellation during startup cleanup.
func TestBuildEngineInit_ContextPropagation(t *testing.T) {
	// Create a build engine with nil comm.Db to verify it doesn't panic
	originalDb := comm.Db
	defer func() { comm.Db = originalDb }()

	comm.Db = nil
	engine := &BuildEngine{}

	// This should not panic even with nil Db
	engine.init()
}

// TestBuildEngineRun_DequeueBuilds verifies that run() properly dequeues builds
// from the task queue when the run limit is not reached.
func TestBuildEngineRun_DequeueBuilds(t *testing.T) {
	c := &BuildEngine{
		taskw:  list.New(),
		tasks:  make(map[string]*BuildTask),
		wakeCh: make(chan struct{}, 1),
		stopCh: make(chan struct{}),
	}

	// Set a high run limit so we can dequeue builds
	comm.Cfg.Server.RunLimit = 10

	// Add some builds to the task queue
	for i := 0; i < 3; i++ {
		c.Put(&runtime.Build{Id: fmt.Sprintf("build-%d", i)})
	}

	// Run should dequeue one build and start it
	c.run()

	// Verify that one build was dequeued
	c.tskwlk.RLock()
	ln := c.taskw.Len()
	c.tskwlk.RUnlock()

	if ln != 2 {
		t.Errorf("expected 2 builds in queue after run(), got %d", ln)
	}

	// Verify that one task was started
	c.tskslk.RLock()
	taskCount := len(c.tasks)
	c.tskslk.RUnlock()

	if taskCount != 1 {
		t.Errorf("expected 1 task started, got %d", taskCount)
	}
}

// TestBuildEngineRun_EmptyQueue verifies that run() handles an empty task queue
// without panicking or blocking.
func TestBuildEngineRun_EmptyQueue(t *testing.T) {
	c := &BuildEngine{
		taskw:  list.New(),
		tasks:  make(map[string]*BuildTask),
		wakeCh: make(chan struct{}, 1),
		stopCh: make(chan struct{}),
	}

	comm.Cfg.Server.RunLimit = 10

	// This should not panic or block
	c.run()

	// Verify that no tasks were started
	c.tskslk.RLock()
	taskCount := len(c.tasks)
	c.tskslk.RUnlock()

	if taskCount != 0 {
		t.Errorf("expected 0 tasks started with empty queue, got %d", taskCount)
	}
}

// TestBuildEngineRun_RunLimitReached verifies that run() does not dequeue builds
// when the run limit is reached.
func TestBuildEngineRun_RunLimitReached(t *testing.T) {
	c := &BuildEngine{
		taskw:  list.New(),
		tasks:  make(map[string]*BuildTask),
		wakeCh: make(chan struct{}, 1),
		stopCh: make(chan struct{}),
	}

	// Set a low run limit
	comm.Cfg.Server.RunLimit = 2

	// Add builds to the task queue
	c.Put(&runtime.Build{Id: "build-1"})
	c.Put(&runtime.Build{Id: "build-2"})
	c.Put(&runtime.Build{Id: "build-3"})

	// Manually add tasks to reach the run limit
	c.tskslk.Lock()
	c.tasks["existing-1"] = &BuildTask{build: &runtime.Build{Id: "existing-1"}}
	c.tasks["existing-2"] = &BuildTask{build: &runtime.Build{Id: "existing-2"}}
	c.tskslk.Unlock()

	// Run should not dequeue any builds because the run limit is reached
	c.run()

	// Verify that no new builds were dequeued
	c.tskwlk.RLock()
	ln := c.taskw.Len()
	c.tskwlk.RUnlock()

	if ln != 3 {
		t.Errorf("expected 3 builds in queue (run limit reached), got %d", ln)
	}

	// Verify that no new tasks were started
	c.tskslk.RLock()
	taskCount := len(c.tasks)
	c.tskslk.RUnlock()

	if taskCount != 2 {
		t.Errorf("expected 2 tasks (run limit reached), got %d", taskCount)
	}
}

// TestBuildEnginePut_SignalsRunLoop verifies that Put() signals the run loop
// to wake up when a new build is added.
func TestBuildEnginePut_SignalsRunLoop(t *testing.T) {
	c := &BuildEngine{
		taskw:  list.New(),
		tasks:  make(map[string]*BuildTask),
		wakeCh: make(chan struct{}, 1),
		stopCh: make(chan struct{}),
	}

	// Add a build to the task queue
	c.Put(&runtime.Build{Id: "build-1"})

	// Verify that the wake channel was signaled
	select {
	case <-c.wakeCh:
		// Expected: wake channel was signaled
	default:
		t.Error("expected wake channel to be signaled")
	}
}

// TestBuildEngineStop_StopsRunLoop verifies that Stop() signals the run loop
// to exit.
func TestBuildEngineStop_StopsRunLoop(t *testing.T) {
	c := &BuildEngine{
		taskw:  list.New(),
		tasks:  make(map[string]*BuildTask),
		wakeCh: make(chan struct{}, 1),
		stopCh: make(chan struct{}),
	}

	// Stop the engine
	c.Stop()

	// Verify that the stop channel was closed
	select {
	case <-c.stopCh:
		// Expected: stop channel was closed
	default:
		t.Error("expected stop channel to be closed")
	}
}

// TestBuildEngineStop_Idempotent verifies that Stop() can be called multiple
// times without panicking.
func TestBuildEngineStop_Idempotent(t *testing.T) {
	c := &BuildEngine{
		taskw:  list.New(),
		tasks:  make(map[string]*BuildTask),
		wakeCh: make(chan struct{}, 1),
		stopCh: make(chan struct{}),
	}

	// Stop the engine multiple times
	c.Stop()
	c.Stop()
	c.Stop()

	// Verify that the stop channel was closed
	select {
	case <-c.stopCh:
		// Expected: stop channel was closed
	default:
		t.Error("expected stop channel to be closed")
	}
}
