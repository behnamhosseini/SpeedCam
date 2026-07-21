package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"speedcam/internal/model"
	"speedcam/internal/redis"
	"speedcam/internal/store"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

func main() {
	ctx := context.Background()
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6380"
	}
	eventStream := redis.NewStream(redisAddr, "speed_events")
	uiStream := redis.NewStream(redisAddr, "speed_ui_events")
	reportStore := store.NewRedisReportStore(redisAddr, "speedcam:reports", 5000)

	withCORS := func(w http.ResponseWriter, r *http.Request) bool {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return false
		}
		return true
	}

	http.HandleFunc("/event", func(w http.ResponseWriter, r *http.Request) {
		if !withCORS(w, r) {
			return
		}
		var e model.CameraEvent
		if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
			http.Error(w, "invalid payload", http.StatusBadRequest)
			return
		}
		if e.Timestamp.IsZero() {
			e.Timestamp = time.Now()
		}
		if err := eventStream.Publish(ctx, map[string]interface{}{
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

	// Meta data for rendering GeoJSON streets and camera points.
	http.HandleFunc("/meta", func(w http.ResponseWriter, r *http.Request) {
		if !withCORS(w, r) {
			return
		}
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		streetsPath := "config/streets.geojson"
		camerasPath := "config/cameras.geojson"

		streetsRaw, err := os.ReadFile(streetsPath)
		if err != nil {
			http.Error(w, fmt.Sprintf("missing %s: %v", streetsPath, err), http.StatusNotFound)
			return
		}
		camerasRaw, err := os.ReadFile(camerasPath)
		if err != nil {
			http.Error(w, fmt.Sprintf("missing %s: %v", camerasPath, err), http.StatusNotFound)
			return
		}

		resp := map[string]json.RawMessage{
			"streets":  json.RawMessage(streetsRaw),
			"cameras":  json.RawMessage(camerasRaw),
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	})

	// Recent raw entry/exit events for history panels.
	http.HandleFunc("/events/recent", func(w http.ResponseWriter, r *http.Request) {
		if !withCORS(w, r) {
			return
		}
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		limit := 100
		if s := r.URL.Query().Get("limit"); s != "" {
			if v, err := strconv.Atoi(s); err == nil && v > 0 {
				limit = v
			}
		}
		if limit > 1000 {
			limit = 1000
		}

		msgs, err := eventStream.ReadRecent(ctx, limit)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		events := make([]model.CameraEvent, 0, len(msgs))
		for _, m := range msgs {
			if e := parseCameraEventFromXMessage(m); e != nil {
				events = append(events, *e)
			}
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"events": events})
	})

	// SSE endpoint for live UI events (entry/exit + derived report fields).
	http.HandleFunc("/events/stream", func(w http.ResponseWriter, r *http.Request) {
		if !withCORS(w, r) {
			return
		}
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")

		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}

		// NOTE: SSE clients are backed by Redis consumer groups, so multiple tabs may split events.
		// For most dashboards, there will be a single active client.
		consumerName := fmt.Sprintf("ui-%d", time.Now().UnixNano())
		uiStream.CreateGroupIfNotExists(ctx, "ui_group")

		for {
			select {
			case <-r.Context().Done():
				return
			default:
			}

			msgs, err := uiStream.Consume(r.Context(), "ui_group", consumerName, 10)
			if err != nil {
				// Push error to client and end stream.
				_, _ = fmt.Fprintf(w, "event: error\ndata: %q\n\n", err.Error())
				flusher.Flush()
				return
			}

			for _, m := range msgs {
				payload := map[string]any{
					"id": m.ID,
				}
				for k, v := range m.Values {
					switch t := v.(type) {
					case []byte:
						payload[k] = string(t)
					default:
						payload[k] = v
					}
				}
				data, _ := json.Marshal(payload)

				_, _ = fmt.Fprintf(w, "data: %s\n\n", string(data))
				flusher.Flush()
			}
		}
	})

	// Recent computed reports (placeholder until consumer saves reports).
	http.HandleFunc("/reports/recent", func(w http.ResponseWriter, r *http.Request) {
		if !withCORS(w, r) {
			return
		}
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		limit := 50
		if s := r.URL.Query().Get("limit"); s != "" {
			if v, err := strconv.Atoi(s); err == nil && v > 0 {
				limit = v
			}
		}
		if limit > 200 {
			limit = 200
		}

		reports, err := reportStore.Recent(ctx, limit)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"reports": reports})
	})

	log.Println("📡 server started at :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func parseCameraEventFromXMessage(m goredis.XMessage) *model.CameraEvent {
	e := &model.CameraEvent{}

	if v, ok := m.Values["id"].(string); ok {
		e.ID = v
	} else if v, ok := m.Values["id"].([]byte); ok {
		e.ID = string(v)
	}

	if v, ok := m.Values["camera_id"].(string); ok {
		e.CameraID = v
	} else if v, ok := m.Values["camera_id"].([]byte); ok {
		e.CameraID = string(v)
	}

	if v, ok := m.Values["plate"].(string); ok {
		e.Plate = v
	} else if v, ok := m.Values["plate"].([]byte); ok {
		e.Plate = string(v)
	}

	if v, ok := m.Values["event_type"].(string); ok {
		e.EventType = v
	} else if v, ok := m.Values["event_type"].([]byte); ok {
		e.EventType = string(v)
	}

	// location_km is expected to be a string in Redis; producer/API may have sent float64.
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
		switch t := v.(type) {
		case string:
			if ts, err := time.Parse(time.RFC3339, t); err == nil {
				e.Timestamp = ts
			}
		case []byte:
			if ts, err := time.Parse(time.RFC3339, string(t)); err == nil {
				e.Timestamp = ts
			}
		default:
			if ts, err := time.Parse(time.RFC3339, fmt.Sprint(t)); err == nil {
				e.Timestamp = ts
			}
		}
	}

	// Minimal validity check: must have plate, event_type, and timestamp.
	if e.Plate == "" || e.EventType == "" || e.Timestamp.IsZero() {
		return nil
	}
	return e
}
