package robot

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"robot-control/internal/domain"
)

type RobotService interface {
	GetRobotState(string) (domain.Robot, error)
}

type RobotHandler struct {
	logger  *zap.Logger
	service RobotService
}

func NewRobotHandler(service RobotService, logger *zap.Logger, rg *gin.RouterGroup) *RobotHandler {
	handler := &RobotHandler{
		logger:  logger,
		service: service,
	}
	handler.registerEndpoints(rg)
	return handler
}

func (h *RobotHandler) Control(c *gin.Context) {
	robot_address := c.ClientIP()
	robot, err := h.service.GetRobotState(robot_address)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	resp := robot.GetStringState()
	c.String(http.StatusOK, resp)
}

func (*RobotHandler) Frame(c *gin.Context) {
	c.JSON(http.StatusOK, "I'm healthy!")
}

func (h *RobotHandler) registerEndpoints(rg *gin.RouterGroup) {
	rg.GET("/control", h.Control)
	rg.POST("/frame", h.Frame)
}
