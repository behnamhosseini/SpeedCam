package test

import (
	"context"
	"os"
	"testing"
	"time"

	"speedcam/internal/model"
	"speedcam/internal/processor"
)

func TestRedisCache(t *testing.T) {
	ctx := context.Background()
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6380"
	}
	cache := processor.NewRedisCache(redisAddr)

	entry := model.CameraEvent{
		Plate:      "IR123ABC",
		Timestamp:  time.Now(),
		LocationKm: 5,
		EventType:  "entry",
	}

	cache.SaveEntry(ctx, entry.Plate, entry)
	got, ok := cache.GetEntry(ctx, entry.Plate)
	if !ok {
		t.Fatal("expected entry found in Redis")
	}
	if got.Plate != entry.Plate {
		t.Fatalf("expected plate %s, got %s", entry.Plate, got.Plate)
	}

	cache.DeleteEntry(ctx, entry.Plate)
	_, ok = cache.GetEntry(ctx, entry.Plate)
	if ok {
		t.Fatal("expected entry to be deleted")
	}
}
