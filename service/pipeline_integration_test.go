package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gokins/gokins/comm"
	"github.com/gokins/gokins/model"
	_ "github.com/mattn/go-sqlite3"
	"xorm.io/xorm"
)

// setupPipelineTestDB creates an in-memory SQLite database with all tables
// needed by Run, ReBuild, preBuild, getOrgVars, and convertVar.
func setupPipelineTestDB(t *testing.T) *xorm.Engine {
	t.Helper()
	eng, err := xorm.NewEngine("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	oldDb := comm.Db
	comm.Db = eng
	t.Cleanup(func() {
		comm.Db = oldDb
		_ = eng.Close()
	})
	if err := eng.Sync2(
		&model.TPipeline{},
		&model.TPipelineConf{},
		&model.TPipelineVersion{},
		&model.TPipelineVar{},
		&model.TOrg{},
		&model.TOrgPipe{},
		&model.TOrgVar{},
		&model.TBuild{},
		&model.TStage{},
		&model.TStep{},
		&model.TUser{},
	); err != nil {
		t.Fatalf("failed to sync schema: %v", err)
	}
	return eng
}

// --- Run ---

func TestRun_Success(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	// Create pipeline
	pipe := &model.TPipeline{
		Id:         "pipe-1",
		Name:       "test-pipeline",
		CreateTime: time.Now(),
	}
	if _, err := eng.Insert(pipe); err != nil {
		t.Fatalf("insert pipeline: %v", err)
	}

	// Create pipeline config with valid YAML
	conf := &model.TPipelineConf{
		PipelineId: "pipe-1",
		YmlContent: `stages:
  - name: build
    displayName: Build Stage
    steps:
      - name: compile
        displayName: Compile
        step: shell
        commands:
          - echo "Building..."
`,
		Url:      "https://github.com/test/repo.git",
		Username: "testuser",
	}
	if _, err := eng.Insert(conf); err != nil {
		t.Fatalf("insert pipeline config: %v", err)
	}

	// Execute Run
	tpv, build, err := Run(ctx, "user-1", "pipe-1", "abc123", "push")
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if tpv == nil {
		t.Fatal("Run returned nil TPipelineVersion")
	}
	if build == nil {
		t.Fatal("Run returned nil Build")
	}

	// Verify pipeline version
	if tpv.PipelineId != "pipe-1" {
		t.Errorf("tpv.PipelineId = %q, want %q", tpv.PipelineId, "pipe-1")
	}
	if tpv.Sha != "abc123" {
		t.Errorf("tpv.Sha = %q, want %q", tpv.Sha, "abc123")
	}
	if tpv.Events != "push" {
		t.Errorf("tpv.Events = %q, want %q", tpv.Events, "push")
	}
	if tpv.Number != 1 {
		t.Errorf("tpv.Number = %d, want 1", tpv.Number)
	}

	// Verify build
	if build.PipelineVersionId != tpv.Id {
		t.Errorf("build.PipelineVersionId = %q, want %q", build.PipelineVersionId, tpv.Id)
	}
	if build.Status != "pending" {
		t.Errorf("build.Status = %q, want %q", build.Status, "pending")
	}

	// Verify stages were created
	var stages []*model.TStage
	if err := eng.Where("build_id = ?", build.Id).Find(&stages); err != nil {
		t.Fatalf("find stages: %v", err)
	}
	if len(stages) != 1 {
		t.Fatalf("expected 1 stage, got %d", len(stages))
	}
	if stages[0].Name != "build" {
		t.Errorf("stage.Name = %q, want %q", stages[0].Name, "build")
	}

	// Verify steps were created
	var steps []*model.TStep
	if err := eng.Where("stage_id = ?", stages[0].Id).Find(&steps); err != nil {
		t.Fatalf("find steps: %v", err)
	}
	if len(steps) != 1 {
		t.Fatalf("expected 1 step, got %d", len(steps))
	}
	if steps[0].Name != "compile" {
		t.Errorf("step.Name = %q, want %q", steps[0].Name, "compile")
	}
}

func TestRun_PipelineNotFound(t *testing.T) {
	setupPipelineTestDB(t)
	ctx := context.Background()

	_, _, err := Run(ctx, "user-1", "nonexistent", "abc123", "push")
	if err == nil {
		t.Fatal("expected error for nonexistent pipeline")
	}
	if !errors.Is(err, ErrPipelineNotFound) {
		t.Errorf("error = %v, want ErrPipelineNotFound", err)
	}
}

func TestRun_EmptyYmlContent(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	pipe := &model.TPipeline{
		Id:         "pipe-empty",
		Name:       "empty-pipeline",
		CreateTime: time.Now(),
	}
	if _, err := eng.Insert(pipe); err != nil {
		t.Fatalf("insert pipeline: %v", err)
	}

	conf := &model.TPipelineConf{
		PipelineId: "pipe-empty",
		YmlContent: "",
	}
	if _, err := eng.Insert(conf); err != nil {
		t.Fatalf("insert pipeline config: %v", err)
	}

	_, _, err := Run(ctx, "user-1", "pipe-empty", "abc123", "push")
	if err == nil {
		t.Fatal("expected error for empty YAML content")
	}
	if !errors.Is(err, ErrPipelineYmlEmpty) {
		t.Errorf("error = %v, want ErrPipelineYmlEmpty", err)
	}
}

func TestRun_InvalidYaml(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	pipe := &model.TPipeline{
		Id:         "pipe-bad",
		Name:       "bad-pipeline",
		CreateTime: time.Now(),
	}
	if _, err := eng.Insert(pipe); err != nil {
		t.Fatalf("insert pipeline: %v", err)
	}

	conf := &model.TPipelineConf{
		PipelineId: "pipe-bad",
		YmlContent: "this is not valid yaml: [[[",
	}
	if _, err := eng.Insert(conf); err != nil {
		t.Fatalf("insert pipeline config: %v", err)
	}

	_, _, err := Run(ctx, "user-1", "pipe-bad", "abc123", "push")
	if err == nil {
		t.Fatal("expected error for invalid YAML")
	}
}

func TestRun_IncrementsVersionNumber(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	pipe := &model.TPipeline{
		Id:         "pipe-inc",
		Name:       "inc-pipeline",
		CreateTime: time.Now(),
	}
	if _, err := eng.Insert(pipe); err != nil {
		t.Fatalf("insert pipeline: %v", err)
	}

	conf := &model.TPipelineConf{
		PipelineId: "pipe-inc",
		YmlContent: `stages:
  - name: test
    steps:
      - name: run
        step: shell
        commands:
          - echo test
`,
	}
	if _, err := eng.Insert(conf); err != nil {
		t.Fatalf("insert pipeline config: %v", err)
	}

	// First run
	tpv1, _, err := Run(ctx, "user-1", "pipe-inc", "sha1", "push")
	if err != nil {
		t.Fatalf("first Run failed: %v", err)
	}
	if tpv1.Number != 1 {
		t.Errorf("first run number = %d, want 1", tpv1.Number)
	}

	// Second run
	tpv2, _, err := Run(ctx, "user-1", "pipe-inc", "sha2", "push")
	if err != nil {
		t.Fatalf("second Run failed: %v", err)
	}
	if tpv2.Number != 2 {
		t.Errorf("second run number = %d, want 2", tpv2.Number)
	}

	// Third run
	tpv3, _, err := Run(ctx, "user-1", "pipe-inc", "sha3", "push")
	if err != nil {
		t.Fatalf("third Run failed: %v", err)
	}
	if tpv3.Number != 3 {
		t.Errorf("third run number = %d, want 3", tpv3.Number)
	}
}

// --- ReBuild ---

func TestReBuild_Success(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	// Create pipeline and config
	pipe := &model.TPipeline{
		Id:         "pipe-rebuild",
		Name:       "rebuild-pipeline",
		CreateTime: time.Now(),
	}
	if _, err := eng.Insert(pipe); err != nil {
		t.Fatalf("insert pipeline: %v", err)
	}

	ymlContent := `stages:
  - name: build
    steps:
      - name: compile
        step: shell
        commands:
          - echo "Building..."
`
	conf := &model.TPipelineConf{
		PipelineId: "pipe-rebuild",
		YmlContent: ymlContent,
	}
	if _, err := eng.Insert(conf); err != nil {
		t.Fatalf("insert pipeline config: %v", err)
	}

	// First run to create initial version
	tpv1, _, err := Run(ctx, "user-1", "pipe-rebuild", "sha1", "push")
	if err != nil {
		t.Fatalf("initial Run failed: %v", err)
	}

	// ReBuild using the first version
	tpv2, build2, err := ReBuild(ctx, "user-1", tpv1)
	if err != nil {
		t.Fatalf("ReBuild failed: %v", err)
	}
	if tpv2 == nil {
		t.Fatal("ReBuild returned nil TPipelineVersion")
	}
	if build2 == nil {
		t.Fatal("ReBuild returned nil Build")
	}

	// Verify new version
	if tpv2.Number != 2 {
		t.Errorf("tpv2.Number = %d, want 2", tpv2.Number)
	}
	if tpv2.Sha != tpv1.Sha {
		t.Errorf("tpv2.Sha = %q, want %q (preserved from original)", tpv2.Sha, tpv1.Sha)
	}
	if tpv2.Events != "rebuild" {
		t.Errorf("tpv2.Events = %q, want %q", tpv2.Events, "rebuild")
	}
}

func TestReBuild_PipelineNotFound(t *testing.T) {
	setupPipelineTestDB(t)
	ctx := context.Background()

	// Create a version referencing a nonexistent pipeline
	tpv := &model.TPipelineVersion{
		Id:         "tpv-1",
		PipelineId: "nonexistent",
		Content:    "stages: []",
	}

	_, _, err := ReBuild(ctx, "user-1", tpv)
	if err == nil {
		t.Fatal("expected error for nonexistent pipeline")
	}
	if !errors.Is(err, ErrPipelineNotFound) {
		t.Errorf("error = %v, want ErrPipelineNotFound", err)
	}
}

func TestReBuild_EmptyContent(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	pipe := &model.TPipeline{
		Id:         "pipe-rebuild-empty",
		Name:       "rebuild-empty",
		CreateTime: time.Now(),
	}
	if _, err := eng.Insert(pipe); err != nil {
		t.Fatalf("insert pipeline: %v", err)
	}

	conf := &model.TPipelineConf{
		PipelineId: "pipe-rebuild-empty",
		YmlContent: `stages: []`,
	}
	if _, err := eng.Insert(conf); err != nil {
		t.Fatalf("insert pipeline config: %v", err)
	}

	// Create version with empty content
	tpv := &model.TPipelineVersion{
		Id:         "tpv-empty",
		PipelineId: "pipe-rebuild-empty",
		Content:    "",
	}

	_, _, err := ReBuild(ctx, "user-1", tpv)
	if err == nil {
		t.Fatal("expected error for empty content")
	}
	if !errors.Is(err, ErrPipelineYmlEmpty) {
		t.Errorf("error = %v, want ErrPipelineYmlEmpty", err)
	}
}

// --- getOrgVars ---

func TestGetOrgVars_WithOrgVars(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	// Create org
	// Use raw SQL to insert org because composite PK with autoincr
	// fails with xorm on SQLite (Aid cannot be auto-populated).
	if _, err := eng.Exec(
		"INSERT INTO t_org (id, aid, name, created, updated) VALUES (?, ?, ?, ?, ?)",
		"org-1", 1, "test-org", time.Now(), time.Now(),
	); err != nil {
		t.Fatalf("insert org: %v", err)
	}

	// Link pipeline to org
	orgPipe := &model.TOrgPipe{
		OrgId:  "org-1",
		PipeId: "pipe-1",
	}
	if _, err := eng.Insert(orgPipe); err != nil {
		t.Fatalf("insert org pipe: %v", err)
	}

	// Create org vars
	vars := []*model.TOrgVar{
		{OrgId: "org-1", Name: "ORG_VAR_1", Value: "value1", Public: 0},
		{OrgId: "org-1", Name: "ORG_VAR_2", Value: "value2", Public: 1},
	}
	for _, v := range vars {
		if _, err := eng.Insert(v); err != nil {
			t.Fatalf("insert org var: %v", err)
		}
	}

	// Test getOrgVars
	result, err := getOrgVars(ctx, "pipe-1")
	if err != nil {
		t.Fatalf("getOrgVars failed: %v", err)
	}
	if len(result) != 2 {
		t.Fatalf("expected 2 org vars, got %d", len(result))
	}

	// Verify vars
	varMap := make(map[string]*model.TOrgVar)
	for _, v := range result {
		varMap[v.Name] = v
	}
	if varMap["ORG_VAR_1"].Value != "value1" {
		t.Errorf("ORG_VAR_1.Value = %q, want %q", varMap["ORG_VAR_1"].Value, "value1")
	}
	if varMap["ORG_VAR_2"].Public != 1 {
		t.Errorf("ORG_VAR_2.Public = %d, want 1", varMap["ORG_VAR_2"].Public)
	}
}

func TestGetOrgVars_NoOrgVars(t *testing.T) {
	setupPipelineTestDB(t)
	ctx := context.Background()

	result, err := getOrgVars(ctx, "nonexistent-pipe")
	if err != nil {
		t.Fatalf("getOrgVars failed: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("expected 0 org vars, got %d", len(result))
	}
}

// --- convertVar ---

func TestConvertVar_WithPipelineAndOrgVars(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	// Create org and link
	// Use raw SQL to insert org because composite PK with autoincr
	// fails with xorm on SQLite (Aid cannot be auto-populated).
	if _, err := eng.Exec(
		"INSERT INTO t_org (id, aid, name, created, updated) VALUES (?, ?, ?, ?, ?)",
		"org-conv", 1, "conv-org", time.Now(), time.Now(),
	); err != nil {
		t.Fatalf("insert org: %v", err)
	}

	orgPipe := &model.TOrgPipe{
		OrgId:  "org-conv",
		PipeId: "pipe-conv",
	}
	if _, err := eng.Insert(orgPipe); err != nil {
		t.Fatalf("insert org pipe: %v", err)
	}

	// Create org var
	orgVar := &model.TOrgVar{
		OrgId:  "org-conv",
		Name:   "ORG_BASE",
		Value:  "https://api.example.com",
		Public: 0,
	}
	if _, err := eng.Insert(orgVar); err != nil {
		t.Fatalf("insert org var: %v", err)
	}

	// Create pipeline var
	pipeVar := &model.TPipelineVar{
		PipelineId: "pipe-conv",
		Name:       "API_KEY",
		Value:      "secret123",
		Public:     1,
	}
	if _, err := eng.Insert(pipeVar); err != nil {
		t.Fatalf("insert pipeline var: %v", err)
	}

	// Test convertVar with additional vars
	additionalVars := map[string]string{
		"EXTRA_VAR": "extra-value",
	}
	result, err := convertVar(ctx, "pipe-conv", additionalVars)
	if err != nil {
		t.Fatalf("convertVar failed: %v", err)
	}

	// Verify all vars are present
	if len(result) != 3 {
		t.Fatalf("expected 3 vars, got %d", len(result))
	}

	if result["ORG_BASE"] == nil || result["ORG_BASE"].Value != "https://api.example.com" {
		t.Errorf("ORG_BASE not found or incorrect")
	}
	if result["API_KEY"] == nil || result["API_KEY"].Value != "secret123" {
		t.Errorf("API_KEY not found or incorrect")
	}
	if result["EXTRA_VAR"] == nil || result["EXTRA_VAR"].Value != "extra-value" {
		t.Errorf("EXTRA_VAR not found or incorrect")
	}
}

func TestConvertVar_VariableSubstitution(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	// Create pipeline var that will be substituted
	pipeVar := &model.TPipelineVar{
		PipelineId: "pipe-sub",
		Name:       "BASE_URL",
		Value:      "https://api.example.com",
		Public:     0,
	}
	if _, err := eng.Insert(pipeVar); err != nil {
		t.Fatalf("insert pipeline var: %v", err)
	}

	// Test convertVar with variable reference
	// RegVar matches ${{ VAR }} format (double braces with optional spaces)
	additionalVars := map[string]string{
		"FULL_URL": "${{ BASE_URL }}/v1/users",
	}
	result, err := convertVar(ctx, "pipe-sub", additionalVars)
	if err != nil {
		t.Fatalf("convertVar failed: %v", err)
	}

	// Verify substitution
	if result["FULL_URL"] == nil {
		t.Fatal("FULL_URL not found in result")
	}
	expected := "https://api.example.com/v1/users"
	if result["FULL_URL"].Value != expected {
		t.Errorf("FULL_URL.Value = %q, want %q", result["FULL_URL"].Value, expected)
	}
}

func TestConvertVar_EmptyVars(t *testing.T) {
	setupPipelineTestDB(t)
	ctx := context.Background()

	result, err := convertVar(ctx, "nonexistent-pipe", nil)
	if err != nil {
		t.Fatalf("convertVar failed: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("expected 0 vars, got %d", len(result))
	}
}

func TestConvertVar_SecretVars(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	// Create secret var
	pipeVar := &model.TPipelineVar{
		PipelineId: "pipe-secret",
		Name:       "SECRET_KEY",
		Value:      "super-secret",
		Public:     1, // Public=1 means Secret=true
	}
	if _, err := eng.Insert(pipeVar); err != nil {
		t.Fatalf("insert pipeline var: %v", err)
	}

	result, err := convertVar(ctx, "pipe-secret", nil)
	if err != nil {
		t.Fatalf("convertVar failed: %v", err)
	}

	if result["SECRET_KEY"] == nil {
		t.Fatal("SECRET_KEY not found in result")
	}
	if !result["SECRET_KEY"].Secret {
		t.Error("SECRET_KEY.Secret = false, want true")
	}
	if result["SECRET_KEY"].Value != "super-secret" {
		t.Errorf("SECRET_KEY.Value = %q, want %q", result["SECRET_KEY"].Value, "super-secret")
	}
}

// --- Integration: Run with variables ---

func TestRun_WithPipelineVariables(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	// Create pipeline
	pipe := &model.TPipeline{
		Id:         "pipe-vars",
		Name:       "vars-pipeline",
		CreateTime: time.Now(),
	}
	if _, err := eng.Insert(pipe); err != nil {
		t.Fatalf("insert pipeline: %v", err)
	}

	// Create pipeline config with variable references
	conf := &model.TPipelineConf{
		PipelineId: "pipe-vars",
		YmlContent: `stages:
  - name: deploy
    steps:
      - name: deploy-step
        step: shell
        commands:
          - echo "Deploying to ${{ DEPLOY_ENV }}"
        env:
          ENV: ${{ DEPLOY_ENV }}
`,
	}
	if _, err := eng.Insert(conf); err != nil {
		t.Fatalf("insert pipeline config: %v", err)
	}

	// Create pipeline variable
	pipeVar := &model.TPipelineVar{
		PipelineId: "pipe-vars",
		Name:       "DEPLOY_ENV",
		Value:      "production",
		Public:     0,
	}
	if _, err := eng.Insert(pipeVar); err != nil {
		t.Fatalf("insert pipeline var: %v", err)
	}

	// Execute Run
	_, build, err := Run(ctx, "user-1", "pipe-vars", "abc123", "push")
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	// Verify environment variables were substituted
	if build.Stages == nil || len(build.Stages) == 0 {
		t.Fatal("build has no stages")
	}
	stage := build.Stages[0]
	if stage.Steps == nil || len(stage.Steps) == 0 {
		t.Fatal("stage has no steps")
	}
	step := stage.Steps[0]

	// Check env substitution
	if step.Env == nil {
		t.Fatal("step.Env is nil")
	}
	if step.Env["ENV"] != "production" {
		t.Errorf("step.Env[ENV] = %q, want %q", step.Env["ENV"], "production")
	}
}

// --- Edge cases ---

func TestRun_MultipleStages(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	pipe := &model.TPipeline{
		Id:         "pipe-multi",
		Name:       "multi-stage",
		CreateTime: time.Now(),
	}
	if _, err := eng.Insert(pipe); err != nil {
		t.Fatalf("insert pipeline: %v", err)
	}

	conf := &model.TPipelineConf{
		PipelineId: "pipe-multi",
		YmlContent: `stages:
  - name: build
    steps:
      - name: compile
        step: shell
        commands:
          - echo "Building"
  - name: test
    steps:
      - name: unit-test
        step: shell
        commands:
          - echo "Testing"
  - name: deploy
    steps:
      - name: deploy-app
        step: shell
        commands:
          - echo "Deploying"
`,
	}
	if _, err := eng.Insert(conf); err != nil {
		t.Fatalf("insert pipeline config: %v", err)
	}

	_, build, err := Run(ctx, "user-1", "pipe-multi", "abc123", "push")
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	if len(build.Stages) != 3 {
		t.Fatalf("expected 3 stages, got %d", len(build.Stages))
	}

	expectedNames := []string{"build", "test", "deploy"}
	for i, stage := range build.Stages {
		if stage.Name != expectedNames[i] {
			t.Errorf("stage[%d].Name = %q, want %q", i, stage.Name, expectedNames[i])
		}
	}
}

func TestRun_StepWithWaits(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	pipe := &model.TPipeline{
		Id:         "pipe-waits",
		Name:       "waits-pipeline",
		CreateTime: time.Now(),
	}
	if _, err := eng.Insert(pipe); err != nil {
		t.Fatalf("insert pipeline: %v", err)
	}

	conf := &model.TPipelineConf{
		PipelineId: "pipe-waits",
		YmlContent: `stages:
  - name: parallel
    steps:
      - name: step-a
        step: shell
        commands:
          - echo "A"
      - name: step-b
        step: shell
        commands:
          - echo "B"
        waits:
          - step-a
`,
	}
	if _, err := eng.Insert(conf); err != nil {
		t.Fatalf("insert pipeline config: %v", err)
	}

	_, build, err := Run(ctx, "user-1", "pipe-waits", "abc123", "push")
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	if len(build.Stages) != 1 {
		t.Fatalf("expected 1 stage, got %d", len(build.Stages))
	}
	if len(build.Stages[0].Steps) != 2 {
		t.Fatalf("expected 2 steps, got %d", len(build.Stages[0].Steps))
	}

	// Find step-b and verify waits
	var stepBId string
	for _, s := range build.Stages[0].Steps {
		if s.Name == "step-b" {
			stepBId = s.Id
			break
		}
	}
	if stepBId == "" {
		t.Fatal("step-b not found in build")
	}

	// Verify waits were parsed
	var dbStep model.TStep
	ok, err := eng.Where("id = ?", stepBId).Get(&dbStep)
	if err != nil {
		t.Fatalf("get step: %v", err)
	}
	if !ok {
		t.Fatal("step not found in db")
	}
	if dbStep.Waits == "" {
		t.Error("step.Waits is empty, expected wait configuration")
	}
}
