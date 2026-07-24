# User Counter — Testing & Feature Flags demo

A tiny demo system built for a **GDSC / CS101** talk on how teams **test their code** and **ship changes safely**.

```
   User
    │
    ▼
┌──────────────┐    HTTP/JSON     ┌───────────────────-─┐    SQL     ┌──────────┐
│  Frontend    │ ───────────────► │  Backend API server │ ────────►  │  SQLite  │
│  (web/, JS)  │ ◄─────────────── │   (Go, net/http)    │ ◄────────  │   (file) │
└──────────────┘                  └────────────────────-┘            └──────────┘
```

The product is a **User Counter**: create a counter, increment it, read it, delete it. On top of that sits a **feature flag** that changes one button's color for a rolling percentage of users.

---

## Quick start

**Prerequisites:** [Go](https://go.dev/dl/) 1.22+. (For the load test only:
[k6](https://k6.io) — `brew install k6`.)

The app runs as **two separate servers** that share one SQLite database — a
User Counter app and an admin-only feature-flag dashboard. Start each in its
own terminal:

```bash
# Terminal 1 — User Counter app  (what real users see)
make run-counter    # or: go run ./cmd/counter-server   ->  http://localhost:8080/

# Terminal 2 — ADMIN feature-flag dashboard  (internal / experimentation)
make run-flags      # or: go run ./cmd/flags-server      ->  http://localhost:8090/
```

(`make run` is an alias for `make run-counter`.).

> **Why two servers?** The **counter app** is what a real user sees: they sign in
> with a username, which becomes their counter id (and their feature-flag
> bucket). The **dashboard** is the admin / experimentation control plane. Splitting
> them onto two ports means the User Counter server exposes *no* flag-configuration
> endpoints at all and never serves the dashboard page — so an ordinary user
> simply cannot reach the rollout config, even by guessing the URL. The User Counter
> server can only *read* a flag decision (`GET /api/flags/{key}/evaluate`) to
> pick a button color; every change lives on the admin server. In production
> you'd keep the admin server on an internal network.

```bash
make test          # run every test
make test-unit         # just the UNIT tests   (id validation + feature-flag logic)
make test-integration  # just the INTEGRATION tests (API + real SQLite)
make loadtest          # k6 LOAD test (server must be running)
make buckets           # print each demo user's flag bucket
make reset             # wipe the local DB for a fresh demo
```

## Project structure

```
cmd/
  counter-server/ main.go       – User Counter server (:8080): counter API + evaluate + counter app
  flags-server/   main.go       – ADMIN server (:8090): flag config/analytics API + dashboard
  buckets/        main.go       – CLI: print each user's flag bucket
internal/
  counter/       counter.go     – Counter type + ValidateID + SQLite store (CRUD)
                 counter_test.go – ★ UNIT TESTS (pure id validation)
  flags/         bucket.go      – deterministic hashing → bucket 0..99
                 flags.go       – Evaluate(): PURE flag logic + targeting (unit-tested)
                 store.go       – flag config + evaluation logging + analytics
                 audit.go       – change history / restore + targeting helpers
                 flags_test.go  – ★ UNIT TESTS
  db/            db.go          – open/migrate/seed SQLite (shared by both servers)
  api/           server.go      – NewCounterServer / NewFlagsServer: the two route sets
                 counters_handler.go, flags_handler.go
                 api_test.go    – ★ INTEGRATION TESTS (incl. the server boundary)
web/
  counter/       index.html + app.js + styles.css      – User Counter frontend
  dashboard/     index.html + dashboard.js              – admin flag dashboard + analytics
                 dashboard.css + styles.css
                 bucket.js      – same hashing as Go, in the browser
loadtest/        counter_load.js – ★ k6 LOAD TEST (hits the counter server on :8080)
                 README.md
docs/            section-4-testing-and-feature-flags.md
                 section-5-demo-script.md
```

## API reference

The two servers own disjoint route sets (the only flag route on the User Counter server is the read-only `evaluate`). Anything absent from a server returns 404.

**User Counter server — `:8080`**

| Method & path | Purpose |
|---|---|
| `POST /api/counters` | create a counter (`{"id":"alice"}` optional; invalid id → 400) |
| `GET /api/counters/{id}` | read one counter |
| `POST /api/counters/{id}/increment` | +1 |
| `DELETE /api/counters/{id}` | delete |
| `GET /api/flags/{key}/evaluate?userId=…` | **read-only:** which variant a user gets (logged) |

**Admin flags server — `:8090`**

| Method & path | Purpose |
|---|---|
| `GET /api/counters` | list all counters (read-only; for the dashboard's bucket grid) |
| `GET /api/flags/{key}` | read flag config (incl. targeting lists) |
| `PUT /api/flags/{key}` | update `{enabled, rolloutPercentage, allowlist, blocklist, actor}` |
| `GET /api/flags/{key}/analytics` | aggregated new/old split + recent evals |
| `GET /api/flags/{key}/history` | audit log of config changes |
| `POST /api/flags/{key}/restore` | re-apply a past config (`{"version": id}`) |
