package main

import (
	"context"
	"zest-server/config"
	"zest-server/database"
	"zest-server/logger"
	"zest-server/mq"
	"zest-server/router"
	"zest-server/service"
)

func main() {
	cfg := config.Load()
	logger.Init(cfg.Server.Mode)
	logger.Info(context.Background(), "server starting", "port", cfg.Server.Port, "mode", cfg.Server.Mode)
	database.Init(&cfg.Database)

	r, svc := router.Setup(cfg)

	if err := mq.Init(&cfg.RabbitMQ); err != nil {
		logger.Warn(context.Background(), "rabbitmq init failed, job execution disabled", "err", err)
	} else {
		service.StartResultConsumer(svc.Job)
	}

	if err := svc.Scheduler.Start(); err != nil {
		logger.Warn(context.Background(), "cron scheduler start failed", "err", err)
	}

	logger.Info(context.Background(), "server listening", "port", cfg.Server.Port)
	r.Run(":" + cfg.Server.Port)
}
