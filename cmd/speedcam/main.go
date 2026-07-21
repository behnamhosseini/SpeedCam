package main

import (
	"context"
	"log"
	"os"

	"speedcam/internal/processor"
	"speedcam/internal/redis"
	"speedcam/internal/store"
)

func main() {
	ctx := context.Background()
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6380"
	}

	stream := redis.NewStream(redisAddr, "speed_events")
	stream.CreateGroupIfNotExists(ctx, "speed_group")

	uiStream := redis.NewStream(redisAddr, "speed_ui_events")

	cache := processor.NewRedisCache(redisAddr)
	reportStore := store.NewRedisReportStore(redisAddr, "speedcam:reports", 5000)
	consumer := processor.NewConsumer(stream, uiStream, "speed_group", "consumer1", cache, reportStore, 5)

	log.Println("📡 Consumer started")
	consumer.Listen(ctx)
}
