package route

import (
	"context"
	"testing"

	"github.com/gokins/gokins/bean"
	"github.com/gokins/gokins/comm"
	"github.com/gokins/gokins/model"
	"github.com/gokins/gokins/service"
	_ "github.com/mattn/go-sqlite3"
	"xorm.io/xorm"
)

// TestSoftDeletePipeline_TransactionRollback verifies that if the second
// update fails, the first update is rolled back (atomicity).
func TestSoftDeletePipeline_TransactionRollback(t *testing.T) {
	// Setup test DB
	db, err := xorm.NewEngine("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("create sqlite engine: %v", err)
	}
	defer db.Close()

	// Create only t_pipeline table (intentionally omit t_pipeline_version to cause failure)
	_, err = db.Exec(`CREATE TABLE t_pipeline (
		id VARCHAR(64) PRIMARY KEY,
		uid VARCHAR(64),
		name VARCHAR(255),
		display_name VARCHAR(255),
		pipeline_type VARCHAR(255),
		deleted INT DEFAULT 0,
		deleted_time DATETIME,
		create_time DATETIME
	)`)
	if err != nil {
		t.Fatalf("create t_pipeline table: %v", err)
	}

	origDb := comm.Db
	comm.Db = db
	defer func() { comm.Db = origDb }()

	// Insert a pipeline
	pipe := &model.TPipeline{
		Id:   "test-pipe-1",
		Name: "test-pipeline",
	}
	_, err = db.InsertOne(pipe)
	if err != nil {
		t.Fatalf("insert pipeline: %v", err)
	}

	// Attempt to delete (should fail because t_pipeline_version doesn't exist)
	ctx := context.Background()
	err = softDeletePipeline(ctx, "test-pipe-1")
	if err == nil {
		t.Fatal("expected error when t_pipeline_version table is missing, got nil")
	}

	// Verify the pipeline was NOT deleted (rollback worked)
	check := &model.TPipeline{}
	ok, err := db.Where("id = ?", "test-pipe-1").Get(check)
	if err != nil {
		t.Fatalf("query pipeline after failed delete: %v", err)
	}
	if !ok {
		t.Fatal("pipeline should still exist after rollback, but not found")
	}
	if check.Deleted == 1 {
		t.Error("pipeline.Deleted should be 0 after rollback, got 1")
	}
}

// TestCreatePipelineTx_TransactionRollback verifies that if any insert fails,
// all previous inserts are rolled back.
func TestCreatePipelineTx_TransactionRollback(t *testing.T) {
	// Setup test DB
	db, err := xorm.NewEngine("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("create sqlite engine: %v", err)
	}
	defer db.Close()

	// Create only t_pipeline and t_pipeline_conf (omit t_pipeline_var to cause failure)
	_, err = db.Exec(`CREATE TABLE t_pipeline (
		id VARCHAR(64) PRIMARY KEY,
		uid VARCHAR(64),
		name VARCHAR(255),
		display_name VARCHAR(255),
		pipeline_type VARCHAR(255),
		deleted INT DEFAULT 0,
		deleted_time DATETIME,
		create_time DATETIME
	)`)
	if err != nil {
		t.Fatalf("create t_pipeline table: %v", err)
	}

	_, err = db.Exec(`CREATE TABLE t_pipeline_conf (
		aid INTEGER PRIMARY KEY AUTOINCREMENT,
		pipeline_id VARCHAR(64),
		yml_content TEXT,
		url VARCHAR(500),
		username VARCHAR(255),
		access_token VARCHAR(500)
	)`)
	if err != nil {
		t.Fatalf("create t_pipeline_conf table: %v", err)
	}

	origDb := comm.Db
	comm.Db = db
	defer func() { comm.Db = origDb }()

	// Prepare input with vars (will fail because t_pipeline_var table is missing)
	npipe := &bean.NewPipeline{
		Name:        "test-pipeline",
		DisplayName: "Test Pipeline",
		Content:     "version: 1\nstages:\n  - name: build\n",
		Vars: []*bean.NewPipelineVar{
			{Name: "VAR1", Value: "value1"},
		},
	}

	user := &model.TUser{Id: "user-1", Name: "testuser"}
	perm := &service.OrgPerm{} // nil org

	ctx := context.Background()
	err = createPipelineTx(ctx, user, npipe, perm)
	if err == nil {
		t.Fatal("expected error when t_pipeline_var table is missing, got nil")
	}

	// Verify pipeline was NOT inserted (rollback worked)
	check := &model.TPipeline{}
	ok, err := db.Where("name = ?", "test-pipeline").Get(check)
	if err != nil {
		t.Fatalf("query pipeline after failed create: %v", err)
	}
	if ok {
		t.Error("pipeline should not exist after rollback, but found")
	}

	// Verify conf was NOT inserted either
	conf := &model.TPipelineConf{}
	ok, err = db.Where("pipeline_id LIKE ?", "%").Get(conf)
	if err != nil {
		t.Fatalf("query pipeline_conf after failed create: %v", err)
	}
	if ok {
		t.Error("pipeline_conf should not exist after rollback, but found")
	}
}

