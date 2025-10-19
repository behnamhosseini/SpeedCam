package processor

import (
	"context"
	"encoding/json"
	"time"

	"speedcam/internal/model"

	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	client *redis.Client
}

func NewRedisCache(addr string) *RedisCache {
	rdb := redis.NewClient(&redis.Options{Addr: addr})
	return &RedisCache{client: rdb}
}

func (r *RedisCache) SaveEntry(ctx context.Context, plate string, event model.CameraEvent) {
	data, _ := json.Marshal(event)
	_ = r.client.Set(ctx, "entry:"+plate, data, 10*time.Minute).Err()
}

func (r *RedisCache) GetEntry(ctx context.Context, plate string) (model.CameraEvent, bool) {
	val, err := r.client.Get(ctx, "entry:"+plate).Result()
	if err != nil {
		return model.CameraEvent{}, false
	}
	var e model.CameraEvent
	if err := json.Unmarshal([]byte(val), &e); err != nil {
		return model.CameraEvent{}, false
	}
	return e, true
}

func (r *RedisCache) DeleteEntry(ctx context.Context, plate string) {
	_ = r.client.Del(ctx, "entry:"+plate).Err()
}
