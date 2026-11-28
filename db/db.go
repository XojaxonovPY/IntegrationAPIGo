package db

import (
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func ConnectionDB(dbType, dsn string) (*gorm.DB, error) {
	var dialector gorm.Dialector
	if dbType == "postgres" {
		dialector = postgres.Open(dsn)
	} else {
		dialector = sqlite.Open("test.db")
	}
	database, err := gorm.Open(dialector, &gorm.Config{Logger: logger.Default.LogMode(logger.Info)})
	if err != nil {
		return nil, err
	}
	sqlDB, err := database.DB()
	if err != nil {
		return nil, err
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)
	err = database.AutoMigrate(&CurrencyPrice{})
	if err != nil {
		return nil, err
	}
	DB = database
	return DB, nil
}
