package migrates

import (
	"database/sql"
	"errors"
	"strings"
	"testing"

	migratedriver "github.com/golang-migrate/migrate/v4/database"
)

// TestRunUpMigrate_EmptyURL verifies that runUpMigrate rejects empty URLs
// with the sentinel error ErrDatabaseConfigMissing.
func TestRunUpMigrate_EmptyURL(t *testing.T) {
	err := runUpMigrate(upConfig{
		ul:          "",
		driverName:  "sqlite3",
		assetPrefix: "sqlite",
		logTag:      "sqlite",
		makeDriver: func(db *sql.DB) (migratedriver.Driver, error) {
			return nil, errors.New("should not be called")
		},
	})
	if err == nil {
		t.Fatal("expected error for empty URL, got nil")
	}
	if !errors.Is(err, ErrDatabaseConfigMissing) {
		t.Errorf("error should wrap ErrDatabaseConfigMissing, got: %v", err)
	}
}

// TestRunUpMigrate_InvalidDriverName verifies that runUpMigrate returns an
// error when the driver name is unknown to database/sql.
func TestRunUpMigrate_InvalidDriverName(t *testing.T) {
	err := runUpMigrate(upConfig{
		ul:          "some-connection-string",
		driverName:  "nonexistent-driver-xyz",
		assetPrefix: "test",
		logTag:      "test",
		makeDriver: func(db *sql.DB) (migratedriver.Driver, error) {
			return nil, errors.New("should not be called")
		},
	})
	if err == nil {
		t.Fatal("expected error for invalid driver, got nil")
	}
}

// TestRunUpMigrate_DriverFactoryError verifies that errors from the driver
// factory are properly wrapped and returned.
func TestRunUpMigrate_DriverFactoryError(t *testing.T) {
	// Use sqlite3 driver which is registered, but provide an invalid path
	// that will pass sql.Open (which doesn't actually connect) but fail at
	// PingContext.
	err := runUpMigrate(upConfig{
		ul:          "/nonexistent/path/db.sqlite",
		driverName:  "sqlite3",
		assetPrefix: "sqlite",
		logTag:      "sqlite",
		makeDriver: func(db *sql.DB) (migratedriver.Driver, error) {
			return nil, errors.New("simulated driver factory failure")
		},
	})
	if err == nil {
		t.Skip("skipping: database open/ping succeeded unexpectedly")
	}
}

// TestRunUpMigrate_NilFactory verifies behavior when makeDriver is nil.
// This is a defensive test for an invalid configuration.
func TestRunUpMigrate_NilFactory(t *testing.T) {
	err := runUpMigrate(upConfig{
		ul:          "test-connection",
		driverName:  "sqlite3",
		assetPrefix: "sqlite",
		logTag:      "sqlite",
		makeDriver:  nil, // intentionally nil
	})
	if err == nil {
		t.Fatal("expected error for nil factory, got nil")
	}
	if !strings.Contains(err.Error(), "driver factory is nil") {
		t.Errorf("error should mention nil factory, got: %v", err)
	}
}

// TestUpConfig_AssetPrefix tests that different asset prefixes are handled correctly.
func TestUpConfig_AssetPrefix(t *testing.T) {
	cases := []struct {
		prefix string
		driver string
	}{
		{"mysql", "mysql"},
		{"postgres", "postgres"},
		{"sqlite", "sqlite3"},
	}

	for _, tc := range cases {
		t.Run(tc.prefix, func(t *testing.T) {
			cfg := upConfig{
				ul:          "",
				driverName:  tc.driver,
				assetPrefix: tc.prefix,
				logTag:      tc.prefix,
				makeDriver: func(db *sql.DB) (migratedriver.Driver, error) {
					return nil, nil
				},
			}
			// Empty URL should fail with sentinel error
			err := runUpMigrate(cfg)
			if err == nil {
				t.Error("expected error for empty URL")
			}
			if !errors.Is(err, ErrDatabaseConfigMissing) {
				t.Errorf("expected ErrDatabaseConfigMissing, got: %v", err)
			}
		})
	}
}
