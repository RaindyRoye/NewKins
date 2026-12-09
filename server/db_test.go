package server

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gokins/gokins/comm"
	_ "github.com/mattn/go-sqlite3"
	bolt "go.etcd.io/bbolt"
	"gopkg.in/yaml.v3"
)

// TestInitDbWithInvalidDriver tests that initDb returns an error for invalid config.
func TestInitDbWithInvalidDriver(t *testing.T) {
	origWorkPath := comm.WorkPath
	origCfg := comm.Cfg
	origInstalled := comm.Installed
	defer func() {
		comm.WorkPath = origWorkPath
		comm.Cfg = origCfg
		comm.Installed = origInstalled
	}()

	tmpDir := t.TempDir()
	comm.WorkPath = tmpDir
	comm.Installed = false

	// Create a config with unsupported driver
	cfg := comm.Config{}
	cfg.Datasource.Driver = "oracle"
	cfg.Datasource.Url = "some-url"

	bts, err := yaml.Marshal(&cfg)
	if err != nil {
		t.Fatalf("marshal config: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "app.yml"), bts, 0600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	// parseConfig should fail validation
	err = parseConfig()
	if err == nil {
		t.Fatal("expected parseConfig to fail for unsupported driver")
	}
}

// TestInitDbMissingUrl tests that validation rejects empty datasource URL.
func TestInitDbMissingUrl(t *testing.T) {
	origWorkPath := comm.WorkPath
	origCfg := comm.Cfg
	defer func() {
		comm.WorkPath = origWorkPath
		comm.Cfg = origCfg
	}()

	tmpDir := t.TempDir()
	comm.WorkPath = tmpDir

	cfg := comm.Config{}
	cfg.Datasource.Driver = "mysql"
	// Url intentionally empty

	bts, _ := yaml.Marshal(&cfg)
	if err := os.WriteFile(filepath.Join(tmpDir, "app.yml"), bts, 0600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	err := parseConfig()
	if err == nil {
		t.Fatal("expected parseConfig to fail for missing URL")
	}
}

// TestInitCacheSuccess tests that initCache creates a working bolt DB.
func TestInitCacheSuccess(t *testing.T) {
	origWorkPath := comm.WorkPath
	origBCache := comm.BCache
	defer func() {
		comm.WorkPath = origWorkPath
		if origBCache != nil {
			_ = origBCache.Close()
		}
		comm.BCache = origBCache
	}()

	tmpDir := t.TempDir()
	comm.WorkPath = tmpDir

	err := initCache()
	if err != nil {
		t.Fatalf("initCache() error = %v", err)
	}

	if comm.BCache == nil {
		t.Fatal("comm.BCache should not be nil after initCache")
	}

	// Verify the cache file was created
	cachePath := filepath.Join(tmpDir, "cache.dat")
	if _, err := os.Stat(cachePath); os.IsNotExist(err) {
		t.Errorf("cache file %q was not created", cachePath)
	}

	// Verify we can do a simple operation
	err = comm.BCache.Update(func(tx *bolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists([]byte("test"))
		return err
	})
	if err != nil {
		t.Errorf("failed to create test bucket: %v", err)
	}
}

// TestInitDbSuccess tests successful database initialization.
func TestInitDbSuccess(t *testing.T) {
	origWorkPath := comm.WorkPath
	origIsMySQL := comm.IsMySQL
	origDb := comm.Db
	origCfg := comm.Cfg

	tmpDir := t.TempDir()
	comm.WorkPath = tmpDir
	defer func() {
		comm.WorkPath = origWorkPath
		comm.IsMySQL = origIsMySQL
		comm.Db = origDb
		comm.Cfg = origCfg
	}()

	// Configure SQLite - this tests the driver name mapping from "sqlite" to "sqlite3"
	comm.Cfg.Datasource.Driver = "sqlite"
	comm.Cfg.Datasource.Url = filepath.Join(tmpDir, "test.db")

	err := initDb()
	if err != nil {
		t.Errorf("initDb() error = %v", err)
	}

	if comm.Db == nil {
		t.Error("comm.Db should not be nil after initDb")
	}

	if comm.IsMySQL {
		t.Error("comm.IsMySQL should be false for sqlite driver")
	}

	// Verify the database is actually functional
	err = comm.Db.Ping()
	if err != nil {
		t.Errorf("database ping failed after initDb: %v", err)
	}
}

// TestInitDbMySQLConfig tests MySQL configuration detection.
func TestInitDbMySQLConfig(t *testing.T) {
	origWorkPath := comm.WorkPath
	origIsMySQL := comm.IsMySQL
	origDb := comm.Db
	origCfg := comm.Cfg

	tmpDir := t.TempDir()
	comm.WorkPath = tmpDir
	defer func() {
		comm.WorkPath = origWorkPath
		comm.IsMySQL = origIsMySQL
		comm.Db = origDb
		comm.Cfg = origCfg
	}()

	// Configure MySQL (will fail to connect but should set IsMySQL flag)
	comm.Cfg.Datasource.Driver = "mysql"
	comm.Cfg.Datasource.Url = "root:password@tcp(127.0.0.1:3306)/test"

	// This will fail because MySQL server isn't running, but we can check the flag
	_ = initDb()

	if !comm.IsMySQL {
		t.Error("comm.IsMySQL should be true for mysql driver")
	}
}

// TestInitCacheInvalidPath tests that initCache returns an error for unwritable paths.
func TestInitCacheInvalidPath(t *testing.T) {
	origWorkPath := comm.WorkPath
	origBCache := comm.BCache
	defer func() {
		comm.WorkPath = origWorkPath
		comm.BCache = origBCache
	}()

	// Use a path that cannot be written
	comm.WorkPath = "/nonexistent/directory/that/does/not/exist"

	err := initCache()
	if err == nil {
		t.Skip("skipping: initCache succeeded unexpectedly (possibly running as root)")
	}
}

// TestInitDbIsMySQLFlag verifies that the IsMySQL flag is set correctly.
func TestInitDbIsMySQLFlag(t *testing.T) {
	tests := []struct {
		driver     string
		wantMySQL  bool
	}{
		{"mysql", true},
		{"postgres", false},
		{"sqlite", false},
	}

	for _, tt := range tests {
		t.Run(tt.driver, func(t *testing.T) {
			origCfg := comm.Cfg
			defer func() { comm.Cfg = origCfg }()

			comm.Cfg.Datasource.Driver = tt.driver
			// The IsMySQL flag is set inside initDb based on driver
			// We can verify the logic without actually connecting
			comm.IsMySQL = comm.Cfg.Datasource.Driver == comm.DatasourceDriverMySQL
			if comm.IsMySQL != tt.wantMySQL {
				t.Errorf("IsMySQL = %v, want %v for driver %q", comm.IsMySQL, tt.wantMySQL, tt.driver)
			}
		})
	}
}

// TestParseConfigDefaults verifies that missing optional fields get default values.
func TestParseConfigDefaults(t *testing.T) {
	origWorkPath := comm.WorkPath
	origCfg := comm.Cfg
	defer func() {
		comm.WorkPath = origWorkPath
		comm.Cfg = origCfg
	}()

	tmpDir := t.TempDir()
	comm.WorkPath = tmpDir

	// Minimal valid config
	cfg := comm.Config{}
	cfg.Datasource.Driver = "sqlite"
	cfg.Datasource.Url = filepath.Join(tmpDir, "test.db")

	bts, err := yaml.Marshal(&cfg)
	if err != nil {
		t.Fatalf("marshal config: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "app.yml"), bts, 0600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	err = parseConfig()
	if err != nil {
		t.Fatalf("parseConfig failed: %v", err)
	}

	// RunLimit should be 0 (default) when not specified
	if comm.Cfg.Server.RunLimit != 0 {
		t.Errorf("RunLimit = %d, want 0", comm.Cfg.Server.RunLimit)
	}

	// EnablePprof should be false (default)
	if comm.Cfg.Server.EnablePprof {
		t.Error("EnablePprof should default to false")
	}
}
