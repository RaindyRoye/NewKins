package engine

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/gokins/core/common"
	"github.com/gokins/core/runtime"
	"github.com/gokins/gokins/comm"
	"github.com/gokins/gokins/model"
	"github.com/gokins/runner/runners"
	_ "github.com/mattn/go-sqlite3"
	"xorm.io/xorm"
)

// setupBuildDaoTestDB creates an in-memory SQLite database for buildDao tests
func setupBuildDaoTestDB(t *testing.T) *xorm.Engine {
	t.Helper()
	eng, err := xorm.NewEngine("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Sync all model tables
	err = eng.Sync2(
		&model.TBuild{},
		&model.TStage{},
		&model.TStep{},
		&model.TCmdLine{},
	)
	if err != nil {
		t.Fatalf("failed to sync tables: %v", err)
	}

	// Set the global DB engine for tests
	comm.Db = eng
	ctx, cancel := context.WithCancel(context.Background())
	comm.Ctx = ctx
	t.Cleanup(func() {
		cancel()
		eng.Close()
		comm.Db = nil
	})

	return eng
}

// TestBuildTask_UpdateBuild_RunningStatus tests updateBuild with a running status
func TestBuildTask_UpdateBuild_RunningStatus(t *testing.T) {
	eng := setupBuildDaoTestDB(t)

	// Insert a test build
	build := &model.TBuild{
		Id:        "build-1",
		Status:    common.BuildStatusPending,
		Created:   time.Now(),
		Updated:   time.Now(),
	}
	_, err := eng.Insert(build)
	if err != nil {
		t.Fatalf("failed to insert build: %v", err)
	}

	// Create BuildTask with a context
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	bt := &BuildTask{
		ctx:    ctx,
		cncl:   cancel,
		build:  &runtime.Build{Id: "build-1"},
		stages: make(map[string]*taskStage),
		jobs:   make(map[string]*jobSync),
	}

	// Update build with running status
	rtBuild := &runtime.Build{
		Id:      "build-1",
		Status:  common.BuildStatusRunning,
		Started: time.Now(),
		Updated: time.Now(),
	}

	bt.updateBuild(rtBuild)

	// Verify the update
	updated := &model.TBuild{}
	ok, err := eng.Where("id=?", "build-1").Get(updated)
	if err != nil {
		t.Fatalf("failed to query build: %v", err)
	}
	if !ok {
		t.Fatal("build not found after update")
	}
	if updated.Status != common.BuildStatusRunning {
		t.Errorf("expected status %s, got %s", common.BuildStatusRunning, updated.Status)
	}
}

// TestBuildTask_UpdateBuild_EndedStatus tests updateBuild with an ended status (cascades to stages/steps/cmds)
func TestBuildTask_UpdateBuild_EndedStatus(t *testing.T) {
	eng := setupBuildDaoTestDB(t)

	// Insert test build
	build := &model.TBuild{
		Id:        "build-2",
		Status:    common.BuildStatusRunning,
		Created:   time.Now(),
		Updated:   time.Now(),
	}
	_, err := eng.Insert(build)
	if err != nil {
		t.Fatalf("failed to insert build: %v", err)
	}

	// Insert test stage (in running state)
	stage := &model.TStage{
		Id:      "stage-1",
		BuildId: "build-2",
		Status:  common.BuildStatusRunning,
	}
	_, err = eng.Insert(stage)
	if err != nil {
		t.Fatalf("failed to insert stage: %v", err)
	}

	// Insert test step (in running state)
	step := &model.TStep{
		Id:      "step-1",
		BuildId: "build-2",
		Status:  common.BuildStatusRunning,
	}
	_, err = eng.Insert(step)
	if err != nil {
		t.Fatalf("failed to insert step: %v", err)
	}

	// Insert test cmdline (in running state)
	cmdline := &model.TCmdLine{
		Id:      "cmd-1",
		BuildId: "build-2",
		Status:  common.BuildStatusRunning,
	}
	_, err = eng.Insert(cmdline)
	if err != nil {
		t.Fatalf("failed to insert cmdline: %v", err)
	}

	// Create BuildTask
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	bt := &BuildTask{
		ctx:    ctx,
		cncl:   cancel,
		build:  &runtime.Build{Id: "build-2"},
		stages: make(map[string]*taskStage),
		jobs:   make(map[string]*jobSync),
	}

	// Update build with ended status (cancelled)
	rtBuild := &runtime.Build{
		Id:       "build-2",
		Status:   common.BuildStatusCancel,
		Finished: time.Now(),
		Updated:  time.Now(),
	}

	bt.updateBuild(rtBuild)

	// Verify build updated
	updatedBuild := &model.TBuild{}
	ok, _ := eng.Where("id=?", "build-2").Get(updatedBuild)
	if !ok {
		t.Fatal("build not found")
	}
	if updatedBuild.Status != common.BuildStatusCancel {
		t.Errorf("build status: expected %s, got %s", common.BuildStatusCancel, updatedBuild.Status)
	}

	// Verify stage cascaded to cancel
	updatedStage := &model.TStage{}
	ok, _ = eng.Where("id=?", "stage-1").Get(updatedStage)
	if !ok {
		t.Fatal("stage not found")
	}
	if updatedStage.Status != common.BuildStatusCancel {
		t.Errorf("stage status: expected %s, got %s", common.BuildStatusCancel, updatedStage.Status)
	}

	// Verify step cascaded to cancel
	updatedStep := &model.TStep{}
	ok, _ = eng.Where("id=?", "step-1").Get(updatedStep)
	if !ok {
		t.Fatal("step not found")
	}
	if updatedStep.Status != common.BuildStatusCancel {
		t.Errorf("step status: expected %s, got %s", common.BuildStatusCancel, updatedStep.Status)
	}

	// Verify cmdline cascaded to cancel
	updatedCmd := &model.TCmdLine{}
	ok, _ = eng.Where("id=?", "cmd-1").Get(updatedCmd)
	if !ok {
		t.Fatal("cmdline not found")
	}
	if updatedCmd.Status != common.BuildStatusCancel {
		t.Errorf("cmdline status: expected %s, got %s", common.BuildStatusCancel, updatedCmd.Status)
	}
}

// TestBuildTask_UpdateStage_RunningStatus tests updateStage with a running status
func TestBuildTask_UpdateStage_RunningStatus(t *testing.T) {
	eng := setupBuildDaoTestDB(t)

	// Insert test stage
	stage := &model.TStage{
		Id:      "stage-2",
		BuildId: "build-x",
		Status:  common.BuildStatusPending,
	}
	_, err := eng.Insert(stage)
	if err != nil {
		t.Fatalf("failed to insert stage: %v", err)
	}

	// Create BuildTask
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	bt := &BuildTask{
		ctx:    ctx,
		cncl:   cancel,
		stages: make(map[string]*taskStage),
		jobs:   make(map[string]*jobSync),
	}

	// Update stage with running status
	rtStage := &runtime.Stage{
		Id:      "stage-2",
		Status:  common.BuildStatusRunning,
		Started: time.Now(),
	}

	bt.updateStage(rtStage)

	// Verify the update
	updated := &model.TStage{}
	ok, err := eng.Where("id=?", "stage-2").Get(updated)
	if err != nil {
		t.Fatalf("failed to query stage: %v", err)
	}
	if !ok {
		t.Fatal("stage not found after update")
	}
	if updated.Status != common.BuildStatusRunning {
		t.Errorf("expected status %s, got %s", common.BuildStatusRunning, updated.Status)
	}
}

// TestBuildTask_UpdateStage_EndedStatus tests updateStage with an ended status (cascades to steps)
func TestBuildTask_UpdateStage_EndedStatus(t *testing.T) {
	eng := setupBuildDaoTestDB(t)

	// Insert test stage
	stage := &model.TStage{
		Id:      "stage-3",
		BuildId: "build-y",
		Status:  common.BuildStatusRunning,
	}
	_, err := eng.Insert(stage)
	if err != nil {
		t.Fatalf("failed to insert stage: %v", err)
	}

	// Insert test step (in running state)
	step := &model.TStep{
		Id:      "step-3",
		StageId: "stage-3",
		Status:  common.BuildStatusRunning,
	}
	_, err = eng.Insert(step)
	if err != nil {
		t.Fatalf("failed to insert step: %v", err)
	}

	// Create BuildTask
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	bt := &BuildTask{
		ctx:    ctx,
		cncl:   cancel,
		stages: make(map[string]*taskStage),
		jobs:   make(map[string]*jobSync),
	}

	// Update stage with ended status (error)
	rtStage := &runtime.Stage{
		Id:       "stage-3",
		Status:   common.BuildStatusError,
		Error:    "stage failed",
		Finished: time.Now(),
	}

	bt.updateStage(rtStage)

	// Verify stage updated
	updatedStage := &model.TStage{}
	ok, _ := eng.Where("id=?", "stage-3").Get(updatedStage)
	if !ok {
		t.Fatal("stage not found")
	}
	if updatedStage.Status != common.BuildStatusError {
		t.Errorf("stage status: expected %s, got %s", common.BuildStatusError, updatedStage.Status)
	}
	if updatedStage.Error != "stage failed" {
		t.Errorf("stage error: expected 'stage failed', got %s", updatedStage.Error)
	}

	// Verify step cascaded to cancel
	updatedStep := &model.TStep{}
	ok, _ = eng.Where("id=?", "step-3").Get(updatedStep)
	if !ok {
		t.Fatal("step not found")
	}
	if updatedStep.Status != common.BuildStatusCancel {
		t.Errorf("step status: expected %s, got %s", common.BuildStatusCancel, updatedStep.Status)
	}
}

// TestBuildTask_UpdateStep_RunningStatus tests updateStep with a running status
func TestBuildTask_UpdateStep_RunningStatus(t *testing.T) {
	eng := setupBuildDaoTestDB(t)

	// Insert test step
	step := &model.TStep{
		Id:      "step-4",
		BuildId: "build-z",
		Status:  common.BuildStatusPending,
	}
	_, err := eng.Insert(step)
	if err != nil {
		t.Fatalf("failed to insert step: %v", err)
	}

	// Create BuildTask
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	bt := &BuildTask{
		ctx:    ctx,
		cncl:   cancel,
		stages: make(map[string]*taskStage),
		jobs:   make(map[string]*jobSync),
	}

	// Create jobSync with step data
	rtStep := &runtime.Step{
		Id:      "step-4",
		Status:  common.BuildStatusRunning,
		Started: time.Now(),
	}
	job := &jobSync{
		RWMutex: sync.RWMutex{},
		step:    rtStep,
	}

	bt.updateStep(job)

	// Verify the update
	updated := &model.TStep{}
	ok, err := eng.Where("id=?", "step-4").Get(updated)
	if err != nil {
		t.Fatalf("failed to query step: %v", err)
	}
	if !ok {
		t.Fatal("step not found after update")
	}
	if updated.Status != common.BuildStatusRunning {
		t.Errorf("expected status %s, got %s", common.BuildStatusRunning, updated.Status)
	}
}

// TestBuildTask_UpdateStep_EndedStatus tests updateStep with an ended status (cascades to cmdlines)
func TestBuildTask_UpdateStep_EndedStatus(t *testing.T) {
	eng := setupBuildDaoTestDB(t)

	// Insert test step
	step := &model.TStep{
		Id:      "step-5",
		BuildId: "build-w",
		Status:  common.BuildStatusRunning,
	}
	_, err := eng.Insert(step)
	if err != nil {
		t.Fatalf("failed to insert step: %v", err)
	}

	// Insert test cmdline (in running state)
	cmdline := &model.TCmdLine{
		Id:     "cmd-5",
		StepId: "step-5",
		Status: common.BuildStatusRunning,
	}
	_, err = eng.Insert(cmdline)
	if err != nil {
		t.Fatalf("failed to insert cmdline: %v", err)
	}

	// Create BuildTask
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	bt := &BuildTask{
		ctx:    ctx,
		cncl:   cancel,
		stages: make(map[string]*taskStage),
		jobs:   make(map[string]*jobSync),
	}

	// Create jobSync with ended step
	rtStep := &runtime.Step{
		Id:       "step-5",
		Status:   common.BuildStatusError,
		Error:    "step failed",
		ExitCode: 1,
		Finished: time.Now(),
	}
	job := &jobSync{
		RWMutex: sync.RWMutex{},
		step:    rtStep,
	}

	bt.updateStep(job)

	// Verify step updated
	updatedStep := &model.TStep{}
	ok, _ := eng.Where("id=?", "step-5").Get(updatedStep)
	if !ok {
		t.Fatal("step not found")
	}
	if updatedStep.Status != common.BuildStatusError {
		t.Errorf("step status: expected %s, got %s", common.BuildStatusError, updatedStep.Status)
	}
	if updatedStep.Error != "step failed" {
		t.Errorf("step error: expected 'step failed', got %s", updatedStep.Error)
	}
	if updatedStep.ExitCode != 1 {
		t.Errorf("step exit code: expected 1, got %d", updatedStep.ExitCode)
	}

	// Verify cmdline cascaded to cancel
	updatedCmd := &model.TCmdLine{}
	ok, _ = eng.Where("id=?", "cmd-5").Get(updatedCmd)
	if !ok {
		t.Fatal("cmdline not found")
	}
	if updatedCmd.Status != common.BuildStatusCancel {
		t.Errorf("cmdline status: expected %s, got %s", common.BuildStatusCancel, updatedCmd.Status)
	}
}

// TestBuildTask_UpdateStepCmd_RunningStatus tests updateStepCmd with running status
func TestBuildTask_UpdateStepCmd_RunningStatus(t *testing.T) {
	eng := setupBuildDaoTestDB(t)

	// Insert test cmdline
	cmdline := &model.TCmdLine{
		Id:     "cmd-6",
		StepId: "step-6",
		Status: common.BuildStatusPending,
	}
	_, err := eng.Insert(cmdline)
	if err != nil {
		t.Fatalf("failed to insert cmdline: %v", err)
	}

	// Create BuildTask
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	bt := &BuildTask{
		ctx:    ctx,
		cncl:   cancel,
		stages: make(map[string]*taskStage),
		jobs:   make(map[string]*jobSync),
	}

	// Create cmdSync with running status
	now := time.Now()
	cmd := &cmdSync{
		RWMutex:  sync.RWMutex{},
		cmd:      &runners.CmdContent{Id: "cmd-6"},
		status:   common.BuildStatusRunning,
		started:  now,
	}

	bt.updateStepCmd(cmd)

	// Verify the update
	updated := &model.TCmdLine{}
	ok, err := eng.Where("id=?", "cmd-6").Get(updated)
	if err != nil {
		t.Fatalf("failed to query cmdline: %v", err)
	}
	if !ok {
		t.Fatal("cmdline not found after update")
	}
	if updated.Status != common.BuildStatusRunning {
		t.Errorf("expected status %s, got %s", common.BuildStatusRunning, updated.Status)
	}
}

// TestBuildTask_UpdateStepCmd_EndedStatus tests updateStepCmd with ended status
func TestBuildTask_UpdateStepCmd_EndedStatus(t *testing.T) {
	eng := setupBuildDaoTestDB(t)

	// Insert test cmdline
	cmdline := &model.TCmdLine{
		Id:     "cmd-7",
		StepId: "step-7",
		Status: common.BuildStatusRunning,
	}
	_, err := eng.Insert(cmdline)
	if err != nil {
		t.Fatalf("failed to insert cmdline: %v", err)
	}

	// Create BuildTask
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	bt := &BuildTask{
		ctx:    ctx,
		cncl:   cancel,
		stages: make(map[string]*taskStage),
		jobs:   make(map[string]*jobSync),
	}

	// Create cmdSync with ended status
	now := time.Now()
	cmd := &cmdSync{
		RWMutex:  sync.RWMutex{},
		cmd:      &runners.CmdContent{Id: "cmd-7"},
		status:   common.BuildStatusError,
		code:     1,
		finished: now,
	}

	bt.updateStepCmd(cmd)

	// Verify the update
	updated := &model.TCmdLine{}
	ok, err := eng.Where("id=?", "cmd-7").Get(updated)
	if err != nil {
		t.Fatalf("failed to query cmdline: %v", err)
	}
	if !ok {
		t.Fatal("cmdline not found after update")
	}
	if updated.Status != common.BuildStatusError {
		t.Errorf("expected status %s, got %s", common.BuildStatusError, updated.Status)
	}
	if updated.Code != 1 {
		t.Errorf("expected code 1, got %d", updated.Code)
	}
}

// TestBuildTask_TaskCtx_NilContext tests taskCtx returns comm.Ctx when BuildTask.ctx is nil
func TestBuildTask_TaskCtx_NilContext(t *testing.T) {
	bt := &BuildTask{
		ctx: nil,
	}

	ctx := bt.taskCtx()
	if ctx != comm.Ctx {
		t.Error("expected taskCtx to return comm.Ctx when BuildTask.ctx is nil")
	}
}

// TestBuildTask_TaskCtx_WithContext tests taskCtx returns BuildTask.ctx when set
func TestBuildTask_TaskCtx_WithContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	bt := &BuildTask{
		ctx: ctx,
	}

	result := bt.taskCtx()
	if result != ctx {
		t.Error("expected taskCtx to return BuildTask.ctx when set")
	}
}
