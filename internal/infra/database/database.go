package database

import (
	"fmt"
	"go-vite-tailwind-admin/internal/infra/config"
	"gorm.io/gorm"
)

type impl interface {
	init() impl
	connect() *gorm.DB
}

// DriverType 数据库类型枚举
type DriverType string

const (
	MysQL_    DriverType = "mysql"
	Postgres_ DriverType = "postgres"
)

type Database struct {
	config config.Database
}

func Init(cfg config.Database) *gorm.DB {
	switch DriverType(cfg.Driver) {
	case MysQL_:
		return NewMysql(cfg).init().connect()
	case Postgres_:
		return NewPostgres(cfg).init().connect()
	default:
		panic(fmt.Sprintf("Unsupported database driver: %s", DriverType(cfg.Driver)))
	}
}
