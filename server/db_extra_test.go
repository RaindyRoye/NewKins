package server

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gokins/gokins/comm"
)

// TestInitCache_Success tests that initCache creates a valid bbolt database.
func TestInitCache_Success(t *testing.T) {
	origWorkPath := comm.WorkPath
	origBCache := comm.BCache
	t.Cleanup(func() {
		comm.WorkPath = origWorkPath
		if comm.BCache != nil {
			_ = comm.BCache.Close()
		}
		comm.BCache = origBCache
	})

	tmpDir := t.TempDir()
	comm.WorkPath = tmpDir
	comm.BCache = nil

	err := initCache()
	if err != nil {
		t.Fatalf("initCache() error = %v", err)
	}
	if comm.BCache == nil {
		t.Fatal("initCache() did not initialize BCache")
	}

	// Verify the cache database file was created
	cachePath := filepath.Join(tmpDir, "cache.dat")
	if _, statErr := os.Stat(cachePath); os.IsNotExist(statErr) {
		t.Errorf("cache database file %q was not created", cachePath)
	}
}

// TestInitCache_RemovesOldCache verifies that initCache removes any existing
// cache file before creating a new one (fresh cache on startup).
func TestInitCache_RemovesOldCache(t *testing.T) {
	origWorkPath := comm.WorkPath
	origBCache := comm.BCache
	t.Cleanup(func() {
		comm.WorkPath = origWorkPath
		if comm.BCache != nil {
			_ = comm.BCache.Close()
		}
		comm.BCache = origBCache
	})

	tmpDir := t.TempDir()
	comm.WorkPath = tmpDir
	comm.BCache = nil

	// Create a pre-existing cache file with some content
	cachePath := filepath.Join(tmpDir, "cache.dat")
	if err := os.WriteFile(cachePath, []byte("old-cache-data"), 0640); err != nil {
		t.Fatalf("write old cache: %v", err)
	}

	err := initCache()
	if err != nil {
		t.Fatalf("initCache() error = %v", err)
	}
	if comm.BCache == nil {
		t.Fatal("initCache() did not initialize BCache")
	}

	// Verify we can use the cache (it's a fresh valid bolt DB, not old data)
	// Attempt a simple cache operation
	if err := comm.CacheSet("testkey", []byte("testval")); err != nil {
		t.Errorf("CacheSet after fresh init: %v", err)
	}
}

// TestInitCache_InvalidWorkPath tests initCache with an unwritable path.
func TestInitCache_InvalidWorkPath(t *testing.T) {
	origWorkPath := comm.WorkPath
	origBCache := comm.BCache
	t.Cleanup(func() {
		comm.WorkPath = origWorkPath
		comm.BCache = origBCache
	})

	// Use a path that cannot be written to (non-existent deep directory)
	comm.WorkPath = "/nonexistent/directory/that/does/not/exist"
	comm.BCache = nil

	err := initCache()
	if err == nil {
		// Clean up if it unexpectedly succeeded (e.g., running as root)
		if comm.BCache != nil {
			_ = comm.BCache.Close()
		}
		t.Skip("skipping: initCache succeeded unexpectedly (possibly running as root)")
	}
	// Verify error contains meaningful context
	if err.Error() == "" {
		t.Error("initCache() error message is empty")
	}
}

// TestInitDb_WithSqliteDriver tests initDb with the SQLite driver and an
// in-memory or temporary database.
func TestInitDb_WithSqliteDriver(t *testing.T) {
	origWorkPath := comm.WorkPath
	origCfg := comm.Cfg
	origDb := comm.Db
	origIsMySQL := comm.IsMySQL
	origInstalled := comm.Installed
	t.Cleanup(func() {
		comm.WorkPath = origWorkPath
		comm.Cfg = origCfg
		if comm.Db != nil {
			_ = comm.Db.Close()
		}
		comm.Db = origDb
		comm.IsMySQL = origIsMySQL
		comm.Installed = origInstalled
	})

	tmpDir := t.TempDir()
	comm.WorkPath = tmpDir
	comm.Installed = true // Skip migrations, just open the database
	comm.Db = nil

	// Set up SQLite configuration
	comm.Cfg.Datasource.Driver = "sqlite"
	comm.Cfg.Datasource.Url = filepath.Join(tmpDir, "test.db")

	err := initDb()
	if err != nil {
		t.Fatalf("initDb() error = %v", err)
	}
	if comm.Db == nil {
		t.Fatal("initDb() did not initialize Db")
	}
	if comm.IsMySQL {
		t.Error("IsMySQL should be false for sqlite driver")
	}
}

// TestInitDb_MySQLDriverFlag verifies that IsMySQL is set correctly for mysql driver.
func TestInitDb_MySQLDriverFlag(t *testing.T) {
	origCfg := comm.Cfg
	origDb := comm.Db
	origIsMySQL := comm.IsMySQL
	origInstalled := comm.Installed
	defer func() {
		comm.Cfg = origCfg
		comm.Db = origDb
		comm.IsMySQL = origIsMySQL
		comm.Installed = origInstalled
	}()

	comm.Cfg.Datasource.Driver = "mysql"
	// Use invalid DSN to ensure connection fails
	comm.Cfg.Datasource.Url = "invalid_dsn_without_at_sign"
	comm.Installed = true // Skip migrations

	err := initDb()
	// We expect the connection to fail
	if err == nil {
		if comm.Db != nil {
			_ = comm.Db.Close()
		}
		t.Skip("skipping: mysql connection unexpectedly succeeded")
	}

	// Verify IsMySQL flag was set before connection attempt
	if !comm.IsMySQL {
		t.Error("IsMySQL flag should be true when driver is mysql")
	}
}

// TestInitDb_EmptyDriverDefaultsToMysql verifies behavior when driver is empty.
func TestInitDb_EmptyDriverDefaultsToMysql(t *testing.T) {
	origCfg := comm.Cfg
	origDb := comm.Db
	origIsMySQL := comm.IsMySQL
	origInstalled := comm.Installed
	defer func() {
		comm.Cfg = origCfg
		comm.Db = origDb
		comm.IsMySQL = origIsMySQL
		comm.Installed = origInstalled
	}()

	comm.Cfg.Datasource.Driver = "" // empty defaults to mysql
	// Use invalid DSN to ensure connection fails
	comm.Cfg.Datasource.Url = "invalid_dsn_without_at_sign"
	comm.Installed = true

	err := initDb()
	// We expect the connection to fail
	if err == nil {
		if comm.Db != nil {
			_ = comm.Db.Close()
		}
		t.Skip("skipping: mysql connection unexpectedly succeeded")
	}

	// Verify IsMySQL flag was set (default to mysql)
	if !comm.IsMySQL {
		t.Error("IsMySQL flag should be true when driver is empty (defaults to mysql)")
	}
}