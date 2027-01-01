package engine

import (
	"context"
	"fmt"
	"time"

	"github.com/gokins/core/common"
	"github.com/gokins/core/runtime"
	"github.com/gokins/gokins/comm"
	"github.com/gokins/gokins/model"
	"github.com/gokins/gokins/util"
)

// errDbNotReady is returned when comm.Db is nil, typically during tests
// or before the database has been initialized.
var errDbNotReady = fmt.Errorf("database not initialized")

// taskCtx returns the BuildTask's own context if available (which has a timeout
// bounded to the build deadline), otherwise falls back to the global comm.Ctx.
// This ensures database operations within a build task respect the build's
// deadline rather than using an unbounded global context.
func (c *BuildTask) taskCtx() context.Context {
	if c.ctx != nil {
		return c.ctx
	}
	return comm.Ctx
}

func (c *BuildTask) updateBuild(build *runtime.Build) (rterr error) {
	defer util.RecoverResult(&rterr, "BuildTask.updateBuild")

	if comm.Db == nil {
		return errDbNotReady
	}

	ctx := c.taskCtx()

	e := &model.TBuild{
		Status:   build.Status,
		Error:    build.Error,
		Event:    build.Event,
		Started:  build.Started,
		Finished: build.Finished,
		Updated:  time.Now(),
	}
	if _, err := comm.Db.Context(ctx).Cols("status", "event", "error", "started", "finished", "updated").
		Where("id=?", build.Id).Update(e); err != nil {
		return fmt.Errorf("update build %s: %w", build.Id, err)
	}

	if !common.BuildStatusEnded(e.Status) {
		return nil
	}
	return c.cancelBuildChildren(ctx, build.Id)
}

// cancelBuildChildren marks all non-terminal stages, steps, and commands
// under the given build as cancelled. This is called when a build reaches
// a terminal status to ensure no orphaned running records remain.
func (c *BuildTask) cancelBuildChildren(ctx context.Context, buildID string) (rterr error) {
	defer util.RecoverResult(&rterr, "BuildTask.cancelBuildChildren")
	if comm.Db == nil {
		return errDbNotReady
	}
	now := time.Now()
	stge := &model.TStage{
		Status:   common.BuildStatusCancel,
		Finished: now,
		Updated:  now,
	}
	if _, err := comm.Db.Context(ctx).Cols("status", "finished", "updated").
		Where("build_id=? and `status`!=? and `status`!=? and `status`!=?",
			buildID, common.BuildStatusOk, common.BuildStatusError, common.BuildStatusCancel).Update(stge); err != nil {
		return fmt.Errorf("cancel stages for build %s: %w", buildID, err)
	}
	stpe := &model.TStep{
		Status:   common.BuildStatusCancel,
		Finished: now,
		Updated:  now,
	}
	if _, err := comm.Db.Context(ctx).Cols("status", "finished", "updated").
		Where("build_id=? and `status`!=? and `status`!=? and `status`!=?",
			buildID, common.BuildStatusOk, common.BuildStatusError, common.BuildStatusCancel).Update(stpe); err != nil {
		return fmt.Errorf("cancel steps for build %s: %w", buildID, err)
	}
	cmde := &model.TCmdLine{
		Status:   common.BuildStatusCancel,
		Finished: now,
	}
	if _, err := comm.Db.Context(ctx).Cols("status", "finished").
		Where("build_id=? and `status`!=? and `status`!=? and `status`!=?",
			buildID, common.BuildStatusOk, common.BuildStatusError, common.BuildStatusCancel).Update(cmde); err != nil {
		return fmt.Errorf("cancel cmds for build %s: %w", buildID, err)
	}
	return nil
}

func (c *BuildTask) updateStage(stage *runtime.Stage) (rterr error) {
	defer util.RecoverResult(&rterr, "BuildTask.updateStage")
	if comm.Db == nil {
		return errDbNotReady
	}

	ctx := c.taskCtx()

	e := &model.TStage{
		Status:   stage.Status,
		Error:    stage.Error,
		Started:  stage.Started,
		Finished: stage.Finished,
		Updated:  time.Now(),
	}
	if _, err := comm.Db.Context(ctx).Cols("status", "error", "started", "finished", "updated").
		Where("id=?", stage.Id).Update(e); err != nil {
		return fmt.Errorf("update stage %s: %w", stage.Id, err)
	}

	if !common.BuildStatusEnded(e.Status) {
		return nil
	}
	return c.cancelStageChildren(ctx, stage.Id)
}

