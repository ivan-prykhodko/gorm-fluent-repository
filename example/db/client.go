package db

import (
	"fmt"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	user     = os.Getenv("DATABASE_USER")
	password = os.Getenv("DATABASE_PASSWORD")
	host     = os.Getenv("DATABASE_HOST")
	schema   = os.Getenv("DATABASE_SCHEMA")
	port     = 5432
	dbname   = os.Getenv("DATABASE_NAME")
)

func NewClient() (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable TimeZone=UCT", host, port, user, password, dbname)
	client, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, err
	}

	// get underlying sql.DB to configure pooling
	sqlDB, err := client.DB()
	if err != nil {
		return nil, err
	} else if err := sqlDB.Ping(); err != nil {
		return nil, err
	}

	// connection pool settings
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(2)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)
	sqlDB.SetConnMaxIdleTime(1 * time.Minute)

	return client, nil
}
