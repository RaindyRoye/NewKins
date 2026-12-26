package migrates

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/gokins/gokins/comm"
	"github.com/golang-migrate/migrate/v4"
	migratedriver "github.com/golang-migrate/migrate/v4/database"
	"github.com/golang-migrate/migrate/v4/database/mysql"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/database/sqlite3"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	bindata "github.com/golang-migrate/migrate/v4/source/go_bindata"
	"github.com/sirupsen/logrus"
)

// dbDriverFactory creates a migration database driver from an open *sql.DB.
type dbDriverFactory func(db *sql.DB) (migratedriver.Driver, error)

// upConfig holds the parameters for a generic database migration.
type upConfig struct {
	ul           string           // connection URL / DSN
	driverName   string           // sql driver name (e.g. "mysql", "postgres", "sqlite3")
	assetPrefix  string           // embedded asset prefix (e.g. "mysql", "postgres", "sqlite")
	makeDriver   dbDriverFactory  // factory that creates the migration driver
	logTag       string           // tag used in log messages
}

// runUpMigrate is the shared implementation for all Up*Migrate functions.
// It opens the database, pings it, creates the migration source from embedded
// assets, runs the migration, and handles rollback on failure.
func runUpMigrate(cfg upConfig) error {
	if cfg.ul == "" {
		return fmt.Errorf("%w: %s connection string is empty", ErrDatabaseConfigMissing, cfg.assetPrefix)
	}
	if cfg.makeDriver == nil {
		return fmt.Errorf("runUpMigrate: %s driver factory is nil", cfg.assetPrefix)
	}
	db, err := sql.Open(cfg.driverName, cfg.ul)
	if err != nil {
		logrus.Errorf("%s open db error: %v", cfg.logTag, err)
		return fmt.Errorf("open %s database: %w", cfg.assetPrefix, err)
	}
	defer func() { _ = db.Close() }()

	if err := db.PingContext(context.Background()); err != nil {
		logrus.Errorf("%s ping failed: %v", cfg.logTag, err)
		return fmt.Errorf("ping %s database: %w", cfg.assetPrefix, err)
	}

	driver, err := cfg.makeDriver(db)
	if err != nil {
		logrus.Errorf("%s migration driver error: %v", cfg.logTag, err)
		return fmt.Errorf("init %s migration driver: %w", cfg.assetPrefix, err)
	}
	defer func() { _ = driver.Close() }()

	// Filter embedded assets for this database type
	var nms []string
	for _, v := range comm.AssetNames() {
		if strings.HasPrefix(v, cfg.assetPrefix) {
			nms = append(nms, strings.Replace(v, cfg.assetPrefix+"/", "", 1))
		}
	}

	s := bindata.Resource(nms, func(name string) ([]byte, error) {
		return comm.Asset(cfg.assetPrefix + "/" + name)
	})
	sc, err := bindata.WithInstance(s)
	if err != nil {
		return fmt.Errorf("init %s bindata source: %w", cfg.assetPrefix, err)
	}
	defer func() { _ = sc.Close() }()

	mgt, err := migrate.NewWithInstance("bindata", sc, cfg.assetPrefix, driver)
	if err != nil {
		return fmt.Errorf("create %s migrate instance: %w", cfg.assetPrefix, err)
	}
	defer func() { _, _ = mgt.Close() }()

	if err := mgt.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		_ = mgt.Down()
		return fmt.Errorf("run %s migration: %w", cfg.assetPrefix, err)
	}

	return nil
}

// UpMysqlMigrate runs MySQL migrations using the provided connection string.
func UpMysqlMigrate(ul string) error {
	return runUpMigrate(upConfig{
		ul:          ul,
		driverName:  "mysql",
		assetPrefix: "mysql",
		logTag:      "mysql",
		makeDriver: func(db *sql.DB) (migratedriver.Driver, error) {
			return mysql.WithInstance(db, &mysql.Config{})
		},
	})
}

// UpPostgresMigrate runs PostgreSQL migrations using the provided connection string.
func UpPostgresMigrate(ul string) error {
	return runUpMigrate(upConfig{
		ul:          ul,
		driverName:  "postgres",
		assetPrefix: "postgres",
		logTag:      "postgres",
		makeDriver: func(db *sql.DB) (migratedriver.Driver, error) {
			return postgres.WithInstance(db, &postgres.Config{})
		},
	})
}

// UpSqliteMigrate runs SQLite migrations using the provided connection string.
func UpSqliteMigrate(ul string) error {
	return runUpMigrate(upConfig{
		ul:          ul,
		driverName:  "sqlite3",
		assetPrefix: "sqlite",
		logTag:      "sqlite",
		makeDriver: func(db *sql.DB) (migratedriver.Driver, error) {
			return sqlite3.WithInstance(db, &sqlite3.Config{})
		},
	})
}
