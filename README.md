# SpeedCam

![Go](https://img.shields.io/badge/Go-1.25-blue)
![Redis](https://img.shields.io/badge/Redis-7+-orange)
![Vue](https://img.shields.io/badge/Vue-3-green)
![License](https://img.shields.io/badge/License-MIT-green)

**An event-driven vehicle speed detection system with a live animated Vue dashboard.**

---

## Table of Contents

* [Project Architecture](#project-architecture)
* [Features](#features)
* [Prerequisites](#prerequisites)
* [Quick Start (Docker + Vue)](#quick-start-docker--vue)
* [API Endpoints](#api-endpoints)
* [Sample API Requests](#sample-api-requests)
* [GeoJSON Config](#geojson-config)
* [Redis Streams](#redis-streams)
* [Testing and Load Test](#testing-and-load-test)
* [Worker Pool Design](#worker-pool-design)
* [Important Notes](#important-notes)
* [Future Improvements](#future-improvements)
* [License](#license)

---

## Project Architecture

```
[HTTP API] -> [Redis Stream: speed_events]
                     |
                     v
           [Consumer + Worker Pool]
                     |
      +--------------+--------------+
      |                             |
      v                             v
[speed_ui_events]            [Redis reports list]
      |                             |
      v                             v
[SSE /events/stream]         [GET /reports/recent]
      |
      v
[Vue Dashboard: map + cars + reports]
```

* **HTTP API**: receives `entry` / `exit` events and serves meta, history, reports, and SSE
* **Redis Stream `speed_events`**: raw detection events
* **Consumer group + worker pool**: pairs entry/exit, calculates speed, detects overspeed
* **Redis Stream `speed_ui_events`**: live UI events for the dashboard
* **Report store**: recent computed speed reports in Redis
* **Vue app (`web/`)**: animated 2D map of streets, cameras, cars + event/report panels

---

## Features

* Event-driven architecture in Golang
* Parallel processing via worker pool
* Redis Streams & consumer groups
* Vehicle speed calculation and overspeed detection
* Live Vue dashboard:
  * streets from GeoJSON
  * camera positions on the route
  * animated cars moving by `location_km`
  * live updates over SSE
  * event history + reports panel
* Temporary entry cache in Redis
* Logging for debugging and monitoring

---

## Prerequisites

* Docker + Docker Compose (recommended)
* Node.js 18+ (for the Vue dashboard)
* Optional for local Go runs: Go 1.25+, Redis 7+

---

## Quick Start (Docker + Vue)

### 1) Start backend (Redis + API + consumer)

```bash
cd SpeedCam
docker compose up --build
```

Services:

* Redis: `localhost:6380`
* API: `http://localhost:8080`
* Consumer: processes events and writes UI/report data

### 2) Start the Vue dashboard

```bash
cd web
npm install
npm run dev
```

Open the URL Vite prints (usually `http://localhost:5173`).

### 3) Send a sample entry + exit

Use the same `plate` for both events so speed can be calculated:

```bash
curl -X POST http://localhost:8080/event \
  -H "Content-Type: application/json" \
  -d '{
    "id": "1",
    "camera_id": "C1",
    "plate": "IR-123-A46",
    "timestamp": "2026-07-21T10:00:00Z",
    "location_km": 12.5,
    "event_type": "entry"
  }'

curl -X POST http://localhost:8080/event \
  -H "Content-Type: application/json" \
  -d '{
    "id": "2",
    "camera_id": "C2",
    "plate": "IR-123-A46",
    "timestamp": "2026-07-21T10:05:00Z",
    "location_km": 18.0,
    "event_type": "exit"
  }'
```

You should see the car animate on the map and a report appear in the side panel.

### Run without Docker (optional)

```bash
# Terminal 1: Redis on 6380 (or set REDIS_ADDR)
# Terminal 2:
cd cmd/api && go run .

# Terminal 3:
cd cmd/speedcam && go run .

# Terminal 4:
cd web && npm run dev
```

---

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/event` | Publish an entry/exit camera event |
| `GET` | `/meta` | Streets + cameras GeoJSON for the map |
| `GET` | `/events/recent?limit=100` | Recent raw events |
| `GET` | `/events/stream` | SSE live UI events |
| `GET` | `/reports/recent?limit=50` | Recent computed speed reports |

CORS is enabled for local Vue development (`http://localhost:5173`).

---

## Sample API Requests

### Entry event

```bash
curl -X POST http://localhost:8080/event \
-H "Content-Type: application/json" \
-d '{
  "id": "test-1",
  "camera_id": "C1",
  "plate": "IR-123-A46",
  "timestamp": "2026-07-21T12:30:00Z",
  "location_km": 12.5,
  "event_type": "entry"
}'
```

### Exit event

```bash
curl -X POST http://localhost:8080/event \
-H "Content-Type: application/json" \
-d '{
  "id": "test-2",
  "camera_id": "C2",
  "plate": "IR-123-A46",
  "timestamp": "2026-07-21T12:40:00Z",
  "location_km": 18.0,
  "event_type": "exit"
}'
```

---

## GeoJSON Config

Map layout is loaded from:

* `config/streets.geojson` — route LineString(s)
* `config/cameras.geojson` — camera Point(s) with `camera_id` + `chainage_km`

`location_km` on events is treated as chainage along the street polyline.
Replace these files with your real road/camera geometry to match your site.

---

## Redis Streams

* Stream `speed_events`: raw camera events (`XADD` via API)
* Stream `speed_ui_events`: live dashboard events published by the consumer
* Consumer group `speed_group` for processing
* Consumer group `ui_group` for SSE clients

Useful Redis commands:

* `XADD`, `XGROUP CREATE`, `XREADGROUP`, `XACK`, `XINFO GROUPS`, `XREVRANGE`

---

## Testing and Load Test

* Messages are processed via the worker pool and ACKed after handling
* Use `hey` or `k6` against `POST /event`
* Example script: `load-test.js`

```bash
k6 run load-test.js
```

---

## Worker Pool Design

* Dispatcher reads messages from Redis
* Workers process messages in parallel through a channel
* Each message is processed and acknowledged once
* Logging is included for every event

---

## Important Notes

* `event_type` must be `entry` or `exit`
* Entry and exit must use the **same plate** to compute speed
* Overspeed threshold defaults to **110 km/h**
* Consumer must ACK messages after processing
* For animation, `location_km` should align with street chainage in GeoJSON

---

## Future Improvements

* Dynamic scaling of the worker pool
* Monitoring & metrics with Prometheus/Grafana
* Distributed deployment across multiple servers
* Richer map basemap (Leaflet/MapLibre) with real lat/lng GeoJSON

---

## License

MIT License © 2025
