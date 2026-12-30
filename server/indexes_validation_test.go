package server

import (
	"errors"
	"strings"
	"testing"

	"github.com/gokins/gokins/comm"
	_ "github.com/mattn/go-sqlite3"
	"xorm.io/xorm"
)

func TestIsValidSQLIdentifier(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		// Valid identifiers
		{"t_build", true},
		{"idx_build_pipeline_id", true},
		{"pipeline_id", true},
		{"org_id", true},
		{"my_table", true},
		{"_private", true},
		{"a", true},
		{"A123", true},
		{"idx_build_status", true},
		{"schema.table", true},

		// Invalid identifiers
		{"", false},
		{"123start", false},            // starts with number
		{"table;DROP", false},          // SQL injection attempt
		{"table'OR'1'='1", false},      // SQL injection attempt
		{"table--comment", false},      // SQL comment
		{"table /* comment */", false}, // SQL comment
		{"table name", false},          // space
		{"table\nname", false},         // newline
		{"table\tname", false},         // tab
		{"`table`", false},             // backticks
		{"\"table\"", false},           // double quotes
		{"'table'", false},             // single quotes
		{"table.name;--", false},       // injection
		{"table.name, evil", false},    // comma (composite should be split first)
		{"DROP TABLE users", false},    // SQL command
		{"SELECT * FROM", false},       // SQL command
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := isValidSQLIdentifier(tt.input)
			if got != tt.want {
				t.Errorf("isValidSQLIdentifier(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestIsValidSQLIdentifier_MaxLength(t *testing.T) {
	// 128 chars should be valid
	longValid := strings.Repeat("a", 128)
	if !isValidSQLIdentifier(longValid) {
		t.Errorf("128-char identifier should be valid")
	}

	// 129 chars should be invalid
	tooLong := strings.Repeat("a", 129)
	if isValidSQLIdentifier(tooLong) {
		t.Errorf("129-char identifier should be invalid")
	}
}

func TestCreateIndexIfNotExists_InvalidTable(t *testing.T) {
	origDb := comm.Db
	origIsMySQL := comm.IsMySQL

	db, err := xorm.NewEngine("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer func() {
		_ = db.Close()
		comm.Db = origDb
		comm.IsMySQL = origIsMySQL
	}()

	comm.Db = db
	comm.IsMySQL = false

	err = createIndexIfNotExists("invalid;table", "idx_test", "col1")
	if err == nil {
		t.Fatal("expected error for invalid table name, got nil")
	}
	if !errors.Is(err, ErrInvalidIdentifier) {
		t.Errorf("expected ErrInvalidIdentifier, got: %v", err)
	}
}

func TestCreateIndexIfNotExists_InvalidIndexName(t *testing.T) {
	origDb := comm.Db
	origIsMySQL := comm.IsMySQL

	db, err := xorm.NewEngine("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer func() {
		_ = db.Close()
		comm.Db = origDb
		comm.IsMySQL = origIsMySQL
	}()

	comm.Db = db
	comm.IsMySQL = false

	err = createIndexIfNotExists("t_test", "idx';DROP TABLE t_test;--", "col1")
	if err == nil {
		t.Fatal("expected error for invalid index name, got nil")
	}
	if !errors.Is(err, ErrInvalidIdentifier) {
		t.Errorf("expected ErrInvalidIdentifier, got: %v", err)
	}
}

func TestCreateIndexIfNotExists_InvalidColumn(t *testing.T) {
	origDb := comm.Db
	origIsMySQL := comm.IsMySQL

	db, err := xorm.NewEngine("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer func() {
		_ = db.Close()
		comm.Db = origDb
		comm.IsMySQL = origIsMySQL
	}()

	comm.Db = db
	comm.IsMySQL = false

	err = createIndexIfNotExists("t_test", "idx_test", "col1;DROP TABLE t_test")
	if err == nil {
		t.Fatal("expected error for invalid column name, got nil")
	}
	if !errors.Is(err, ErrInvalidIdentifier) {
		t.Errorf("expected ErrInvalidIdentifier, got: %v", err)
	}
}

func TestCreateIndexIfNotExists_CompositeColumnValidation(t *testing.T) {
	origDb := comm.Db
	origIsMySQL := comm.IsMySQL

	db, err := xorm.NewEngine("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer func() {
		_ = db.Close()
		comm.Db = origDb
		comm.IsMySQL = origIsMySQL
	}()

	comm.Db = db
	comm.IsMySQL = false

	// Create a test table
	_, err = db.Exec(`CREATE TABLE t_test (id VARCHAR(64) PRIMARY KEY, col1 VARCHAR(64), col2 VARCHAR(64))`)
	if err != nil {
		t.Fatalf("create table: %v", err)
	}

	// Valid composite index should succeed
	err = createIndexIfNotExists("t_test", "idx_composite", "col1, col2")
	if err != nil {
		t.Fatalf("valid composite index failed: %v", err)
	}

	// Invalid composite (one bad column) should fail
	err = createIndexIfNotExists("t_test", "idx_bad", "col1, evil;col")
	if err == nil {
		t.Fatal("expected error for composite index with invalid column, got nil")
	}
	if !errors.Is(err, ErrInvalidIdentifier) {
		t.Errorf("expected ErrInvalidIdentifier, got: %v", err)
	}
}

func TestEnsureIndexes_AllValidIdentifiers(t *testing.T) {
	// This test verifies that all hardcoded index definitions in ensureIndexes
	// use valid SQL identifiers, catching typos or accidental injection risks.
	origDb := comm.Db
	origIsMySQL := comm.IsMySQL

	db, err := xorm.NewEngine("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer func() {
		_ = db.Close()
		comm.Db = origDb
		comm.IsMySQL = origIsMySQL
	}()

	comm.Db = db
	comm.IsMySQL = false

	// Create all required tables
	tables := []string{
		`CREATE TABLE t_build (id VARCHAR(64) PRIMARY KEY, pipeline_id VARCHAR(64), pipeline_version_id VARCHAR(64), status VARCHAR(50))`,
		`CREATE TABLE t_stage (id VARCHAR(64) PRIMARY KEY, build_id VARCHAR(64))`,
		`CREATE TABLE t_step (id VARCHAR(64) PRIMARY KEY, build_id VARCHAR(64), stage_id VARCHAR(64))`,
		`CREATE TABLE t_cmd_line (id VARCHAR(64) PRIMARY KEY, build_id VARCHAR(64), step_id VARCHAR(64))`,
		`CREATE TABLE t_pipeline (id VARCHAR(64) PRIMARY KEY, uid VARCHAR(64), deleted INT)`,
		`CREATE TABLE t_pipeline_conf (id VARCHAR(64) PRIMARY KEY, pipeline_id VARCHAR(64))`,
		`CREATE TABLE t_pipeline_version (id VARCHAR(64) PRIMARY KEY, pipeline_id VARCHAR(64))`,
		`CREATE TABLE t_pipeline_var (id VARCHAR(64) PRIMARY KEY, pipeline_id VARCHAR(64))`,
		`CREATE TABLE t_user (id VARCHAR(64) PRIMARY KEY, name VARCHAR(64))`,
		`CREATE TABLE t_param (id VARCHAR(64) PRIMARY KEY, name VARCHAR(64))`,
		`CREATE TABLE t_trigger (id VARCHAR(64) PRIMARY KEY, enabled INT, types VARCHAR(64))`,
		`CREATE TABLE t_artifactory (id VARCHAR(64) PRIMARY KEY, identifier VARCHAR(64))`,
		`CREATE TABLE t_org_pipe (id BIGINT PRIMARY KEY, org_id VARCHAR(64), pipe_id VARCHAR(64))`,
		`CREATE TABLE t_artifact_version (id VARCHAR(64) PRIMARY KEY, package_id VARCHAR(64))`,
		`CREATE TABLE t_artifact_package (id VARCHAR(64) PRIMARY KEY, repo_id VARCHAR(64), deleted INT)`,
	}
	for _, sql := range tables {
		if _, err := db.Exec(sql); err != nil {
			t.Fatalf("create table: %v", err)
		}
	}

	// ensureIndexes should complete without errors (all identifiers are valid)
	ensureIndexes()

	// Verify some indexes were created
	var count int
	_, err = db.SQL("SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND name='idx_build_pipeline_id'").Get(&count)
	if err != nil {
		t.Fatalf("query index: %v", err)
	}
	if count != 1 {
		t.Errorf("expected index idx_build_pipeline_id to exist")
	}
}
