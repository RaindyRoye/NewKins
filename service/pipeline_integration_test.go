package service

import (
	"context"
	"testing"
	"time"

	"github.com/gokins/gokins/comm"
	"github.com/gokins/gokins/model"
	_ "github.com/mattn/go-sqlite3"
	"xorm.io/xorm"
)

// setupPipelineTestDB creates an in-memory SQLite database with all tables
// needed by the Run, ReBuild, getOrgVars, and convertVar functions.
func setupPipelineTestDB(t *testing.T) *xorm.Engine {
	t.Helper()
	eng, err := xorm.NewEngine("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("create test engine: %v", err)
	}
	comm.Db = eng
	t.Cleanup(func() {
		_ = eng.Close()
		comm.Db = nil
	})

	tables := []interface{}{
		&model.TPipeline{},
		&model.TPipelineConf{},
		&model.TPipelineVersion{},
		&model.TPipelineVar{},
		&model.TBuild{},
		&model.TStage{},
		&model.TStep{},
		&model.TOrgPipe{},
		&model.TOrgVar{},
	}
	for _, table := range tables {
		if err := eng.Sync2(table); err != nil {
			t.Fatalf("sync table: %v", err)
		}
	}
	return eng
}

// minimalPipelineYML returns a valid pipeline YAML string with one stage and one step.
func minimalPipelineYML() string {
	return `stages:
  - stage: build
    name: build
    steps:
      - step: shell
        name: test
        commands: echo hello
`
}

func TestGetOrgVars_Empty(t *testing.T) {
	setupPipelineTestDB(t)
	ctx := context.Background()

	// No org vars for this pipeline
	vars, err := getOrgVars(ctx, "pipe-1")
	if err != nil {
		t.Fatalf("getOrgVars error: %v", err)
	}
	if len(vars) != 0 {
		t.Fatalf("expected 0 org vars, got %d", len(vars))
	}
}

func TestGetOrgVars_WithVars(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	// Create org-pipe association
	orgPipe := &model.TOrgPipe{
		OrgId:   "org-1",
		PipeId:  "pipe-1",
		Created: time.Now(),
		Public:  1,
	}
	if _, err := eng.InsertOne(orgPipe); err != nil {
		t.Fatalf("insert org pipe: %v", err)
	}

	// Create org vars
	orgVar := &model.TOrgVar{
		OrgId:  "org-1",
		Name:   "ORG_TOKEN",
		Value:  "secret123",
		Public: 0,
	}
	if _, err := eng.InsertOne(orgVar); err != nil {
		t.Fatalf("insert org var: %v", err)
	}

	vars, err := getOrgVars(ctx, "pipe-1")
	if err != nil {
		t.Fatalf("getOrgVars error: %v", err)
	}
	if len(vars) != 1 {
		t.Fatalf("expected 1 org var, got %d", len(vars))
	}
	if vars[0].Name != "ORG_TOKEN" {
		t.Errorf("expected org var name 'ORG_TOKEN', got %q", vars[0].Name)
	}
}

func TestConvertVar_EmptyVars(t *testing.T) {
	setupPipelineTestDB(t)
	ctx := context.Background()

	result, err := convertVar(ctx, "pipe-1", nil)
	if err != nil {
		t.Fatalf("convertVar error: %v", err)
	}
	if len(result) != 0 {
		t.Fatalf("expected empty result, got %d", len(result))
	}
}

