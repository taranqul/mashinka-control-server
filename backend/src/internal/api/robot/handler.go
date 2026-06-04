package robot

import (
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"robot-control/internal/domain"
)

type RobotService interface {
	GetRobotState(string) (domain.Robot, error)
	PushFrame(ip string, img []byte)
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
	robotAddress := c.ClientIP()
	h.logger.Debug("Запрос на получение контроля", zap.String("IP", robotAddress))

	robot, err := h.service.GetRobotState(robotAddress)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}

	resp := robot.GetStringState()
	bodyBytes := []byte(resp)
	c.Header("Content-Length", strconv.Itoa(len(bodyBytes)))

	// Отправляем
	c.Data(http.StatusOK, "text/plain; charset=utf-8", bodyBytes)
}

func (h *RobotHandler) Frame(c *gin.Context) {
	file, err := c.FormFile("imageFile")
	if err != nil {
		h.logger.Warn("No imageFile field in frame request", zap.Error(err))
		c.String(http.StatusBadRequest, "No imageFile field")
		return
	}

	src, err := file.Open()
	if err != nil {
		h.logger.Error("Failed to open uploaded frame", zap.Error(err))
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	defer src.Close()

	img, err := io.ReadAll(src)
	if err != nil {
		h.logger.Error("Failed to read uploaded frame", zap.Error(err))
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}

	robotAddress := c.ClientIP()
	c.String(http.StatusOK, "OK")
	go h.service.PushFrame(robotAddress, img)

}

func (h *RobotHandler) registerEndpoints(rg *gin.RouterGroup) {
	rg.GET("/control", h.Control)
	rg.POST("/frame", h.Frame)
}