// cancelStageChildren marks all non-terminal steps under the given stage
// as cancelled. This is called when a stage reaches a terminal status to
// ensure no orphaned running records remain.
func (c *BuildTask) cancelStageChildren(ctx context.Context, stageID string) (rterr error) {
	defer util.RecoverResult(&rterr, "BuildTask.cancelStageChildren")
	if comm.Db == nil {
		return errDbNotReady
	}
	now := time.Now()
	stpe := &model.TStep{
		Status:   common.BuildStatusCancel,
		Finished: now,
		Updated:  now,
	}
	if _, err := comm.Db.Context(ctx).Cols("status", "finished", "updated").
		Where("stage_id=? and `status`!=? and `status`!=? and `status`!=?",
			stageID, common.BuildStatusOk, common.BuildStatusError, common.BuildStatusCancel).Update(stpe); err != nil {
		return fmt.Errorf("cancel steps for stage %s: %w", stageID, err)
	}
	return nil
}

func (c *BuildTask) updateStep(job *jobSync) (rterr error) {
	defer util.RecoverResult(&rterr, "BuildTask.updateStep")
	if comm.Db == nil {
		return errDbNotReady
	}

	ctx := c.taskCtx()

	job.RLock()
	defer job.RUnlock()
	e := &model.TStep{
		Status:   job.step.Status,
		Event:    job.step.Event,
		Error:    job.step.Error,
		ExitCode: job.step.ExitCode,
		Started:  job.step.Started,
		Finished: job.step.Finished,
		Updated:  time.Now(),
	}
	if _, err := comm.Db.Context(ctx).Cols("status", "event", "error", "exit_code", "started", "finished", "updated").
		Where("id=?", job.step.Id).Update(e); err != nil {
		return fmt.Errorf("update step %s: %w", job.step.Id, err)
	}

	if !common.BuildStatusEnded(e.Status) {
		return nil
	}
	return c.cancelStepChildren(ctx, job.step.Id)
}

// cancelStepChildren marks all non-terminal commands under the given step
// as cancelled. This is called when a step reaches a terminal status to
// ensure no orphaned running records remain.
func (c *BuildTask) cancelStepChildren(ctx context.Context, stepID string) (rterr error) {
	defer util.RecoverResult(&rterr, "BuildTask.cancelStepChildren")
	if comm.Db == nil {
		return errDbNotReady
	}
	now := time.Now()
	cmde := &model.TCmdLine{
		Status:   common.BuildStatusCancel,
		Finished: now,
	}
	if _, err := comm.Db.Context(ctx).Cols("status", "finished").
		Where("step_id=? and `status`!=? and `status`!=? and `status`!=?",
			stepID, common.BuildStatusOk, common.BuildStatusError, common.BuildStatusCancel).Update(cmde); err != nil {
		return fmt.Errorf("cancel cmds for step %s: %w", stepID, err)
	}
	return nil
}

func (c *BuildTask) updateStepCmd(cmd *cmdSync) (rterr error) {
	defer util.RecoverResult(&rterr, "BuildTask.updateStepCmd")
	if comm.Db == nil {
		return errDbNotReady
	}

	ctx := c.taskCtx()

	cmd.RLock()
	defer cmd.RUnlock()
	cmde := &model.TCmdLine{
		Status: cmd.status,
		Code:   cmd.code,
	}
	cols := []string{"status"}
	switch cmd.status {
	case common.BuildStatusRunning:
		cmde.Started = cmd.started
		cols = append(cols, "started")
	default:
		cmde.Finished = cmd.finished
		cols = append(cols, "finished")
	}
	if _, err := comm.Db.Context(ctx).Cols(cols...).Where("id=?", cmd.cmd.Id).Update(cmde); err != nil {
		return fmt.Errorf("update cmd %s: %w", cmd.cmd.Id, err)
	}
	return nil
}
