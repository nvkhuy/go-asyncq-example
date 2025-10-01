package tasks

import (
	"context"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
)

// HandleHelloWorldTask Handler for HelloWorld task
func HandleHelloWorldTask(ctx context.Context, t *asynq.Task) error {
	fmt.Println("Hello World! Task executed at", time.Now().Format(time.RFC3339))
	return nil
}
