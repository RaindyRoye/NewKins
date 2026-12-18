package service

import (
	"context"
	"errors"
	"testing"

	"github.com/gokins/gokins/comm"
	"github.com/gokins/gokins/model"
	_ "github.com/mattn/go-sqlite3"
	"xorm.io/xorm"
)

// setupPipelineTestDB creates an in-memory SQLite database with pipeline-related tables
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
		&model.TBuild{},
		&model.TStage{},
		&model.TStep{},
		&model.TOrg{},
		&model.TOrgPipe{},
		&model.TOrgVar{},
		&model.TUser{},
		&model.TUserOrg{},
	); err != nil {
		t.Fatalf("failed to sync schema: %v", err)
	}
	return eng
}

// TestRun_PipelineNotFound tests Run when pipeline config doesn't exist
func TestRun_PipelineNotFound(t *testing.T) {
	setupPipelineTestDB(t)
	ctx := context.Background()

	_, _, err := Run(ctx, "user1", "nonexistent", "abc123", "push")
	if err == nil {
		t.Error("expected error for nonexistent pipeline")
	}
	if !errors.Is(err, ErrPipelineNotFound) {
		t.Errorf("expected ErrPipelineNotFound, got %v", err)
	}
}

// TestRun_EmptyYmlContent tests Run when pipeline has empty YAML
func TestRun_EmptyYmlContent(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	// Create pipeline conf with empty YAML
	conf := &model.TPipelineConf{
		PipelineId: "pipe1",
		YmlContent: "",
	}
	if _, err := eng.Insert(conf); err != nil {
		t.Fatalf("insert pipeline conf: %v", err)
	}

	_, _, err := Run(ctx, "user1", "pipe1", "abc123", "push")
	if err == nil {
		t.Error("expected error for empty YAML")
	}
	if !errors.Is(err, ErrPipelineYmlEmpty) {
		t.Errorf("expected ErrPipelineYmlEmpty, got %v", err)
	}
}

// TestRun_InvalidYmlContent tests Run when pipeline has invalid YAML
func TestRun_InvalidYmlContent(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	// Create pipeline conf with invalid YAML
	conf := &model.TPipelineConf{
		PipelineId: "pipe1",
		YmlContent: "invalid: yaml: content: [",
	}
	if _, err := eng.Insert(conf); err != nil {
		t.Fatalf("insert pipeline conf: %v", err)
	}

	_, _, err := Run(ctx, "user1", "pipe1", "abc123", "push")
	if err == nil {
		t.Error("expected error for invalid YAML")
	}
	// Should be a parse error
	if errors.Is(err, ErrPipelineNotFound) || errors.Is(err, ErrPipelineYmlEmpty) {
		t.Errorf("unexpected sentinel error: %v", err)
	}
}

