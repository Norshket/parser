package db

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"parser/configs"
)

type DB struct {
	*gorm.DB
}

func NewDB(config configs.Config) *DB {
	db, err := gorm.Open(postgres.Open(config.DB.DSN), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	return &DB{db}
}
