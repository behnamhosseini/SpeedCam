package processor

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"time"

	"speedcam/internal/model"
	"speedcam/internal/store"
	internalredis "speedcam/internal/redis" // alias برای پکیج داخلی

	goredis "github.com/redis/go-redis/v9" // alias برای پکیج خارجی
)

const speedLimitKmH = 110.0

type Consumer struct {
	stream  *internalredis.Stream
	uiStream *internalredis.Stream
	group   string
	name    string
	cache   SpeedCache
	reports store.ReportStore
	workers int
}

func NewConsumer(stream *internalredis.Stream, uiStream *internalredis.Stream, group, name string, cache SpeedCache, reportStore store.ReportStore, workers int) *Consumer {
	return &Consumer{
		stream:  stream,
		uiStream: uiStream,
		group:   group,
		name:    name,
		cache:   cache,
		reports: reportStore,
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
	if v, ok := m.Values["location_km"]; ok {
		switch t := v.(type) {
		case string:
			if km, err := strconv.ParseFloat(t, 64); err == nil {
				e.LocationKm = km
			}
		case []byte:
			if km, err := strconv.ParseFloat(string(t), 64); err == nil {
				e.LocationKm = km
			}
		default:
			if km, err := strconv.ParseFloat(fmt.Sprint(t), 64); err == nil {
				e.LocationKm = km
			}
		}
	}
	if v, ok := m.Values["timestamp"]; ok {
		if t, err := time.Parse(time.RFC3339Nano, fmt.Sprint(v)); err == nil {
			e.Timestamp = t
		}
	}

	return e
}

func (c *Consumer) handleEvent(ctx context.Context, e model.CameraEvent) {
	switch e.EventType {
	case "entry":
		c.cache.SaveEntry(ctx, e.Plate, e)
		if c.uiStream != nil {
			_ = c.uiStream.Publish(ctx, map[string]interface{}{
				"id":          e.ID,
				"camera_id":   e.CameraID,
				"plate":       e.Plate,
				"timestamp":   e.Timestamp.Format(time.RFC3339Nano),
				"location_km": e.LocationKm,
				"event_type":  "entry",
			})
		}
	case "exit":
		entry, found := c.cache.GetEntry(ctx, e.Plate)
		if found {
			speed := CalculateAverageSpeed(entry, e)
			isOver := speed > speedLimitKmH

			if isOver {
				log.Printf("⚠️  Overspeeding: %s → %.1f km/h", e.Plate, speed)
			} else {
				log.Printf("✅ %s was within the speed limit: %.1f km/h", e.Plate, speed)
			}

			if c.reports != nil {
				_ = c.reports.Save(ctx, model.Report{
					ID: entry.ID + ":" + e.ID,
					Plate: e.Plate,
					EntryCameraID: entry.CameraID,
					ExitCameraID:  e.CameraID,
					EntryTimestamp: entry.Timestamp,
					ExitTimestamp:  e.Timestamp,
					EntryLocationKm: entry.LocationKm,
					ExitLocationKm:  e.LocationKm,
					AvgSpeedKmH:     speed,
					IsOverspeed:     isOver,
					ThresholdKmH:    speedLimitKmH,
				})
			}

			if c.uiStream != nil {
				_ = c.uiStream.Publish(ctx, map[string]interface{}{
					"id":                  e.ID,
					"camera_id":           e.CameraID,
					"plate":               e.Plate,
					"timestamp":           e.Timestamp.Format(time.RFC3339Nano),
					"location_km":         e.LocationKm,
					"event_type":          "exit",
					"entry_camera_id":     entry.CameraID,
					"report_id":           entry.ID + ":" + e.ID,
					"entry_timestamp":     entry.Timestamp.Format(time.RFC3339Nano),
					"entry_location_km":  entry.LocationKm,
					"avg_speed_km_h":      speed,
					"is_overspeed":        isOver,
					"threshold_km_h":     speedLimitKmH,
				})
			}

			c.cache.DeleteEntry(ctx, e.Plate)
		}
	}
}
