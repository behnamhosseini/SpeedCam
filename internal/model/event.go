package model

import "time"

type CameraEvent struct {
	ID         string    `json:"id"`
	CameraID   string    `json:"camera_id"`
	Plate      string    `json:"plate"`
	Timestamp  time.Time `json:"timestamp"`
	LocationKm float64   `json:"location_km"`
	EventType  string    `json:"event_type"` // "entry" | "exit" | "speed"
}