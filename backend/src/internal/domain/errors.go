package domain

import "errors"

var ErrRobotAlreadyClaimed = errors.New("robot is already controlled by another client")
var ErrRobotDoesntExists = errors.New("robot doesnt exists")
