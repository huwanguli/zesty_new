package database

import (
	"context"
	"zest-server/config"
	"zest-server/logger"
	"zest-server/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

var DB *gorm.DB

func Init(cfg *config.DatabaseConfig) {
	var err error
	DB, err = gorm.Open(mysql.Open(cfg.DSN()), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Warn),
	})
	if err != nil {
		logger.Error(context.Background(), "database connection failed", "err", err)
		panic(err)
	}

	if err := DB.AutoMigrate(&model.User{}, &model.TestCase{}, &model.TestSuite{}, &model.SuiteCase{}, &model.TestJob{}, &model.JobResult{}, &model.Schedule{}); err != nil {
		logger.Error(context.Background(), "auto migrate failed", "err", err)
		panic(err)
	}

	logger.Info(context.Background(), "database initialized")
}
