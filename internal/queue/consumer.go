package queue

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/wess-os/golang_ai_worker/internal/processor"
)

func StartConsumer(client *redis.Client, queueName string, taskChan chan<- processor.Task) {
	log.Printf("Consummer started. Waiting for tasks in queue: '%s'...", queueName)

	for {
		result, err := client.BLPop(context.Background(), 0, queueName).Result()
		if err != nil {
			log.Printf("Error on BLPop: %v", err)
			time.Sleep(2 * time.Second)
			continue
		}

		taskPayload := result[1]

		var task processor.Task
		err = json.Unmarshal([]byte(taskPayload), &task)
		if err != nil {
			log.Printf("Error on Unmarshal: %v. Payload: %s", err, taskPayload)
			continue
		}

		taskChan <- task
	}
}
