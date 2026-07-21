package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
	"speedcam/internal/model"
)

type ReportStore interface {
	Save(ctx context.Context, r model.Report) error
	Recent(ctx context.Context, limit int) ([]model.Report, error)
}

// Redis-backed report store (recent reports only).
// We store the newest reports at the head of a list and trim it.
type RedisReportStore struct {
	client *redis.Client
	key    string
	maxLen int64
}

func NewRedisReportStore(addr string, key string, maxLen int64) *RedisReportStore {
	if key == "" {
		key = "speedcam:reports"
	}
	if maxLen <= 0 {
		maxLen = 5000
	}

	return &RedisReportStore{
		client: redis.NewClient(&redis.Options{Addr: addr}),
		key:    key,
		maxLen: maxLen,
	}
}

func (s *RedisReportStore) Save(ctx context.Context, r model.Report) error {
	r.ComputedAt = time.Now().UTC()
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}

	// LPUSH so index 0 is newest.
	if err := s.client.LPush(ctx, s.key, b).Err(); err != nil {
		return err
	}
	return s.client.LTrim(ctx, s.key, 0, s.maxLen-1).Err()
}

func (s *RedisReportStore) Recent(ctx context.Context, limit int) ([]model.Report, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 1000 {
		limit = 1000
	}

	vals, err := s.client.LRange(ctx, s.key, 0, int64(limit-1)).Result()
	if err != nil {
		return nil, err
	}

	out := make([]model.Report, 0, len(vals))
	for _, raw := range vals {
		var r model.Report
		if err := json.Unmarshal([]byte(raw), &r); err == nil {
			out = append(out, r)
		}
	}

	return out, nil
}

