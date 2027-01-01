package database

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/mysql"    // enable the mysql dialect
	_ "github.com/jinzhu/gorm/dialects/postgres" // enable the postgres dialect
	_ "github.com/jinzhu/gorm/dialects/sqlite"   // enable the sqlite3 dialect
	"github.com/philosowaffle/traggo/logger"
	"github.com/philosowaffle/traggo/model"
	"github.com/rs/zerolog/log"
)

var mkdirAll = os.MkdirAll

// New creates a gorm instance.
func New(dialect, connection string) (*gorm.DB, error) {
	createDirectoryIfSqlite(dialect, connection)

	db, err := gorm.Open(dialect, connection)
	if err != nil {
		return nil, err
	}
	db.LogMode(true)
	db.SetLogger(&logger.DatabaseLogger{})

	// We normally don't need that much connections, so we limit them. F.ex. mysql complains about
	// "too many connections".
	db.DB().SetMaxOpenConns(10)

	if dialect == "sqlite3" {
		// We use the database connection inside the handlers from the http
		// framework, therefore concurrent access occurs. Sqlite cannot handle
		// concurrent writes, so we limit sqlite to one connection.
		// see https://github.com/mattn/go-sqlite3/issues/274
		db.DB().SetMaxOpenConns(1)
		if err := db.Exec("PRAGMA foreign_keys = ON").Error; err != nil {
			db.Close()
			return nil, fmt.Errorf("enable foreign keys: %w", err)
		}
	}

	log.Debug().Msg("Auto migrating schema's")
	if err := db.AutoMigrate(model.All()...).Error; err != nil {
		db.Close()
		return nil, fmt.Errorf("auto migrate: %w", err)
	}
	migrateDeviceTokens(db)
	if err := migrateProfiles(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate profiles: %w", err)
	}
	if err := migrateTimeSpanUserTimes(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate time span user times: %w", err)
	}

	log.Debug().Msg("Database initialized")
	return db, nil
}

func migrateDeviceTokens(db *gorm.DB) {
	result := db.Where("length(token) <> 64").Delete(&model.Device{})
	if result.Error != nil {
		log.Error().Err(result.Error).Msg("failed to invalidate legacy device tokens")
		return
	}
	if result.RowsAffected > 0 {
		log.Warn().Int64("amount", result.RowsAffected).Msg("invalidated legacy plaintext device tokens; affected users must log in again")
	}
}

func createDirectoryIfSqlite(dialect string, connection string) {
	if dialect == "sqlite3" {
		if _, err := os.Stat(filepath.Dir(connection)); os.IsNotExist(err) {
			if err := mkdirAll(filepath.Dir(connection), 0777); err != nil {
				panic(err)
			}
		}
	}
}
