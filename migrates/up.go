package migrates

import (
	"fmt"

	"github.com/gokins/gokins/comm"
)

func UpMysqlMigrate(ul string) error {
	if ul == "" {
		return fmt.Errorf("%w: mysql connection string is empty", ErrDatabaseConfigMissing)
	}
	db, err := openAndPing("mysql", ul)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()

	driver, err := newMySQLDriver(db)
	if err != nil {
		return err
	}

	src, err := bindataSource("mysql", comm.Asset)
	if err != nil {
		return err
	}

	return runMigration("mysql", src, driver, "mysql")
}
func UpPostgresMigrate(ul string) error {
	if ul == "" {
		return fmt.Errorf("%w: postgres connection string is empty", ErrDatabaseConfigMissing)
	}
	db, err := openAndPing("postgres", ul)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()

	driver, err := newPostgresDriver(db)
	if err != nil {
		return err
	}

	src, err := bindataSource("postgres", comm.Asset)
	if err != nil {
		return err
	}

	return runMigration("postgres", src, driver, "postgres")
}
func UpSqliteMigrate(ul string) error {
	if ul == "" {
		return fmt.Errorf("%w: sqlite connection string is empty", ErrDatabaseConfigMissing)
	}
	db, err := openAndPing("sqlite3", ul)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()

	driver, err := newSQLiteDriver(db)
	if err != nil {
		return err
	}

	src, err := bindataSource("sqlite", comm.Asset)
	if err != nil {
		return err
	}

	return runMigration("sqlite", src, driver, "sqlite3")
}
