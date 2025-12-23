package config

import (
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Database struct {
	Postgres *gorm.DB
	Redshift *gorm.DB
}

var DB Database

func ConnectDatabases() {
	DB = Database{
		Postgres: mustConnect("DB_POSTGRES_DSN"),
		Redshift: mustConnect("DB_REDSHIFT_DSN"),
		/* Tambahin di struct dan disini kalo butuh nambahin database lg */
	}

	log.Println("All databases connected")
}

func mustConnect(envKey string) *gorm.DB {
	dsn := os.Getenv(envKey)
	if dsn == "" {
		log.Fatalf("Environment variable %s is not set", envKey)
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect using %s: %v", envKey, err)
	}

	return db
}
