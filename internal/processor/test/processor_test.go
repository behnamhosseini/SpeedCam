package test

import (
	"testing"
	"time"

	"speedcam/internal/model"
	"speedcam/internal/processor"
)

func TestCalculateAverageSpeed(t *testing.T) {
	entry := model.CameraEvent{
		Timestamp:  time.Now(),
		LocationKm: 10,
	}
	exit := model.CameraEvent{
		Timestamp:  entry.Timestamp.Add(10 * time.Minute),
		LocationKm: 25,
	}

	speed := processor.CalculateAverageSpeed(entry, exit)
	expected := 90.0 // 15 km / (10min = 1/6h) = 90 km/h
	if speed != expected {
		t.Fatalf("expected %.1f, got %.1f", expected, speed)
	}
}
