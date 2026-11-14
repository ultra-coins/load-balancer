package db

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/appare45/load-balancer/internal/conf"
)

func Connect(c conf.DBConf) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(c.DSN), &gorm.Config{})
}
