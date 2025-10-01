package tasks

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/hibiken/asynq"
)

// HandleHelloWorldTask Handler for HelloWorld task
func HandleHelloWorldTask(ctx context.Context, t *asynq.Task) error {
	if v := ctx.Value("asynq_task_info"); v != nil {
		if info, ok := v.(*asynq.TaskInfo); ok {
			log.Printf("Task ID=%s Type=%s Payload=%s", info.ID, t.Type(), t.Payload())
		}
	}
	fmt.Println("Hello World! Task executed at", time.Now().Format(time.RFC3339))
	time.Sleep(2 * time.Second)
	return nil
}
