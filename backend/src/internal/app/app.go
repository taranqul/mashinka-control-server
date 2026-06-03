package app

import (
	"go.uber.org/zap"

	"robot-control/internal/api"
	"robot-control/internal/deps"
	"robot-control/internal/infra/config"
	"robot-control/internal/infra/server"
)

func Run(cfg *config.Config, logger *zap.Logger) {
	logger.Sugar().Info("Starting wiring")
	container := deps.NewContainer(cfg, logger)
	eng := api.RegisterHandlers(logger, container)
	server.StartServer(eng, cfg.Port, logger)
}
