import http from "k6/http";
import { check, sleep } from "k6";

export const options = {
  vus: 100,       
  duration: "30s",
  thresholds: {
    http_req_duration: ["p(95)<500"],
    http_req_failed: ["rate<0.01"],
  },
};

export default function () {
  const payload = JSON.stringify({
    id: `${__VU}-${__ITER}`,
    camera_id: "C1",
    plate: "IR-123-A45",
    timestamp: new Date().toISOString(),
    location_km: Math.random() * 20,
    event_type: Math.random() > 0.5 ? "entry" : "exit",
  });

  const headers = { "Content-Type": "application/json" };
  const res = http.post("http://localhost:8080/event", payload, { headers });

  check(res, { "status 201": (r) => r.status === 201 });

  sleep(0.1);
}
