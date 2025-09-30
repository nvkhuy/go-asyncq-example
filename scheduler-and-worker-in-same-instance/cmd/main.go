package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"example/internal/scheduler"
	"example/internal/tasks"
	"example/internal/worker"

	"github.com/hibiken/asynq"
)

func main() {
	//redisAddr := "localhost:6379"
	redisAddr := "redis:6379"

	// Start scheduler and worker
	s := scheduler.NewScheduler(redisAddr)
	w := worker.NewWorker(redisAddr)
	defer func() {
		s.Stop()
		w.Stop()
	}()
	s.Start()
	w.Start()

	// Asynq client to enqueue tasks
	client := asynq.NewClient(asynq.RedisClientOpt{Addr: redisAddr})
	defer client.Close()

	// Simple REST handler
	http.HandleFunc("/enqueue", func(wr http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(wr, "Only POST allowed", http.StatusMethodNotAllowed)
			return
		}
		task := tasks.NewHelloWorldTask()
		info, err := client.Enqueue(task)
		if err != nil {
			http.Error(wr, "Failed to enqueue task: "+err.Error(), http.StatusInternalServerError)
			return
		}
		fmt.Fprintf(wr, "Enqueued task with ID: %s\n", info.ID)
	})

	// Start HTTP server
	go func() {
		log.Println("HTTP server started on :8080")
		if err := http.ListenAndServe(":8080", nil); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server error: %v", err)
		}
	}()

	// Wait for signal to shut down
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit
	log.Println("Shutting down gracefully...")
}
