package database

import (
	"go-vite-tailwind-admin/internal/infra/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Postgres struct {
	db     *gorm.DB
	config config.Database
}

func NewPostgres(config config.Database) *Postgres {
	return &Postgres{
		config: config,
	}
}

func (m *Postgres) init() impl {
	var err error
	m.db, err = gorm.Open(mysql.Open(m.config.DSN), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	return m
}

func (m *Postgres) connect() *gorm.DB {
	return m.db
}