// TestRun_ValidPipeline tests Run with a valid simple pipeline
func TestRun_ValidPipeline(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	// Create pipeline
	pipe := &model.TPipeline{
		Id:          "pipe1",
		Uid:         "user1",
		Name:        "test-pipeline",
		DisplayName: "Test Pipeline",
		Deleted:     0,
	}
	if _, err := eng.Insert(pipe); err != nil {
		t.Fatalf("insert pipeline: %v", err)
	}

	// Create pipeline conf with valid YAML
	yaml := `stages:
  - name: build
    steps:
      - name: compile
        step: bash
        commands: go build ./...
      - name: test
        step: bash
        commands: go test ./...`
	conf := &model.TPipelineConf{
		PipelineId: "pipe1",
		YmlContent: yaml,
		Url:        "https://github.com/test/repo",
	}
	if _, err := eng.Insert(conf); err != nil {
		t.Fatalf("insert pipeline conf: %v", err)
	}

	tpv, rb, err := Run(ctx, "user1", "pipe1", "abc123", "push")
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}

	// Verify pipeline version was created
	if tpv == nil {
		t.Fatal("expected pipeline version, got nil")
	}
	if tpv.PipelineId != "pipe1" {
		t.Errorf("expected pipeline id pipe1, got %s", tpv.PipelineId)
	}
	if tpv.Sha != "abc123" {
		t.Errorf("expected sha abc123, got %s", tpv.Sha)
	}
	if tpv.Events != "push" {
		t.Errorf("expected event push, got %s", tpv.Events)
	}

	// Verify runtime build was created
	if rb == nil {
		t.Fatal("expected runtime build, got nil")
	}
	if rb.PipelineId != "pipe1" {
		t.Errorf("expected pipeline id pipe1, got %s", rb.PipelineId)
	}
	if len(rb.Stages) != 1 {
		t.Errorf("expected 1 stage, got %d", len(rb.Stages))
	}
	if rb.Stages[0].Name != "build" {
		t.Errorf("expected stage name build, got %s", rb.Stages[0].Name)
	}
	if len(rb.Stages[0].Steps) != 2 {
		t.Errorf("expected 2 steps, got %d", len(rb.Stages[0].Steps))
	}

	// Verify GOKINSV_GIT_SHA was added
	if v, ok := rb.Vars["GOKINSV_GIT_SHA"]; !ok {
		t.Error("expected GOKINSV_GIT_SHA in vars")
	} else if v.Value != "abc123" {
		t.Errorf("expected GOKINSV_GIT_SHA value abc123, got %s", v.Value)
	}
}

// TestReBuild_PipelineNotFound tests ReBuild when pipeline config doesn't exist
func TestReBuild_PipelineNotFound(t *testing.T) {
	setupPipelineTestDB(t)
	ctx := context.Background()

	tvp := &model.TPipelineVersion{
		Id:         "ver1",
		PipelineId: "nonexistent",
		Content:    "stages:\n  - name: test\n    steps:\n      - name: step1\n        script: echo test",
	}
	_, _, err := ReBuild(ctx, "user1", tvp)
	if err == nil {
		t.Error("expected error for nonexistent pipeline")
	}
	if !errors.Is(err, ErrPipelineNotFound) {
		t.Errorf("expected ErrPipelineNotFound, got %v", err)
	}
}

// TestReBuild_EmptyContent tests ReBuild when version has empty content
func TestReBuild_EmptyContent(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	// Create pipeline conf
	conf := &model.TPipelineConf{
		PipelineId: "pipe1",
		YmlContent: "stages:\n  - name: test\n    steps:\n      - name: step1\n        script: echo test",
	}
	if _, err := eng.Insert(conf); err != nil {
		t.Fatalf("insert pipeline conf: %v", err)
	}

	tvp := &model.TPipelineVersion{
		Id:         "ver1",
		PipelineId: "pipe1",
		Content:    "",
	}
	_, _, err := ReBuild(ctx, "user1", tvp)
	if err == nil {
		t.Error("expected error for empty content")
	}
	if !errors.Is(err, ErrPipelineYmlEmpty) {
		t.Errorf("expected ErrPipelineYmlEmpty, got %v", err)
	}
}

// TestReBuild_ValidRebuild tests ReBuild with valid content
func TestReBuild_ValidRebuild(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	// Create pipeline
	pipe := &model.TPipeline{
		Id:          "pipe1",
		Uid:         "user1",
		Name:        "test-pipeline",
		DisplayName: "Test Pipeline",
		Deleted:     0,
	}
	if _, err := eng.Insert(pipe); err != nil {
		t.Fatalf("insert pipeline: %v", err)
	}

	// Create pipeline conf
	yaml := `stages:
  - name: test
    steps:
      - name: run
        step: bash
        commands: go test ./...`
	conf := &model.TPipelineConf{
		PipelineId: "pipe1",
		YmlContent: yaml,
		Url:        "https://github.com/test/repo",
	}
	if _, err := eng.Insert(conf); err != nil {
		t.Fatalf("insert pipeline conf: %v", err)
	}

	tvp := &model.TPipelineVersion{
		Id:         "ver1",
		PipelineId: "pipe1",
		Content:    yaml,
		Sha:        "def456",
	}
	newTpv, rb, err := ReBuild(ctx, "user1", tvp)
	if err != nil {
		t.Fatalf("ReBuild error: %v", err)
	}

	// Verify new pipeline version was created
	if newTpv == nil {
		t.Fatal("expected new pipeline version, got nil")
	}
	if newTpv.Events != "rebuild" {
		t.Errorf("expected event rebuild, got %s", newTpv.Events)
	}
	if newTpv.Sha != "def456" {
		t.Errorf("expected sha def456, got %s", newTpv.Sha)
	}

	// Verify runtime build was created
	if rb == nil {
		t.Fatal("expected runtime build, got nil")
	}
	if len(rb.Stages) != 1 {
		t.Errorf("expected 1 stage, got %d", len(rb.Stages))
	}
}