func TestConvertVar_WithPipelineVars(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	// Create pipeline var
	pv := &model.TPipelineVar{
		PipelineId: "pipe-1",
		Name:       "APP_ENV",
		Value:      "production",
		Public:     1,
	}
	if _, err := eng.InsertOne(pv); err != nil {
		t.Fatalf("insert pipeline var: %v", err)
	}

	result, err := convertVar(ctx, "pipe-1", nil)
	if err != nil {
		t.Fatalf("convertVar error: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("expected 1 var, got %d", len(result))
	}
	v, ok := result["APP_ENV"]
	if !ok {
		t.Fatal("expected APP_ENV in result")
	}
	if v.Value != "production" {
		t.Errorf("expected value 'production', got %q", v.Value)
	}
	if !v.Secret {
		t.Error("expected Secret=true when Public=1")
	}
}

func TestConvertVar_WithCustomVars(t *testing.T) {
	setupPipelineTestDB(t)
	ctx := context.Background()

	customVars := map[string]string{
		"CUSTOM_VAR": "custom_value",
	}

	result, err := convertVar(ctx, "pipe-1", customVars)
	if err != nil {
		t.Fatalf("convertVar error: %v", err)
	}
	v, ok := result["CUSTOM_VAR"]
	if !ok {
		t.Fatal("expected CUSTOM_VAR in result")
	}
	if v.Value != "custom_value" {
		t.Errorf("expected 'custom_value', got %q", v.Value)
	}
}

func TestConvertVar_MergesOrgAndPipelineVars(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	// Create org-pipe association
	orgPipe := &model.TOrgPipe{
		OrgId:   "org-1",
		PipeId:  "pipe-1",
		Created: time.Now(),
		Public:  1,
	}
	if _, err := eng.InsertOne(orgPipe); err != nil {
		t.Fatalf("insert org pipe: %v", err)
	}

	// Create org var
	orgVar := &model.TOrgVar{
		OrgId:  "org-1",
		Name:   "ORG_VAR",
		Value:  "org_value",
		Public: 0,
	}
	if _, err := eng.InsertOne(orgVar); err != nil {
		t.Fatalf("insert org var: %v", err)
	}

	// Create pipeline var (should override org var with same name)
	pv := &model.TPipelineVar{
		PipelineId: "pipe-1",
		Name:       "ORG_VAR",
		Value:      "pipeline_value",
		Public:     1,
	}
	if _, err := eng.InsertOne(pv); err != nil {
		t.Fatalf("insert pipeline var: %v", err)
	}

	result, err := convertVar(ctx, "pipe-1", nil)
	if err != nil {
		t.Fatalf("convertVar error: %v", err)
	}
	v, ok := result["ORG_VAR"]
	if !ok {
		t.Fatal("expected ORG_VAR in result")
	}
	// Pipeline var should override org var
	if v.Value != "pipeline_value" {
		t.Errorf("expected 'pipeline_value', got %q", v.Value)
	}
}

func TestRun_PipelineNotFound(t *testing.T) {
	setupPipelineTestDB(t)
	ctx := context.Background()

	_, _, err := Run(ctx, "user-1", "nonexistent-pipe", "abc123", "push")
	if err == nil {
		t.Fatal("expected error for nonexistent pipeline")
	}
}

func TestRun_PipelineNoConfig(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	// Create pipeline without config
	pipe := &model.TPipeline{
		Id:          "pipe-1",
		Uid:         "user-1",
		Name:        "test-pipe",
		DisplayName: "Test Pipe",
	}
	if _, err := eng.InsertOne(pipe); err != nil {
		t.Fatalf("insert pipeline: %v", err)
	}

	_, _, err := Run(ctx, "user-1", "pipe-1", "abc123", "push")
	if err == nil {
		t.Fatal("expected error for pipeline without config")
	}
}

func TestRun_PipelineEmptyYML(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	// Create pipeline with empty YAML
	pipe := &model.TPipeline{
		Id:          "pipe-1",
		Uid:         "user-1",
		Name:        "test-pipe",
		DisplayName: "Test Pipe",
	}
	if _, err := eng.InsertOne(pipe); err != nil {
		t.Fatalf("insert pipeline: %v", err)
	}

	conf := &model.TPipelineConf{
		PipelineId: "pipe-1",
		YmlContent: "",
	}
	if _, err := eng.InsertOne(conf); err != nil {
		t.Fatalf("insert config: %v", err)
	}

	_, _, err := Run(ctx, "user-1", "pipe-1", "abc123", "push")
	if err == nil {
		t.Fatal("expected error for empty YAML")
	}
}

func TestRun_InvalidYML(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	pipe := &model.TPipeline{
		Id:          "pipe-1",
		Uid:         "user-1",
		Name:        "test-pipe",
		DisplayName: "Test Pipe",
	}
	if _, err := eng.InsertOne(pipe); err != nil {
		t.Fatalf("insert pipeline: %v", err)
	}

	conf := &model.TPipelineConf{
		PipelineId: "pipe-1",
		YmlContent: "invalid: yaml: content: [",
	}
	if _, err := eng.InsertOne(conf); err != nil {
		t.Fatalf("insert config: %v", err)
	}

	_, _, err := Run(ctx, "user-1", "pipe-1", "abc123", "push")
	if err == nil {
		t.Fatal("expected error for invalid YAML")
	}
}

func TestRun_ValidPipeline(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	pipe := &model.TPipeline{
		Id:          "pipe-1",
		Uid:         "user-1",
		Name:        "test-pipe",
		DisplayName: "Test Pipe",
	}
	if _, err := eng.InsertOne(pipe); err != nil {
		t.Fatalf("insert pipeline: %v", err)
	}

	conf := &model.TPipelineConf{
		PipelineId:  "pipe-1",
		Url:         "https://github.com/test/repo",
		AccessToken: "token123",
		Username:    "testuser",
		YmlContent:  minimalPipelineYML(),
	}
	if _, err := eng.InsertOne(conf); err != nil {
		t.Fatalf("insert config: %v", err)
	}

	tpv, rb, err := Run(ctx, "user-1", "pipe-1", "abc123", "push")
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	if tpv == nil {
		t.Fatal("expected TPipelineVersion, got nil")
	}
	if rb == nil {
		t.Fatal("expected Build, got nil")
	}

	// Verify pipeline version was created
	if tpv.PipelineId != "pipe-1" {
		t.Errorf("expected pipeline_id 'pipe-1', got %q", tpv.PipelineId)
	}
	if tpv.Sha != "abc123" {
		t.Errorf("expected sha 'abc123', got %q", tpv.Sha)
	}
	if tpv.Events != "push" {
		t.Errorf("expected event 'push', got %q", tpv.Events)
	}

	// Verify build was created
	if rb.PipelineId != "pipe-1" {
		t.Errorf("expected build pipeline_id 'pipe-1', got %q", rb.PipelineId)
	}
	if rb.Repo.CloneURL != "https://github.com/test/repo" {
		t.Errorf("expected clone URL, got %q", rb.Repo.CloneURL)
	}

	// Verify stages were created
	if len(rb.Stages) != 1 {
		t.Fatalf("expected 1 stage, got %d", len(rb.Stages))
	}
	if rb.Stages[0].Stage != "build" {
		t.Errorf("expected stage 'build', got %q", rb.Stages[0].Stage)
	}
}

func TestReBuild_PipelineNotFound(t *testing.T) {
	setupPipelineTestDB(t)
	ctx := context.Background()

	tvp := &model.TPipelineVersion{
		PipelineId: "nonexistent-pipe",
		Content:    minimalPipelineYML(),
	}

	_, _, err := ReBuild(ctx, "user-1", tvp)
	if err == nil {
		t.Fatal("expected error for nonexistent pipeline")
	}
}

func TestReBuild_EmptyContent(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	pipe := &model.TPipeline{
		Id:          "pipe-1",
		Uid:         "user-1",
		Name:        "test-pipe",
		DisplayName: "Test Pipe",
	}
	if _, err := eng.InsertOne(pipe); err != nil {
		t.Fatalf("insert pipeline: %v", err)
	}

	conf := &model.TPipelineConf{
		PipelineId: "pipe-1",
		YmlContent: minimalPipelineYML(),
	}
	if _, err := eng.InsertOne(conf); err != nil {
		t.Fatalf("insert config: %v", err)
	}

	tvp := &model.TPipelineVersion{
		PipelineId: "pipe-1",
		Content:    "",
	}

	_, _, err := ReBuild(ctx, "user-1", tvp)
	if err == nil {
		t.Fatal("expected error for empty content")
	}
}

func TestReBuild_ValidRebuild(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	pipe := &model.TPipeline{
		Id:          "pipe-1",
		Uid:         "user-1",
		Name:        "test-pipe",
		DisplayName: "Test Pipe",
	}
	if _, err := eng.InsertOne(pipe); err != nil {
		t.Fatalf("insert pipeline: %v", err)
	}

	conf := &model.TPipelineConf{
		PipelineId:  "pipe-1",
		Url:         "https://github.com/test/repo",
		AccessToken: "token123",
		Username:    "testuser",
		YmlContent:  minimalPipelineYML(),
	}
	if _, err := eng.InsertOne(conf); err != nil {
		t.Fatalf("insert config: %v", err)
	}

	// First run to establish baseline
	_, _, err := Run(ctx, "user-1", "pipe-1", "abc123", "push")
	if err != nil {
		t.Fatalf("initial Run error: %v", err)
	}

	// Rebuild with new content
	tvp := &model.TPipelineVersion{
		PipelineId: "pipe-1",
		Sha:        "def456",
		Content:    minimalPipelineYML(),
	}

	newTpv, rb, err := ReBuild(ctx, "user-1", tvp)
	if err != nil {
		t.Fatalf("ReBuild error: %v", err)
	}
	if newTpv == nil {
		t.Fatal("expected TPipelineVersion, got nil")
	}
	if rb == nil {
		t.Fatal("expected Build, got nil")
	}

	// Verify rebuild used the new SHA
	if newTpv.Sha != "def456" {
		t.Errorf("expected sha 'def456', got %q", newTpv.Sha)
	}
	if newTpv.Events != "rebuild" {
		t.Errorf("expected event 'rebuild', got %q", newTpv.Events)
	}
}
