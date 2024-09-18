package database

import (
	"git.sr.ht/~klahr/fabricate-api/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Setup(dsn string, logLevel int) error {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return err
	}

	db.AutoMigrate(&model.Workspace{}, &model.Env{})

	DB = db
	return nil
}
