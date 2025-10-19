package main

import (
	"context"
	"log"
	"os"

	"speedcam/internal/processor"
	"speedcam/internal/redis"
)

func main() {
	ctx := context.Background()
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6380"
	}

	stream := redis.NewStream(redisAddr, "speed_events")
	stream.CreateGroupIfNotExists(ctx, "speed_group")

	cache := processor.NewRedisCache(redisAddr)
	consumer := processor.NewConsumer(stream, "speed_group", "consumer1", cache, 5)

	log.Println("📡 Consumer started")
	consumer.Listen(ctx)
}
