package redis

import (
	"context"
	"fmt"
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

// ReadRecent reads the latest N entries from the stream (most recent first).
// Uses XREVRANGE to avoid scanning from the beginning.
func (s *Stream) ReadRecent(ctx context.Context, count int) ([]goredis.XMessage, error) {
	// XREVRANGE stream + - COUNT <count>
	// "+" means the latest entry as the upper bound, "-" means the earliest as the lower bound.
	// Redis returns: [[id, [field, value, ...]], ...]
	raw, err := s.client.Do(ctx, "XREVRANGE", s.name, "+", "-", "COUNT", count).Result()
	if err != nil {
		return nil, err
	}
	if raw == nil {
		return []goredis.XMessage{}, nil
	}

	entries, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected XREVRANGE reply type: %T", raw)
	}

	out := make([]goredis.XMessage, 0, len(entries))
	for _, e := range entries {
		pair, ok := e.([]interface{})
		if !ok || len(pair) < 2 {
			continue
		}

		id, _ := pair[0].(string)
		values := make(map[string]interface{})

		switch fields := pair[1].(type) {
		case []interface{}:
			// fields: [field1, value1, field2, value2, ...]
			for i := 0; i+1 < len(fields); i += 2 {
				k, _ := fields[i].(string)
				values[k] = fields[i+1]
			}
		case map[string]interface{}:
			for k, v := range fields {
				values[k] = v
			}
		default:
			// If parsing fails, still return the message with empty values.
		}

		out = append(out, goredis.XMessage{
			ID:     id,
			Values: values,
		})
	}

	return out, nil
}

// Ack after processing
func (s *Stream) Ack(ctx context.Context, group string, ids ...string) error {
	return s.client.XAck(ctx, s.name, group, ids...).Err()
}

// Create group if not exists
func (s *Stream) CreateGroupIfNotExists(ctx context.Context, group string) {
	_ = s.client.XGroupCreateMkStream(ctx, s.name, group, "0").Err()
}
