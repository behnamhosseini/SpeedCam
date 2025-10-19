package processor

import (
	"context"

	"speedcam/internal/model"
)

type SpeedCache interface {
	SaveEntry(ctx context.Context, plate string, event model.CameraEvent)
	GetEntry(ctx context.Context, plate string) (model.CameraEvent, bool)
	DeleteEntry(ctx context.Context, plate string)
}

type MemoryCache struct {
	data map[string]model.CameraEvent
}

func NewMemoryCache() *MemoryCache {
	return &MemoryCache{data: make(map[string]model.CameraEvent)}
}

func (m *MemoryCache) SaveEntry(ctx context.Context, plate string, event model.CameraEvent) {
	m.data[plate] = event
}

func (m *MemoryCache) GetEntry(ctx context.Context, plate string) (model.CameraEvent, bool) {
	val, ok := m.data[plate]
	return val, ok
}

func (m *MemoryCache) DeleteEntry(ctx context.Context, plate string) {
	delete(m.data, plate)
}

func CalculateAverageSpeed(entry, exit model.CameraEvent) float64 {
	distance := exit.LocationKm - entry.LocationKm
	duration := exit.Timestamp.Sub(entry.Timestamp).Hours()
	if duration <= 0 {
		return 0
	}
	return distance / duration
}
