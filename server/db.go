package server

import (
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gokins/core"
	"github.com/gokins/gokins/comm"
	"github.com/gokins/gokins/migrates"
	_ "github.com/mattn/go-sqlite3"
	"github.com/sirupsen/logrus"
	bolt "go.etcd.io/bbolt"
	"xorm.io/xorm"
)

func initDb() error {
	var err error
	dvs := comm.DatasourceDriverMySQL
	ul := comm.Cfg.Datasource.Url
	if comm.Cfg.Datasource.Driver != "" {
		dvs = comm.Cfg.Datasource.Driver
	}
	comm.IsMySQL = dvs == comm.DatasourceDriverMySQL
	// xorm uses go-sqlite3 which registers as "sqlite3", not "sqlite".
	// Map the config value to the correct driver name for xorm.
	xormDriver := dvs
	if xormDriver == comm.DatasourceDriverSQLite {
		xormDriver = "sqlite3"
	}
	if !comm.Installed {
		switch dvs {
		case comm.DatasourceDriverMySQL:
			err = migrates.UpMysqlMigrate(ul)
		case comm.DatasourceDriverPostgres:
			err = migrates.UpPostgresMigrate(ul)
		default:
			err = migrates.UpSqliteMigrate(ul)
		}
	}
	if err != nil {
		return fmt.Errorf("database migration: %w", err)
	}
	db, err := xorm.NewEngine(xormDriver, comm.Cfg.Datasource.Url)
	if err != nil {
		return fmt.Errorf("open database (%s): %w", xormDriver, err)
	}
	db.ShowSQL(core.Debug)
	comm.Db = db
	return nil
}

func initCache() error {
	pth := filepath.Join(comm.WorkPath, "cache.dat")
	_ = os.Remove(pth)
	db, err := bolt.Open(pth, 0640, nil)
	if err != nil {
		logrus.Errorf("InitCache err:%v", err)
		return fmt.Errorf("open cache db at %s: %w", pth, err)
	}
	comm.BCache = db
	return nil
}
