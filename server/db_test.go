package server

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gokins/gokins/comm"
)

func TestInitCache_Success(t *testing.T) {
	origCache := comm.BCache
	origWorkPath := comm.WorkPath
	defer func() {
		if comm.BCache != nil {
			_ = comm.BCache.Close()
		}
		comm.BCache = origCache
		comm.WorkPath = origWorkPath
	}()

	tmpDir := t.TempDir()
	comm.WorkPath = tmpDir

	err := initCache()
	if err != nil {
		t.Fatalf("initCache() error = %v", err)
	}
	if comm.BCache == nil {
		t.Fatal("BCache should not be nil after initCache")
	}
	// Verify the cache file was created
	if _, err := os.Stat(filepath.Join(tmpDir, "cache.dat")); err != nil {
		t.Errorf("cache.dat not created: %v", err)
	}
}

func TestInitCache_InvalidWorkPath(t *testing.T) {
	origCache := comm.BCache
	origWorkPath := comm.WorkPath
	defer func() {
		comm.BCache = origCache
		comm.WorkPath = origWorkPath
	}()

	// Use a non-existent, deeply nested path that cannot be created
	comm.WorkPath = "/proc/1/nonexistent/path"

	err := initCache()
	if err == nil {
		if comm.BCache != nil {
			_ = comm.BCache.Close()
		}
		t.Fatal("expected error for invalid work path, got nil")
	}
}

func TestInitDb_UnsupportedDriver(t *testing.T) {
	origCfg := comm.Cfg
	defer func() { comm.Cfg = origCfg }()

	// Use an unknown driver to force xorm.NewEngine to fail
	tmpDir := t.TempDir()
	comm.Cfg.Datasource.Driver = "oracle"
	comm.Cfg.Datasource.Url = tmpDir + "/test.db"

	err := initDb()
	if err == nil {
		t.Fatal("expected error for unsupported driver, got nil")
	}
}

func TestInitDb_SqliteWithValidDriver(t *testing.T) {
	origCfg := comm.Cfg
	origDb := comm.Db
	defer func() {
		comm.Cfg = origCfg
		if comm.Db != nil {
			_ = comm.Db.Close()
		}
		comm.Db = origDb
	}()

	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")
	comm.Cfg.Datasource.Driver = "sqlite3"
	comm.Cfg.Datasource.Url = dbPath

	err := initDb()
	if err != nil {
		t.Fatalf("initDb() with sqlite3 error = %v", err)
	}
	if comm.Db == nil {
		t.Fatal("Db should not be nil after successful initDb")
	}
}
