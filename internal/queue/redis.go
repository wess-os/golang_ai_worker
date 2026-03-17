package queue

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/redis/go-redis/v9"
)

var Ctx = context.Background()

func Connect() (*redis.Client, error) {
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6380"
	}

	client := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})

	_, err := client.Ping(Ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("error on redis connection: %w", err)
	}

	log.Println("Connected to redis")
	return client, nil
}
