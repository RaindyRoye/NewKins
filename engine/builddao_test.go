package engine

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/gokins/core/common"
	"github.com/gokins/core/runtime"
	"github.com/gokins/gokins/comm"
	"github.com/gokins/gokins/model"
	_ "github.com/mattn/go-sqlite3"
	"xorm.io/xorm"
)

// setupTestDB creates an in-memory SQLite database with the necessary tables
// for testing buildDao functions.
func setupTestDB(t *testing.T) *xorm.Engine {
	t.Helper()
	// Use shared cache for in-memory database to support concurrent access
	db, err := xorm.NewEngine("sqlite3", "file::memory:?cache=shared")
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Create tables
	tables := []struct {
		name  string
		model any
	}{
		{"t_build", &model.TBuild{}},
		{"t_stage", &model.TStage{}},
		{"t_step", &model.TStep{}},
		{"t_cmd_line", &model.TCmdLine{}},
	}

	for _, tbl := range tables {
		if err := db.Sync2(tbl.model); err != nil {
			t.Fatalf("failed to create table %s: %v", tbl.name, err)
		}
	}

	return db
}

// createTestBuildTask creates a BuildTask with a context for testing.
func createTestBuildTask(ctx context.Context) *BuildTask {
	return &BuildTask{
		ctx: ctx,
	}
}

func TestUpdateStage_NonEndedStatus(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Set up comm.Db for testing
	originalDb := comm.Db
	comm.Db = db
	defer func() { comm.Db = originalDb }()

	ctx := context.Background()
	task := createTestBuildTask(ctx)

	// Create a test stage in the database
	stageId := "test-stage-001"
	stage := &model.TStage{
		Id:      stageId,
		BuildId: "build-001",
		Status:  common.BuildStatusPending,
		Name:    "test-stage",
		Created: time.Now(),
		Updated: time.Now(),
	}
	_, err := db.InsertOne(stage)
	if err != nil {
		t.Fatalf("failed to insert test stage: %v", err)
	}

	// Call updateStage with a non-ended status
	runtimeStage := &runtime.Stage{
		Id:      stageId,
		BuildId: "build-001",
		Name:    "test-stage",
		Status:  common.BuildStatusRunning,
		Started: time.Now(),
	}
	task.updateStage(runtimeStage)

	// Verify the stage was updated
	updated := &model.TStage{}
	ok, err := db.Where("id=?", stageId).Get(updated)
	if err != nil {
		t.Fatalf("failed to query updated stage: %v", err)
	}
	if !ok {
		t.Fatal("stage not found after update")
	}
	if updated.Status != common.BuildStatusRunning {
		t.Errorf("expected status %q, got %q", common.BuildStatusRunning, updated.Status)
	}
}

func TestUpdateStage_EndedStatus_CancelsPendingSteps(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Set up comm.Db for testing
	originalDb := comm.Db
	comm.Db = db
	defer func() { comm.Db = originalDb }()

	ctx := context.Background()
	task := createTestBuildTask(ctx)

	// Create a test stage
	stageId := "test-stage-002"
	stage := &model.TStage{
		Id:      stageId,
		BuildId: "build-002",
		Status:  common.BuildStatusRunning,
		Name:    "test-stage",
		Created: time.Now(),
		Updated: time.Now(),
	}
	_, err := db.InsertOne(stage)
	if err != nil {
		t.Fatalf("failed to insert test stage: %v", err)
	}

	// Create pending steps for this stage
	step1 := &model.TStep{
		Id:      "step-001",
		StageId: stageId,
		BuildId: "build-002",
		Status:  common.BuildStatusPending,
		Created: time.Now(),
		Updated: time.Now(),
	}
	step2 := &model.TStep{
		Id:      "step-002",
		StageId: stageId,
		BuildId: "build-002",
		Status:  common.BuildStatusRunning,
		Created: time.Now(),
		Updated: time.Now(),
	}
	step3 := &model.TStep{
		Id:      "step-003",
		StageId: stageId,
		BuildId: "build-002",
		Status:  common.BuildStatusOk, // Should not be canceled
		Created: time.Now(),
		Updated: time.Now(),
	}
	_, err = db.Insert(step1, step2, step3)
	if err != nil {
		t.Fatalf("failed to insert test steps: %v", err)
	}

	// Call updateStage with an ended status (error)
	runtimeStage := &runtime.Stage{
		Id:      stageId,
		BuildId: "build-002",
		Name:    "test-stage",
		Status:  common.BuildStatusError,
		Error:   "test error",
		Started: time.Now(),
	}
	task.updateStage(runtimeStage)

	// Verify pending steps were canceled
	pendingSteps := []string{"step-001", "step-002"}
	for _, stepId := range pendingSteps {
		updated := &model.TStep{}
		ok, err := db.Where("id=?", stepId).Get(updated)
		if err != nil {
			t.Fatalf("failed to query step %s: %v", stepId, err)
		}
		if !ok {
			t.Fatalf("step %s not found", stepId)
		}
		if updated.Status != common.BuildStatusCancel {
			t.Errorf("step %s: expected status %q, got %q", stepId, common.BuildStatusCancel, updated.Status)
		}
	}

	// Verify Ok status step was not canceled
	okStep := &model.TStep{}
	ok, err := db.Where("id=?", "step-003").Get(okStep)
	if err != nil {
		t.Fatalf("failed to query step-003: %v", err)
	}
	if !ok {
		t.Fatal("step-003 not found")
	}
	if okStep.Status != common.BuildStatusOk {
		t.Errorf("step-003 should remain Ok, got %q", okStep.Status)
	}
}

