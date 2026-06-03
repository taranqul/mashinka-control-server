package domain

import "fmt"

type RobotMotors struct {
	Left  int
	Right int
}

type Robot struct {
	Motors   RobotMotors
	Camera   int
	Interval int
}

func (r *Robot) GetStringState() string {
	return fmt.Sprintf("LEFT:%d,RIGHT:%d,CAM:%d,INTERVAL:%d", r.Motors.Left, r.Motors.Right, r.Camera, r.Interval)
}
