package repository

import (
	"go.uber.org/zap"

	"robot-control/internal/domain"
)

type RobotRepository struct {
	robots map[string]*domain.Robot
	logger *zap.Logger
}

func NewRobotRepository(logger *zap.Logger) *RobotRepository {

	return &RobotRepository{
		robots: make(map[string]*domain.Robot),
		logger: logger,
	}
}

func (r *RobotRepository) CreateRobotOrGet(ip string) *domain.Robot {
	robot, exists := r.robots[ip]
	if !exists {
		robot = &domain.Robot{
			Motors:      domain.RobotMotors{Left: 0, Right: 0},
			Camera:      0,
			CamInterval: 1000,
			Claimed:     false,
			CameraFeed:  nil,
		}
		r.robots[ip] = robot
		r.logger.Debug("Создан новый робот для IP", zap.String("IP", ip))
	}
	return robot
}
