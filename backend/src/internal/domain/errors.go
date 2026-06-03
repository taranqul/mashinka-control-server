package domain

import "errors"

var ErrRobotAlreadyClaimed = errors.New("robot is already controlled by another client")
