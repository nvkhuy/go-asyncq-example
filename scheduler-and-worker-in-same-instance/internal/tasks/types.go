package tasks

import (
	"time"

	"github.com/hibiken/asynq"
)

const (
	TypeHelloWorld = "hello:world"
)

// NewHelloWorldTask creates a new task payload
func NewHelloWorldTask() *asynq.Task {
	return asynq.NewTask(TypeHelloWorld, nil, asynq.Unique(10*time.Second))
}
