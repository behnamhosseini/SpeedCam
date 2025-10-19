package test

import (
	"testing"
	"time"

	"speedcam/internal/model"
	"speedcam/internal/processor"
)

func BenchmarkCalculateAverageSpeed(b *testing.B) {
	entry := model.CameraEvent{
		Timestamp:  time.Now(),
		LocationKm: 0,
	}
	exit := model.CameraEvent{
		Timestamp:  entry.Timestamp.Add(5 * time.Minute),
		LocationKm: 10,
	}

	for i := 0; i < b.N; i++ {
		_ = processor.CalculateAverageSpeed(entry, exit)
	}
}
