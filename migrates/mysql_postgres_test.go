package migrates

import (
	"errors"
	"testing"
)

func TestInitMysqlMigrate_ValidationErrors(t *testing.T) {
	tests := []struct {
		name string
		host string
		dbs  string
		user string
		pass string
	}{
		{"empty host", "", "testdb", "user", "pass"},
		{"empty database", "localhost", "", "user", "pass"},
		{"empty user", "localhost", "testdb", "", "pass"},
		{"all empty", "", "", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wait, rtul, err := InitMysqlMigrate(tt.host, tt.dbs, tt.user, tt.pass)

			// Should return validation error
			if err == nil {
				t.Error("expected error for invalid parameters, got nil")
			}

			// Should not wait for remote database
			if wait {
				t.Error("expected wait=false for validation error")
			}

			// Should not return a connection string
			if rtul != "" {
				t.Errorf("expected empty rtul for validation error, got %q", rtul)
			}

			// Error should wrap ErrDatabaseConfigMissing
			if !errors.Is(err, ErrDatabaseConfigMissing) {
				t.Errorf("expected error to wrap ErrDatabaseConfigMissing, got: %v", err)
			}
		})
	}
}

func TestInitPostgresMigrate_ValidationErrors(t *testing.T) {
	tests := []struct {
		name string
		host string
		dbs  string
		user string
		pass string
	}{
		{"empty host", "", "testdb", "user", "pass"},
		{"empty database", "localhost", "", "user", "pass"},
		{"empty user", "localhost", "testdb", "", "pass"},
		{"all empty", "", "", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wait, rtul, err := InitPostgresMigrate(tt.host, tt.dbs, tt.user, tt.pass)

			// Should return validation error
			if err == nil {
				t.Error("expected error for invalid parameters, got nil")
			}

			// Should not wait for remote database
			if wait {
				t.Error("expected wait=false for validation error")
			}

			// Should not return a connection string
			if rtul != "" {
				t.Errorf("expected empty rtul for validation error, got %q", rtul)
			}

			// Error should wrap ErrDatabaseConfigMissing
			if !errors.Is(err, ErrDatabaseConfigMissing) {
				t.Errorf("expected error to wrap ErrDatabaseConfigMissing, got: %v", err)
			}
		})
	}
}

func TestInitMysqlMigrate_ConnectionFailure(t *testing.T) {
	// Test with invalid host that won't connect
	host := "invalid-host-that-does-not-exist:3306"
	dbs := "testdb"
	user := "testuser"
	pass := "testpass"

	wait, _, err := InitMysqlMigrate(host, dbs, user, pass)

	// Should wait for remote database (valid params)
	if !wait {
		t.Error("expected wait=true for valid parameters")
	}

	// Should return an error (connection failure)
	if err == nil {
		t.Error("expected error for connection failure, got nil")
	}
}
