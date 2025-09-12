package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"example/internal/scheduler"
	"example/internal/worker"
)

func main() {
	redisAddr := "localhost:6379"

	// Start scheduler + worker
	s := scheduler.NewScheduler(redisAddr)
	w := worker.NewWorker(redisAddr)

	s.Start()
	w.Start()

	// Wait for signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit
	log.Println("Shutting down gracefully...")
}
