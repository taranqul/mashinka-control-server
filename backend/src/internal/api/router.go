package api

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"robot-control/internal/api/control"
	"robot-control/internal/api/debug"
	"robot-control/internal/api/robot"
	"robot-control/internal/deps"
)

func RegisterHandlers(logger *zap.Logger, deps *deps.Container) *gin.Engine {
	eng := gin.Default()
	debug.NewDebugHandler(logger, eng.Group("/debug"))
	robot.NewRobotHandler(deps.GetRobotService(), logger, eng.Group("/robot"))
	control.NewControlHandler(deps.GetRobotService(), logger, eng.Group("/control"))
	return eng
}
