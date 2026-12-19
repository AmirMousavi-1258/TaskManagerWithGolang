package main

import (
	"errors"
)

var (
	ErrTaskNotFound = errors.New("task not found")
	ErrInvalidTitle = errors.New("invalid task title")
	ErrInvaildID    = errors.New("invalid task id")
)