func TestUpdateStage_ContextCancellation(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Set up comm.Db for testing
	originalDb := comm.Db
	comm.Db = db
	defer func() { comm.Db = originalDb }()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	task := createTestBuildTask(ctx)

	// Create a test stage
	stageId := "test-stage-003"
	stage := &model.TStage{
		Id:      stageId,
		BuildId: "build-003",
		Status:  common.BuildStatusPending,
		Name:    "test-stage",
		Created: time.Now(),
		Updated: time.Now(),
	}
	_, err := db.InsertOne(stage)
	if err != nil {
		t.Fatalf("failed to insert test stage: %v", err)
	}

	// Call updateStage with cancelled context
	runtimeStage := &runtime.Stage{
		Id:      stageId,
		BuildId: "build-003",
		Name:    "test-stage",
		Status:  common.BuildStatusRunning,
	}
	// Should not panic even with cancelled context
	task.updateStage(runtimeStage)
}

func TestUpdateStage_ConcurrentUpdates(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Set up comm.Db for testing
	originalDb := comm.Db
	comm.Db = db
	defer func() { comm.Db = originalDb }()

	// Create multiple stages
	for i := 0; i < 10; i++ {
		stage := &model.TStage{
			Id:      fmt.Sprintf("stage-%d", i),
			BuildId: fmt.Sprintf("build-%d", i),
			Status:  common.BuildStatusPending,
			Name:    fmt.Sprintf("stage-%d", i),
			Created: time.Now(),
			Updated: time.Now(),
		}
		_, err := db.InsertOne(stage)
		if err != nil {
			t.Fatalf("failed to insert stage %d: %v", i, err)
		}
	}

	var wg sync.WaitGroup
	ctx := context.Background()

	// Run concurrent updates
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			task := createTestBuildTask(ctx)
			stageId := fmt.Sprintf("stage-%d", idx)
			runtimeStage := &runtime.Stage{
				Id:      stageId,
				BuildId: fmt.Sprintf("build-%d", idx),
				Name:    stageId,
				Status:  common.BuildStatusRunning,
			}
			task.updateStage(runtimeStage)
		}(i)
	}

	wg.Wait()

	// Verify all stages were updated
	for i := 0; i < 10; i++ {
		stageId := fmt.Sprintf("stage-%d", i)
		updated := &model.TStage{}
		ok, err := db.Where("id=?", stageId).Get(updated)
		if err != nil {
			t.Fatalf("failed to query stage %s: %v", stageId, err)
		}
		if !ok {
			t.Fatalf("stage %s not found", stageId)
		}
		if updated.Status != common.BuildStatusRunning {
			t.Errorf("stage %s: expected status %q, got %q", stageId, common.BuildStatusRunning, updated.Status)
		}
	}
}
