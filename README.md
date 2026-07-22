# User Counter — Testing & Feature Flags demo

A tiny but complete system built for a **GDSC / CS101** talk on how teams
**test their code** and **ship changes safely**. It is deliberately small so the
*testing* and *feature-flag* ideas stay front and center.

```
   User
    │
    ▼
┌──────────────┐    HTTP/JSON     ┌────────────────────┐    SQL     ┌──────────┐
│  Frontend    │ ───────────────► │  Backend API server │ ────────► │  SQLite  │
│  (web/, JS)  │ ◄─────────────── │   (Go, net/http)    │ ◄──────── │   (file) │
└──────────────┘                  └────────────────────┘           └──────────┘
```

The product is a **User Counter**: create a counter, increment it, read it,
delete it. On top of that sits a **feature flag** that changes one button's
color for a rolling percentage of users.

---

## Quick start

**Prerequisites:** [Go](https://go.dev/dl/) 1.22+. (For the load test only:
[k6](https://k6.io) — `brew install k6`.)

```bash
# 1. run the server
make run          # or: go run ./cmd/server

# 2. open the two pages
#    Counter app  ->  http://localhost:8080/
#    Dashboard    ->  http://localhost:8080/dashboard.html
```

The server seeds 10 demo users and a feature flag (ON at 30%) on first run.

```bash
make test          # run every test
make test-unit         # just the UNIT tests   (feature-flag logic)
make test-integration  # just the INTEGRATION tests (API + real SQLite)
make loadtest          # k6 LOAD test (server must be running)
make buckets           # print each demo user's flag bucket
make reset             # wipe the local DB for a fresh demo
```

---

## The three testing methods (what you'll present)

| Method | What it checks | In this repo | Run it |
|---|---|---|---|
| **Unit** | one pure function, in isolation, no I/O | [`internal/flags/flags_test.go`](internal/flags/flags_test.go) — tests `flags.Evaluate`: determinism, sticky-rollout, 0%/100% edges, distribution | `make test-unit` |
| **Integration** | many real parts together (HTTP + handlers + DB) | [`internal/api/api_test.go`](internal/api/api_test.go) — drives the real API against a real SQLite database | `make test-integration` |
| **Load** | speed & reliability under many concurrent users | [`loadtest/counter_load.js`](loadtest/counter_load.js) — k6 ramps virtual users, asserts latency/error thresholds | `make loadtest` |

> **Why unit-test the flag logic but integration-test the counters?**
> Feature-flag evaluation is *pure computation* — perfect for exhaustive, fast
> unit tests. Counter endpoints are *mostly database I/O* — there's little pure
> logic to isolate, so we verify them where it matters: as real HTTP calls
> hitting a real database. Matching the test type to the code is the lesson.

Full teaching notes: **[docs/section-4-testing-and-feature-flags.md](docs/section-4-testing-and-feature-flags.md)**

---

## The feature flag (Section 5 live demo)

The flag `new-button-color` decides whether a user sees the new (gradient) or
old (plain) Increment button. It uses **deterministic sticky bucketing**:

1. Each user id is hashed to a fixed **bucket** in `0–99`.
2. The feature is **ON** when `bucket < rolloutPercentage`.

That single rule gives us everything the demo needs:

- **~30% rollout** → the ~30 buckets below the line are on.
- **Ramp 30% → 60%** → only *adds* users; nobody who had it loses it (**sticky**).
- **Kill switch** (`enabled = false`) → everyone instantly back to old.

Step-by-step runbook: **[docs/section-5-demo-script.md](docs/section-5-demo-script.md)**

---

## Project structure

```
cmd/
  server/        main.go        – wires DB + API + static files, starts server
  buckets/       main.go        – CLI: print each user's flag bucket
internal/
  counter/       counter.go     – Counter type + SQLite store (CRUD)
  flags/         bucket.go      – deterministic hashing → bucket 0..99
                 flags.go       – Evaluate(): the PURE flag logic (unit-tested)
                 store.go       – flag config + evaluation logging + analytics
                 flags_test.go  – ★ UNIT TESTS
  db/            db.go          – open/migrate/seed SQLite
  api/           server.go      – routes + middleware
                 counters_handler.go, flags_handler.go
                 api_test.go    – ★ INTEGRATION TESTS
web/             index.html + app.js          – counter app (flagged button)
                 dashboard.html + dashboard.js – flag admin + analytics
                 bucket.js      – same hashing as Go, in the browser
                 styles.css, dashboard.css
loadtest/        counter_load.js – ★ k6 LOAD TEST
                 README.md
docs/            section-4-testing-and-feature-flags.md
                 section-5-demo-script.md
```

## API reference

| Method & path | Purpose |
|---|---|
| `POST /api/counters` | create a counter (`{"id":"alice"}` optional) |
| `GET /api/counters` | list all counters |
| `GET /api/counters/{id}` | read one counter |
| `POST /api/counters/{id}/increment` | +1 |
| `DELETE /api/counters/{id}` | delete |
| `GET /api/flags/{key}` | read flag config |
| `PUT /api/flags/{key}` | update `{enabled, rolloutPercentage}` |
| `GET /api/flags/{key}/evaluate?userId=…` | which variant a user gets (logged) |
| `GET /api/flags/{key}/analytics` | aggregated new/old split + recent evals |
