# SpeedCam

![Go](https://img.shields.io/badge/Go-1.21-blue)
![Redis](https://img.shields.io/badge/Redis-7+-orange)
![License](https://img.shields.io/badge/License-MIT-green)

**An event-driven vehicle speed detection system using Golang and Redis Streams.**

---

## Table of Contents

* [Project Architecture](#project-architecture)
* [Features](#features)
* [Prerequisites](#prerequisites)
* [Setup](#setup)
* [Sample API Requests](#sample-api-requests)
* [Redis Streams Commands](#redis-streams-commands)
* [Testing and Load Test](#testing-and-load-test)
* [Worker Pool Design](#worker-pool-design)
* [Important Notes](#important-notes)
* [Future Improvements](#future-improvements)
* [License](#license)

---

## Project Architecture

```
[HTTP API] -> [Redis Stream: speed_events] -> [Consumer Group + Worker Pool] -> [Cache + Speed Calculation + Logging]
```

* **HTTP API**: receives `entry` and `exit` events
* **Redis Stream**: stores messages sequentially
* **Consumer Group**: multiple consumers process messages concurrently
* **Worker Pool**: parallel message processing
* **Cache**: temporarily stores entry info for speed calculation

---

## Features

* Event-driven architecture in Golang
* Parallel processing via Worker Pool
* Professional usage of Redis Streams & Consumer Groups
* Vehicle speed calculation and violation detection
* Temporary storage in Redis Cache
* Complete logging for debugging and monitoring

---

## Prerequisites

* Golang 1.21+
* Redis 7+

Dependencies:

* `github.com/redis/go-redis/v9`

---

## Setup

1. Clone the project:

```bash
git clone <repo-url>
cd speedcam
```

2. Start Redis:

```bash
redis-server
```

3. Run the API:

```bash
cd cmd/api
go run main.go
```

* API runs on `http://localhost:8080/event`

4. Run the Consumer:

```bash
cd cmd/speedcam
go run main.go
```

* Consumer reads and processes messages from Redis Stream

---

## Sample API Requests

### Entry event:

```bash
curl -X POST http://localhost:8080/event \
-H "Content-Type: application/json" \
-d '{
  "id": "test-1",
  "camera_id": "C1",
  "plate": "IR-123-A46",
  "timestamp": "2025-10-19T12:30:00Z",
  "location_km": 12.5,
  "event_type": "entry"
}'
```

### Exit event:

```bash
curl -X POST http://localhost:8080/event \
-H "Content-Type: application/json" \
-d '{
  "id": "test-1",
  "camera_id": "C2",
  "plate": "IR-123-A46",
  "timestamp": "2025-10-19T12:40:00Z",
  "location_km": 22.5,
  "event_type": "exit"
}'
```

---

## Redis Streams Commands

* **XADD**: add a message to the stream
* **XGROUP CREATE**: create a consumer group
* **XREADGROUP**: read messages from the group
* **XACK**: acknowledge processed message
* **XINFO GROUPS**: check group status and pending messages

---

## Testing and Load Test

* All messages are processed via Worker Pool
* Parallel processing with configurable number of workers
* Messages are acknowledged after processing
* Load tests can be performed with tools like **hey** or **k6**

---

## Worker Pool Design

* Dispatcher reads messages from Redis
* Worker Pool uses channels for parallel processing
* Each message is processed and acknowledged exactly once
* Logging is included for every event

---

## Important Notes

* **EventType must be `entry` or `exit`**
* Message order for a plate matters (can be handled via partitioning or locks)
* Consumer must ACK messages after processing to avoid pending state

---

## Future Improvements

* Dynamic scaling of Worker Pool
* Monitoring & metrics with Prometheus/Grafana
* Distributed deployment across multiple servers

---

## License

MIT License © 2025