// TestGetOrgVars_NoVars tests getOrgVars when no variables exist
func TestGetOrgVars_NoVars(t *testing.T) {
	setupPipelineTestDB(t)
	ctx := context.Background()

	vars, err := getOrgVars(ctx, "pipe1")
	if err != nil {
		t.Fatalf("getOrgVars error: %v", err)
	}
	if len(vars) != 0 {
		t.Errorf("expected 0 vars, got %d", len(vars))
	}
}

// TestGetOrgVars_WithVars tests getOrgVars with organization variables
func TestGetOrgVars_WithVars(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	// Create org
	org := &model.TOrg{
		Id:      "org1",
		Aid:     1,
		Name:    "test-org",
		Deleted: 0,
	}
	if _, err := eng.Insert(org); err != nil {
		t.Fatalf("insert org: %v", err)
	}

	// Create org-pipe association
	orgPipe := &model.TOrgPipe{
		OrgId:  "org1",
		PipeId: "pipe1",
	}
	if _, err := eng.Insert(orgPipe); err != nil {
		t.Fatalf("insert org pipe: %v", err)
	}

	// Create org variable
	orgVar := &model.TOrgVar{
		OrgId:  "org1",
		Name:   "VAR1",
		Value:  "value1",
		Public: 1,
	}
	if _, err := eng.Insert(orgVar); err != nil {
		t.Fatalf("insert org var: %v", err)
	}

	vars, err := getOrgVars(ctx, "pipe1")
	if err != nil {
		t.Fatalf("getOrgVars error: %v", err)
	}
	if len(vars) != 1 {
		t.Errorf("expected 1 var, got %d", len(vars))
	}
	if vars[0].Name != "VAR1" {
		t.Errorf("expected var name VAR1, got %s", vars[0].Name)
	}
	if vars[0].Value != "value1" {
		t.Errorf("expected var value value1, got %s", vars[0].Value)
	}
}

// TestConvertVar_NoVars tests convertVar with no existing variables
func TestConvertVar_NoVars(t *testing.T) {
	setupPipelineTestDB(t)
	ctx := context.Background()

	vm := map[string]string{
		"USER_VAR": "user_value",
	}
	result, err := convertVar(ctx, "pipe1", vm)
	if err != nil {
		t.Fatalf("convertVar error: %v", err)
	}

	// Should only have user var
	if len(result) != 1 {
		t.Errorf("expected 1 var, got %d", len(result))
	}
	if v, ok := result["USER_VAR"]; !ok {
		t.Error("expected USER_VAR in result")
	} else if v.Value != "user_value" {
		t.Errorf("expected value user_value, got %s", v.Value)
	}
}

