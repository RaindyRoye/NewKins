package migrates

import (
	"path/filepath"
	"testing"

	"github.com/gokins/gokins/comm"
)

func TestInitSqliteMigrate_Success(t *testing.T) {
	// Create a temporary work directory
	tmpDir := t.TempDir()
	originalWorkPath := comm.WorkPath
	comm.WorkPath = tmpDir
	defer func() { comm.WorkPath = originalWorkPath }()

	// Run SQLite migration
	rtul, err := InitSqliteMigrate()
	if err != nil {
		t.Fatalf("InitSqliteMigrate failed: %v", err)
	}

	// Verify the database file was created
	expectedPath := filepath.Join(tmpDir, "db.dat")
	if rtul != expectedPath {
		t.Errorf("expected database path %q, got %q", expectedPath, rtul)
	}
}

func TestInitSqliteMigrate_MigrationFiles(t *testing.T) {
	// Verify that SQLite migration files are available
	names := comm.AssetNames()
	var sqliteFiles []string
	for _, name := range names {
		if len(name) >= 7 && name[:7] == "sqlite/" {
			sqliteFiles = append(sqliteFiles, name)
		}
	}

	if len(sqliteFiles) == 0 {
		t.Error("no SQLite migration files found in embedded assets")
	}

	// Verify we have at least one up migration
	hasUp := false
	for _, f := range sqliteFiles {
		if len(f) > 7 && f[len(f)-4:] == ".sql" {
			hasUp = true
			break
		}
	}
	if !hasUp {
		t.Error("no .sql migration files found for SQLite")
	}
}

func TestInitSqliteMigrate_Idempotent(t *testing.T) {
	// Test that running migrations twice doesn't cause errors
	tmpDir := t.TempDir()
	originalWorkPath := comm.WorkPath
	comm.WorkPath = tmpDir
	defer func() { comm.WorkPath = originalWorkPath }()

	// First run
	_, err := InitSqliteMigrate()
	if err != nil {
		t.Fatalf("first InitSqliteMigrate failed: %v", err)
	}

	// Second run (should be idempotent)
	_, err = InitSqliteMigrate()
	if err != nil {
		t.Fatalf("second InitSqliteMigrate failed (should be idempotent): %v", err)
	}
}
