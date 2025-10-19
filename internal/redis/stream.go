package redis

import (
	"context"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

type Stream struct {
	client *goredis.Client
	name   string
}

func NewStream(addr, name string) *Stream {
	rdb := goredis.NewClient(&goredis.Options{
		Addr: addr,
	})
	return &Stream{client: rdb, name: name}
}

// Publish event to stream
func (s *Stream) Publish(ctx context.Context, values map[string]interface{}) error {
	return s.client.XAdd(ctx, &goredis.XAddArgs{
		Stream: s.name,
		Values: values,
	}).Err()
}

// Consume messages from stream
func (s *Stream) Consume(ctx context.Context, group, consumer string, count int) ([]goredis.XMessage, error) {
	res, err := s.client.XReadGroup(ctx, &goredis.XReadGroupArgs{
		Group:    group,
		Consumer: consumer,
		Streams:  []string{s.name, ">"},
		Count:    int64(count),
		Block:    5 * time.Second,
	}).Result()

	if err == goredis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if len(res) == 0 {
		return nil, nil
	}
	return res[0].Messages, nil
}

// Ack after processing
func (s *Stream) Ack(ctx context.Context, group string, ids ...string) error {
	return s.client.XAck(ctx, s.name, group, ids...).Err()
}

// Create group if not exists
func (s *Stream) CreateGroupIfNotExists(ctx context.Context, group string) {
	_ = s.client.XGroupCreateMkStream(ctx, s.name, group, "0").Err()
}