// TestConvertVar_WithOrgAndPipelineVars tests convertVar with org and pipeline variables
func TestConvertVar_WithOrgAndPipelineVars(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	// Create org
	org := &model.TOrg{
		Id:      "org1",
		Aid:     1,
		Name:    "test-org",
		Deleted: 0,
	}
	if _, err := eng.Insert(org); err != nil {
		t.Fatalf("insert org: %v", err)
	}

	// Create org-pipe association
	orgPipe := &model.TOrgPipe{
		OrgId:  "org1",
		PipeId: "pipe1",
	}
	if _, err := eng.Insert(orgPipe); err != nil {
		t.Fatalf("insert org pipe: %v", err)
	}

	// Create org variable
	orgVar := &model.TOrgVar{
		OrgId:  "org1",
		Name:   "ORG_VAR",
		Value:  "org_value",
		Public: 1,
	}
	if _, err := eng.Insert(orgVar); err != nil {
		t.Fatalf("insert org var: %v", err)
	}

	// Create pipeline variable
	pipeVar := &model.TPipelineVar{
		PipelineId: "pipe1",
		Name:       "PIPE_VAR",
		Value:      "pipe_value",
		Public:     0,
	}
	if _, err := eng.Insert(pipeVar); err != nil {
		t.Fatalf("insert pipeline var: %v", err)
	}

	vm := map[string]string{
		"USER_VAR": "user_value",
	}
	result, err := convertVar(ctx, "pipe1", vm)
	if err != nil {
		t.Fatalf("convertVar error: %v", err)
	}

	// Check org var
	if v, ok := result["ORG_VAR"]; !ok {
		t.Error("expected ORG_VAR in result")
	} else if v.Value != "org_value" {
		t.Errorf("expected ORG_VAR value org_value, got %s", v.Value)
	}

	// Check pipeline var
	if v, ok := result["PIPE_VAR"]; !ok {
		t.Error("expected PIPE_VAR in result")
	} else if v.Value != "pipe_value" {
		t.Errorf("expected PIPE_VAR value pipe_value, got %s", v.Value)
	}

	// Check user var
	if v, ok := result["USER_VAR"]; !ok {
		t.Error("expected USER_VAR in result")
	} else if v.Value != "user_value" {
		t.Errorf("expected USER_VAR value user_value, got %s", v.Value)
	}
}

// TestConvertVar_WithVariableReplacement tests variable replacement
func TestConvertVar_WithVariableReplacement(t *testing.T) {
	eng := setupPipelineTestDB(t)
	ctx := context.Background()

	// Create org
	org := &model.TOrg{
		Id:      "org1",
		Aid:     1,
		Name:    "test-org",
		Deleted: 0,
	}
	if _, err := eng.Insert(org); err != nil {
		t.Fatalf("insert org: %v", err)
	}

	// Create org-pipe association
	orgPipe := &model.TOrgPipe{
		OrgId:  "org1",
		PipeId: "pipe1",
	}
	if _, err := eng.Insert(orgPipe); err != nil {
		t.Fatalf("insert org pipe: %v", err)
	}

	// Create org variable
	orgVar := &model.TOrgVar{
		OrgId:  "org1",
		Name:   "BASE_URL",
		Value:  "https://example.com",
		Public: 1,
	}
	if _, err := eng.Insert(orgVar); err != nil {
		t.Fatalf("insert org var: %v", err)
	}

	vm := map[string]string{
		"API_URL": "${{BASE_URL}}/api",
	}
	result, err := convertVar(ctx, "pipe1", vm)
	if err != nil {
		t.Fatalf("convertVar error: %v", err)
	}

	// Check that variable was replaced
	if v, ok := result["API_URL"]; !ok {
		t.Error("expected API_URL in result")
	} else if v.Value != "https://example.com/api" {
		t.Errorf("expected replaced value https://example.com/api, got %s", v.Value)
	}
}

// TestRun_WithContextCancellation tests Run with canceled context
func TestRun_WithContextCancellation(t *testing.T) {
	setupPipelineTestDB(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	_, _, err := Run(ctx, "user1", "pipe1", "abc123", "push")
	if err == nil {
		t.Error("expected error for canceled context")
	}
}

// TestReBuild_WithContextCancellation tests ReBuild with canceled context
func TestReBuild_WithContextCancellation(t *testing.T) {
	setupPipelineTestDB(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	tvp := &model.TPipelineVersion{
		Id:         "ver1",
		PipelineId: "pipe1",
		Content:    "stages:\n  - name: test\n    steps:\n      - name: step1\n        script: echo test",
	}
	_, _, err := ReBuild(ctx, "user1", tvp)
	if err == nil {
		t.Error("expected error for canceled context")
	}
}
