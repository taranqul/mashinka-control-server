package service

import (
	"sync"

	"go.uber.org/zap"

	"robot-control/internal/domain"
)

type RobotInstance struct {
	mu          sync.RWMutex
	state       domain.Robot
	VideoStream chan []byte
	claimed     bool
}

type RobotService struct {
	robots sync.Map
	logger *zap.Logger
}

func NewRobotService(logger *zap.Logger) *RobotService {
	if logger == nil {
		logger = zap.NewNop()
	}

	return &RobotService{
		logger: logger,
	}
}

func (s *RobotService) getOrCreateInstance(ip string) *RobotInstance {
	val, ok := s.robots.Load(ip)
	if ok {
		return val.(*RobotInstance)
	}

	newInstance := &RobotInstance{
		state: domain.Robot{
			Motors: domain.RobotMotors{
				Left:  0,
				Right: 0,
			},
			Camera:      1,
			CamInterval: 1000,
		},
		VideoStream: nil,
		claimed:     false,
	}

	actual, _ := s.robots.LoadOrStore(ip, newInstance)
	return actual.(*RobotInstance)
}

func (s *RobotService) GetRobotState(ip string) (domain.Robot, error) {
	instance := s.getOrCreateInstance(ip)

	instance.mu.RLock()
	defer instance.mu.RUnlock()

	return instance.state, nil
}

func (s *RobotService) ClaimRobot(ip string) (chan []byte, error) {
	val, ok := s.robots.Load(ip)
	if !ok {
		return nil, domain.ErrRobotDoesntExists
	}
	instance := val.(*RobotInstance)
	instance.mu.Lock()
	defer instance.mu.Unlock()

	if instance.claimed {
		return nil, domain.ErrRobotAlreadyClaimed
	}

	instance.claimed = true

	instance.VideoStream = make(chan []byte, 50)

	return instance.VideoStream, nil
}

func (s *RobotService) UnclaimRobot(ip string) error {
	instance := s.getOrCreateInstance(ip)

	instance.mu.Lock()
	defer instance.mu.Unlock()

	if !instance.claimed {
		return nil
	}

	instance.claimed = false

	if instance.VideoStream != nil {
		close(instance.VideoStream)
		instance.VideoStream = nil
	}

	instance.state.Motors.Left = 0
	instance.state.Motors.Right = 0

	return nil
}

func (s *RobotService) SetRobotState(ip string, state domain.RobotMotors) error {
	instance := s.getOrCreateInstance(ip)

	instance.mu.Lock()
	defer instance.mu.Unlock()

	instance.state.Motors = state
	return nil
}

func (s *RobotService) PushFrame(ip string, img []byte) {
	instance := s.getOrCreateInstance(ip)

	instance.mu.RLock()
	stream := instance.VideoStream
	claimed := instance.claimed
	instance.mu.RUnlock()

	if !claimed || stream == nil {
		s.logger.Warn("Frame dropped: robot stream is not active", zap.String("ip", ip), zap.Int("bytes", len(img)))
		return
	}

	select {
	case stream <- img:
	default:
		s.logger.Warn("Frame dropped: robot stream queue is full", zap.String("ip", ip), zap.Int("bytes", len(img)))
	}
}
