package model

import "time"

// Report represents a computed entry/exit pair for a single plate.
// It is produced by the consumer when an "exit" event arrives.
type Report struct {
	ID string `json:"id"`

	Plate string `json:"plate"`

	EntryCameraID string `json:"entry_camera_id"`
	ExitCameraID  string `json:"exit_camera_id"`

	EntryTimestamp time.Time `json:"entry_timestamp"`
	ExitTimestamp  time.Time `json:"exit_timestamp"`

	EntryLocationKm float64 `json:"entry_location_km"`
	ExitLocationKm  float64 `json:"exit_location_km"`

	AvgSpeedKmH float64 `json:"avg_speed_km_h"`
	IsOverspeed bool    `json:"is_overspeed"`

	ThresholdKmH float64   `json:"threshold_km_h"`
	ComputedAt  time.Time `json:"computed_at"`
}

