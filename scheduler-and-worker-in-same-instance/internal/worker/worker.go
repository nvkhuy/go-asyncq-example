package worker

import (
	"log"

	"example/internal/tasks"

	"github.com/hibiken/asynq"
)

type Worker struct {
	server *asynq.Server
}

func NewWorker(redisAddr string) *Worker {
	srv := asynq.NewServer(
		asynq.RedisClientOpt{Addr: redisAddr},
		asynq.Config{
			Concurrency: 10,
			Queues: map[string]int{
				"v1": 10,
			},
		},
	)

	return &Worker{server: srv}
}

func (w *Worker) Start() {
	mux := asynq.NewServeMux()
	mux.HandleFunc(tasks.TypeHelloWorld, tasks.HandleHelloWorldTask)

	go func() {
		log.Println("Worker server started...")
		if err := w.server.Run(mux); err != nil {
			log.Fatalf("could not run worker server: %v", err)
		}
	}()
}

func (w *Worker) Stop() {
	log.Println("Stopping worker server…")
	w.server.Stop()
	log.Println("Worker shutdown complete.")
}
