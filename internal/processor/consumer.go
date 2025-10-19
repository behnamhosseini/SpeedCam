package processor

import (
	"context"
	"log"
	"strconv"
	"time"

	"speedcam/internal/model"
	internalredis "speedcam/internal/redis" // alias برای پکیج داخلی

	goredis "github.com/redis/go-redis/v9" // alias برای پکیج خارجی
)

type Consumer struct {
	stream  *internalredis.Stream
	group   string
	name    string
	cache   SpeedCache
	workers int
}

func NewConsumer(stream *internalredis.Stream, group, name string, cache SpeedCache, workers int) *Consumer {
	return &Consumer{
		stream:  stream,
		group:   group,
		name:    name,
		cache:   cache,
		workers: workers,
	}
}

func (c *Consumer) Listen(ctx context.Context) {
	msgCh := make(chan goredis.XMessage, 100) // channel برای dispatcher → workers

	// ساخت worker ها
	for i := 0; i < c.workers; i++ {
		go c.worker(ctx, msgCh, i)
	}

	// dispatcher اصلی
	for {
		msgs, err := c.stream.Consume(ctx, c.group, c.name, 10)
		if err != nil {
			log.Println("consume error:", err)
			continue
		}
		for _, m := range msgs {
			select {
			case msgCh <- m: // پیام به یکی از workers میره
			case <-ctx.Done():
				return
			}
		}
	}
}

func (c *Consumer) worker(ctx context.Context, msgCh <-chan goredis.XMessage, id int) {
	for m := range msgCh {
		event := parseMessage(m)
		if event == nil {
			continue
		}
		log.Printf("Worker-%d processing event: %+v", id, event)
		c.handleEvent(ctx, *event)
		_ = c.stream.Ack(ctx, c.group, m.ID)
	}
}

func parseMessage(m goredis.XMessage) *model.CameraEvent {
	e := &model.CameraEvent{}

	if v, ok := m.Values["id"].(string); ok {
		e.ID = v
	}
	if v, ok := m.Values["camera_id"].(string); ok {
		e.CameraID = v
	}
	if v, ok := m.Values["plate"].(string); ok {
		e.Plate = v
	}
	if v, ok := m.Values["event_type"].(string); ok {
		e.EventType = v
	}
	if v, ok := m.Values["location_km"].(string); ok {
		if km, err := strconv.ParseFloat(v, 64); err == nil {
			e.LocationKm = km
		}
	}
	if v, ok := m.Values["timestamp"].(string); ok {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			e.Timestamp = t
		}
	}

	return e
}

func (c *Consumer) handleEvent(ctx context.Context, e model.CameraEvent) {
	switch e.EventType {
	case "entry":
		c.cache.SaveEntry(ctx, e.Plate, e)
	case "exit":
		entry, found := c.cache.GetEntry(ctx, e.Plate)
		if found {
			speed := CalculateAverageSpeed(entry, e)
			if speed > 110 {
				log.Printf("⚠️  Overspeeding: %s → %.1f km/h", e.Plate, speed)
			} else {
				log.Printf("✅ %s was within the speed limit: %.1f km/h", e.Plate, speed)
			}
			c.cache.DeleteEntry(ctx, e.Plate)
		}
	}
}
