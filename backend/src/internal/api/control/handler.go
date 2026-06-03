package control

import (
	"context"

	"github.com/coder/websocket"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"robot-control/internal/domain"
)

type RobotService interface {
	ClaimRobot(string) (chan []byte, error)
	UnclaimRobot(string) error
	SetRobotState(string, domain.RobotMotors) error
}

type ControlHandler struct {
	logger  *zap.Logger
	service RobotService
}

func NewControlHandler(service RobotService, logger *zap.Logger, rg *gin.RouterGroup) *ControlHandler {
	handler := &ControlHandler{
		logger:  logger,
		service: service,
	}
	handler.registerEndpoints(rg)
	return handler
}

func (h *ControlHandler) HandleConnections(c *gin.Context) {
	header := c.GetHeader("ESP_IP")
	h.logger.Info("Получен запрос на подключение", zap.String("ESP_IP", header))
	messages, err := h.service.ClaimRobot(header)
	if err != nil {
		h.logger.Error("Ошибка при подключении робота", zap.String("ESP_IP", header), zap.Error(err))
		c.AbortWithStatus(500)
		return
	}
	defer h.service.UnclaimRobot(header)

	conn, err := websocket.Accept(c.Writer, c.Request, &websocket.AcceptOptions{
		InsecureSkipVerify: true,
	})
	if err != nil {
		h.logger.Error("Ошибка апгрейда до WebSocket", zap.Error(err))
		return
	}
	defer conn.Close(websocket.StatusInternalError, "error")

	ctx, cancel := context.WithCancel(c.Request.Context())
	defer cancel()

	clientIncomingChan := make(chan []byte, 100)
	go func() {
		defer cancel()
		for {
			_, data, err := conn.Read(ctx)
			if err != nil {
				return
			}
			select {
			case clientIncomingChan <- data:
			default:
				h.logger.Warn("Очередь входящих сообщений переполнена, пропускаем")
			}
		}
	}()

	go func() {
		for {
			select {
			case <-ctx.Done():
				conn.Close(websocket.StatusNormalClosure, "Робот отключен сервером или соединение было закрыто")
				return
			case data := <-clientIncomingChan:
				h.logger.Warn("Получено сообщение от клиента, но обработка не реализована", zap.ByteString("data", data))
			}
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return
		case notif, ok := <-messages:
			if !ok {
				conn.Close(websocket.StatusNormalClosure, "Робот отключен администратором")
				return
			}
			err := conn.Write(ctx, websocket.MessageBinary, notif)
			if err != nil {
				return
			}
		}
	}

}

func (h *ControlHandler) registerEndpoints(rg *gin.RouterGroup) {
	rg.GET("/ws", h.HandleConnections)
}
