package deps

import (
	"go.uber.org/zap"

	"robot-control/internal/infra/config"
	"robot-control/internal/service"
)

type Container struct {
	robotService *service.RobotService
}

func NewContainer(cf *config.Config, logger *zap.Logger) *Container {
	robotService := service.NewRobotService(logger)
	return &Container{
		robotService: robotService,
	}
}

func (c *Container) GetRobotService() *service.RobotService {
	return c.robotService
}
