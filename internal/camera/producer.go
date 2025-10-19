package camera

import (
	"context"
	"time"
	"math/rand"

	"speedcam/internal/model"
	"speedcam/internal/redis"
)

type Producer struct {
	stream *redis.Stream
}

func NewProducer(stream *redis.Stream) *Producer {
	return &Producer{stream: stream}
}

func (p *Producer) EmitRandomEvent(ctx context.Context) error {
	event := model.CameraEvent{
		ID:         randomID(),
		CameraID:   "C1",
		Plate:      "IR-123-A45",
		Timestamp:  time.Now(),
		LocationKm: 12.5,
		EventType:  "entry",
	}
	return p.stream.Publish(ctx, map[string]interface{}{
		"id": event.ID,
		"camera_id": event.CameraID,
		"plate": event.Plate,
		"timestamp": event.Timestamp.Format(time.RFC3339Nano),
		"location_km": event.LocationKm,
		"event_type": event.EventType,
	})
}

func randomID() string {
	return time.Now().Format("150405") + "-" + string(rune('A'+rand.Intn(26)))
}
