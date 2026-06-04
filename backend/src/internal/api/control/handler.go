package control

import (
	"context"

	"github.com/coder/websocket"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"robot-control/internal/domain"
)

const (
	CmdStop     byte = 0
	CmdForward  byte = 1
	CmdBackward byte = 2
	CmdLeft     byte = 3
	CmdRight    byte = 4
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

func (h *ControlHandler) mapCommandToDomain(cmd byte) domain.RobotMotors {
	var left, right int

	switch cmd {
	case CmdForward:
		left, right = 1, 1
	case CmdBackward:
		left, right = -1, -1
	case CmdLeft:
		left, right = -1, 1 // Разворот на месте (левое назад, правое вперед)
	case CmdRight:
		left, right = 1, -1 // Разворот на месте (левое вперед, правое назад)
	case CmdStop:
		left, right = 0, 0
	}

	return domain.RobotMotors{
		Left:  left,
		Right: right,
	}
}

func (h *ControlHandler) HandleConnections(c *gin.Context) {
	header := c.Query("esp_ip")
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
		var lastCommand byte = CmdStop

		for {
			select {
			case <-ctx.Done():
				return
			case data := <-clientIncomingChan:
				if len(data) != 1 {
					h.logger.Warn("Некорректный размер команды", zap.Int("len", len(data)))
					continue
				}

				cmd := data[0]

				if cmd > CmdRight {
					h.logger.Warn("Получена неизвестная команда", zap.Uint8("cmd", cmd))
					continue
				}

				if cmd == lastCommand {
					continue
				}

				robotState := h.mapCommandToDomain(cmd)
				err := h.service.SetRobotState(header, robotState)
				if err != nil {
					h.logger.Error("Сервис не смог применить команду", zap.Error(err))
					continue
				}

				lastCommand = cmd
				h.logger.Debug("Успешная команда - ", zap.Uint8("cmd", cmd))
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