// TestSoftDeletePipeline_Success verifies the happy path where both updates succeed.
func TestSoftDeletePipeline_Success(t *testing.T) {
	db, err := xorm.NewEngine("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("create sqlite engine: %v", err)
	}
	defer db.Close()

	// Create both tables
	_, err = db.Exec(`CREATE TABLE t_pipeline (
		id VARCHAR(64) PRIMARY KEY,
		uid VARCHAR(64),
		name VARCHAR(255),
		display_name VARCHAR(255),
		pipeline_type VARCHAR(255),
		deleted INT DEFAULT 0,
		deleted_time DATETIME,
		create_time DATETIME
	)`)
	if err != nil {
		t.Fatalf("create t_pipeline table: %v", err)
	}

	_, err = db.Exec(`CREATE TABLE t_pipeline_version (
		id VARCHAR(64) PRIMARY KEY,
		uid VARCHAR(64),
		number BIGINT,
		events VARCHAR(100),
		sha VARCHAR(255),
		pipeline_name VARCHAR(255),
		pipeline_display_name VARCHAR(255),
		pipeline_id VARCHAR(64),
		version VARCHAR(255),
		content TEXT,
		created DATETIME,
		deleted INT DEFAULT 0,
		pr_number BIGINT,
		repo_clone_url VARCHAR(255)
	)`)
	if err != nil {
		t.Fatalf("create t_pipeline_version table: %v", err)
	}

	origDb := comm.Db
	comm.Db = db
	defer func() { comm.Db = origDb }()

	// Insert pipeline and version
	pipe := &model.TPipeline{Id: "pipe-success", Name: "success-pipe"}
	_, err = db.InsertOne(pipe)
	if err != nil {
		t.Fatalf("insert pipeline: %v", err)
	}

	ver := &model.TPipelineVersion{Id: "ver-1", PipelineId: "pipe-success"}
	_, err = db.InsertOne(ver)
	if err != nil {
		t.Fatalf("insert pipeline version: %v", err)
	}

	// Delete should succeed
	ctx := context.Background()
	err = softDeletePipeline(ctx, "pipe-success")
	if err != nil {
		t.Fatalf("softDeletePipeline: %v", err)
	}

	// Verify both are marked deleted
	check := &model.TPipeline{}
	ok, err := db.Where("id = ?", "pipe-success").Get(check)
	if err != nil {
		t.Fatalf("query pipeline: %v", err)
	}
	if !ok || check.Deleted != 1 {
		t.Errorf("pipeline.Deleted = %d, want 1", check.Deleted)
	}

	checkVer := &model.TPipelineVersion{}
	ok, err = db.Where("pipeline_id = ?", "pipe-success").Get(checkVer)
	if err != nil {
		t.Fatalf("query pipeline version: %v", err)
	}
	if !ok || checkVer.Deleted != 1 {
		t.Errorf("pipelineVersion.Deleted = %d, want 1", checkVer.Deleted)
	}
}
