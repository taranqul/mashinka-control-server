package main

import (
	"robot-control/internal/app"
	"robot-control/internal/infra/config"

	"go.uber.org/zap"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		panic(err)
	}
	loggerConfig := zap.NewDevelopmentConfig()
	level, err := zap.ParseAtomicLevel(cfg.LogLevel)
	if err == nil {
		loggerConfig.Level = level
	}

	logger, err := loggerConfig.Build()
	if err != nil {
		panic(err)
	}
	logger.Sugar().Infof("Log level: %s", cfg.LogLevel)
	app.Run(cfg, logger)
}
