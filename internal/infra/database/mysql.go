package database

import (
	"go-vite-tailwind-admin/internal/infra/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"time"
)

type Mysql struct {
	db     *gorm.DB
	config config.Database
}

func NewMysql(config config.Database) *Mysql {
	return &Mysql{
		config: config,
	}
}

func (m *Mysql) init() impl {
	var err error
	m.db, err = gorm.Open(mysql.Open(m.config.DSN), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	})
	//m.db.Debug()
	if err != nil {
		panic(err)
	}

	sqlDB, err := m.db.DB()

	if err != nil {
		panic(err)
	}
	// SetMaxIdleConns sets the maximum number of connections in the idle connection pool.
	sqlDB.SetMaxIdleConns(10)

	// SetMaxOpenConns sets the maximum number of open connections to the database.
	sqlDB.SetMaxOpenConns(100)

	// SetConnMaxLifetime sets the maximum amount of time a connection may be reused.
	sqlDB.SetConnMaxLifetime(time.Hour)
	return m
}

func (m *Mysql) connect() *gorm.DB {
	return m.db
}
