package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/wess-os/golang_ai_worker/internal/database"
	"github.com/wess-os/golang_ai_worker/internal/processor"
	"github.com/wess-os/golang_ai_worker/internal/queue"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found.")
	}

	db, err := database.Connect()
	if err != nil {
		log.Fatalf("Error on database connection: %v", err)
	}
	defer db.Close()

	redisClient, err := queue.Connect()
	if err != nil {
		log.Fatalf("Error on redis connection: %v", err)
	}
	defer redisClient.Close()

	taskChan := make(chan processor.Task, 100)

	processor.StartPool(db, 5, taskChan)

	go queue.StartConsumer(redisClient, "ai_tasks_queue", taskChan)

	log.Println("Worker running.")

	stopChan := make(chan os.Signal, 1)
	signal.Notify(stopChan, os.Interrupt, syscall.SIGTERM)

	<-stopChan

	log.Println("\nWorker stopped.")
}
