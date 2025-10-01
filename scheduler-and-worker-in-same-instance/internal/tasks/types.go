package tasks

import (
	"github.com/hibiken/asynq"
)

const (
	TypeHelloWorld = "hello:world"
)

// NewHelloWorldTask creates a new task payload
func NewHelloWorldTask() *asynq.Task {
	return asynq.NewTask(TypeHelloWorld, nil, asynq.MaxRetry(0), asynq.Queue("v1"))
}
