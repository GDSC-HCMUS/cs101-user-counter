// counter_load.js — a k6 LOAD TEST for the User Counter API.
//
// A load test answers a different question than unit/integration tests. Those
// ask "is the code CORRECT?". A load test asks "does the system stay FAST and
// RELIABLE when many users hit it at once?".
//
// Run it against a running counter server:
//   go run ./cmd/counter-server       # terminal 1  (the public :8080 server)
//   k6 run loadtest/counter_load.js   # terminal 2
//
// Point it elsewhere with:  k6 run -e BASE_URL=http://localhost:8080 ...

import http from "k6/http";
import { check, sleep } from "k6";
import { Trend } from "k6/metrics";

// A trailing slash is stripped so we never build "//api/counters": that double
// slash triggers a 301 redirect, and k6 downgrades the followed POST to a GET,
// which hits the wrong route and 404s (making "create -> 201" fail 100%).
const BASE_URL = (__ENV.BASE_URL || "http://localhost:8080").replace(/\/+$/, "");

// A custom metric so we can see the full counter lifecycle latency separately.
const lifecycleDuration = new Trend("counter_lifecycle_ms", true);

export const options = {
  // "stages" describe how many virtual users (VUs) are active over time.
  // We ramp up, hold, then ramp down — a classic load profile.
  stages: [
    { duration: "30s", target: 30 }, // warm up: 0 -> 30 users
    { duration: "1m", target: 30 },  // sustain: hold at 30 users
    { duration: "20s", target: 60 }, // ramp up: 30 -> 60 users
    { duration: "10s", target: 60 }, // sustain: 60 -> 60 users
    { duration: "30s", target: 20 }, // ramp down: 60 -> 20 users
    { duration: "20s", target: 20 }, // sustain: hold at 20 users
    { duration: "10s", target: 0 },  // cool down: 20 -> 0 users
  ],

  // Thresholds are PASS/FAIL criteria. If any fails, k6 exits non-zero — so you
  // can wire this into CI as a real gate ("don't ship if p95 > 500ms").
  thresholds: {
    http_req_failed: ["rate<0.01"],                 // <1% of requests may error
    http_req_duration: ["p(95)<500", "p(99)<1000"], // 95% under 500ms
    counter_lifecycle_ms: ["p(95)<800"],            // whole create->delete flow
  },
};

export default function () {
  const start = Date.now();

  // 1) CREATE a counter (let the server generate the id).
  const createRes = http.post(`${BASE_URL}/api/counters`, null);
  check(createRes, {
    "create -> 201": (r) => r.status === 201,
  });
  if (createRes.status !== 201) {
    sleep(1);
    return;
  }
  const id = createRes.json("id");

  // 2) INCREMENT it a few times, verifying the value climbs.
  for (let i = 1; i <= 5; i++) {
    const incRes = http.post(`${BASE_URL}/api/counters/${id}/increment`);
    check(incRes, {
      "increment -> 200": (r) => r.status === 200,
      "value is correct": (r) => r.json("value") === i,
    });
  }

  // 3) READ the current value.
  const getRes = http.get(`${BASE_URL}/api/counters/${id}`);
  check(getRes, {
    "get -> 200": (r) => r.status === 200,
    "value == 5": (r) => r.json("value") === 5,
  });

  // 4) DELETE it (clean up so the DB doesn't grow unbounded during the test).
  const delRes = http.del(`${BASE_URL}/api/counters/${id}`);
  check(delRes, { "delete -> 204": (r) => r.status === 204 });

  lifecycleDuration.add(Date.now() - start);

  // Simulate think-time between user actions.
  sleep(Math.random() * 0.5);
}
