package migrates

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/gokins/gokins/comm"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database"
	"github.com/golang-migrate/migrate/v4/database/mysql"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/database/sqlite3"
	"github.com/golang-migrate/migrate/v4/source"
	bindata "github.com/golang-migrate/migrate/v4/source/go_bindata"
	"github.com/sirupsen/logrus"
)

// assetLoader returns asset bytes by name from the embedded asset store.
type assetLoader func(name string) ([]byte, error)

// bindataSource creates a migration source from embedded assets filtered by prefix.
// The prefix determines which database dialect's SQL files are used (e.g., "mysql",
// "sqlite", "postgres"). Returns nil and an error if bindata initialization fails.
func bindataSource(prefix string, loader assetLoader) (source.Driver, error) {
	var nms []string
	for _, v := range comm.AssetNames() {
		if strings.HasPrefix(v, prefix) {
			nms = append(nms, strings.Replace(v, prefix+"/", "", 1))
		}
	}
	s := bindata.Resource(nms, func(name string) ([]byte, error) {
		return loader(prefix + "/" + name)
	})
	sc, err := bindata.WithInstance(s)
	if err != nil {
		return nil, fmt.Errorf("init %s bindata source: %w", prefix, err)
	}
	return sc, nil
}

// runMigration executes a database migration using the provided driver and source.
// It is the shared core for UpMysqlMigrate, UpPostgresMigrate, and UpSqliteMigrate.
//
// Parameters:
//   - driverName: human-readable name for error messages (e.g., "mysql", "sqlite")
//   - source: the migration source containing SQL files
//   - dbDriver: the golang-migrate database driver instance
//   - driverNameForMigrate: the dialect name passed to migrate.NewWithInstance
func runMigration(driverName string, src source.Driver, dbDriver database.Driver, driverNameForMigrate string) error {
	defer func() { _ = src.Close() }()
	defer func() { _ = dbDriver.Close() }()

	mgt, err := migrate.NewWithInstance(
		"bindata", src,
		driverNameForMigrate, dbDriver)
	if err != nil {
		return fmt.Errorf("create %s migrate instance: %w", driverName, err)
	}
	defer func() { _, _ = mgt.Close() }()

	if err := mgt.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		_ = mgt.Down()
		return fmt.Errorf("run %s migration: %w", driverName, err)
	}
	return nil
}

// openAndPing opens a database connection and verifies it is reachable.
// Returns the open *sql.DB on success, or a wrapped error on failure.
func openAndPing(driverName, dsn string) (*sql.DB, error) {
	db, err := sql.Open(driverName, dsn)
	if err != nil {
		logrus.Errorf("%s open db error: %v", driverName, err)
		return nil, fmt.Errorf("open %s database: %w", driverName, err)
	}
	if err := db.Ping(); err != nil {
		logrus.Errorf("%s ping failed: %v", driverName, err)
		_ = db.Close()
		return nil, fmt.Errorf("ping %s database: %w", driverName, err)
	}
	return db, nil
}

// newMySQLDriver creates a golang-migrate MySQL driver from an open *sql.DB.
func newMySQLDriver(db *sql.DB) (database.Driver, error) {
	driver, err := mysql.WithInstance(db, &mysql.Config{})
	if err != nil {
		logrus.Errorf("mysql migration driver error: %v", err)
		return nil, fmt.Errorf("init mysql migration driver: %w", err)
	}
	return driver, nil
}

// newPostgresDriver creates a golang-migrate PostgreSQL driver from an open *sql.DB.
func newPostgresDriver(db *sql.DB) (database.Driver, error) {
	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		logrus.Errorf("postgres migration driver error: %v", err)
		return nil, fmt.Errorf("init postgres migration driver: %w", err)
	}
	return driver, nil
}

// newSQLiteDriver creates a golang-migrate SQLite driver from an open *sql.DB.
func newSQLiteDriver(db *sql.DB) (database.Driver, error) {
	driver, err := sqlite3.WithInstance(db, &sqlite3.Config{})
	if err != nil {
		logrus.Errorf("sqlite migration driver error: %v", err)
		return nil, fmt.Errorf("init sqlite migration driver: %w", err)
	}
	return driver, nil
}
