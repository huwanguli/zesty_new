package main

import (
	"context"
	"zest-server/config"
	"zest-server/database"
	"zest-server/logger"
	"zest-server/router"
)

func main() {
	cfg := config.Load()
	logger.Init(cfg.Server.Mode)
	logger.Info(context.Background(), "server starting", "port", cfg.Server.Port, "mode", cfg.Server.Mode)
	database.Init(&cfg.Database)

	r := router.Setup(cfg)
	logger.Info(context.Background(), "server listening", "port", cfg.Server.Port)
	r.Run(":" + cfg.Server.Port)
}
