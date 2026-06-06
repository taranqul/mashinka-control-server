package domain

import (
	"fmt"
	"sync"
)

type RobotMotors struct {
	Left  int
	Right int
}

type Robot struct {
	Motors      RobotMotors
	Camera      int
	CamInterval int
	Claimed     bool
	CameraFeed  chan []byte
	mu          sync.RWMutex
}

func (r *Robot) GetStringState() string {
	return fmt.Sprintf("LEFT:%d,RIGHT:%d,CAM:%d,INTERVAL:%d", r.Motors.Left, r.Motors.Right, r.Camera, r.CamInterval)
}

type RobotOwnership struct {
	robot   *Robot
	Updates chan []byte
}
