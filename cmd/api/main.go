package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"speedcam/internal/model"
	"speedcam/internal/redis"
	"time"
)

func main() {
	ctx := context.Background()
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6380"
	}
	stream := redis.NewStream(redisAddr, "speed_events")

	http.HandleFunc("/event", func(w http.ResponseWriter, r *http.Request) {
		var e model.CameraEvent
		if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
			http.Error(w, "invalid payload", http.StatusBadRequest)
			return
		}
		if e.Timestamp.IsZero() {
			e.Timestamp = time.Now()
		}
		if err := stream.Publish(ctx, map[string]interface{}{
			"id":          e.ID,
			"camera_id":   e.CameraID,
			"plate":       e.Plate,
			"timestamp":   e.Timestamp.Format(time.RFC3339Nano),
			"location_km": e.LocationKm,
			"event_type":  e.EventType,
		}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
	})

	log.Println("📡 server started at :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
