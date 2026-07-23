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

The app runs as **two separate servers** that share one SQLite database — a
public counter app and an admin-only feature-flag dashboard. Start each in its
own terminal:

```bash
# Terminal 1 — PUBLIC counter app  (what real users see)
make run-counter    # or: go run ./cmd/counter-server   ->  http://localhost:8080/

# Terminal 2 — ADMIN feature-flag dashboard  (internal / experimentation)
make run-flags      # or: go run ./cmd/flags-server      ->  http://localhost:8090/
```

(`make run` is an alias for `make run-counter`.) Each server seeds the 10 demo
users and the feature flag (ON at 30%) on first run, so either can boot alone.
Pass `SEED_DEMO_USERS=false` (e.g. `make run-counter SEED_DEMO_USERS=false`) to
boot with an empty counters table that stays empty across restarts — the feature
flag is still seeded.

> **Why two servers?** The **counter app** is what a real user sees: they sign in
> with a username, which becomes their counter id (and their feature-flag
> bucket). The **dashboard** is the admin / experimentation control plane. Splitting
> them onto two ports means the public server exposes *no* flag-configuration
> endpoints at all and never serves the dashboard page — so an ordinary user
> simply cannot reach the rollout config, even by guessing the URL. The public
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

---

## The three testing methods (what you'll present)

| Method | What it checks | In this repo | Run it |
|---|---|---|---|
| **Unit** | one pure function, in isolation, no I/O | [`internal/counter/counter_test.go`](internal/counter/counter_test.go) — tests `counter.ValidateID`, the pure id-validation logic (plus [`internal/flags/flags_test.go`](internal/flags/flags_test.go) for the flag logic: determinism, sticky-rollout, edges) | `make test-unit` |
| **Integration** | many real parts together (HTTP + handlers + DB) | [`internal/api/api_test.go`](internal/api/api_test.go) — drives the real API against a real SQLite database | `make test-integration` |
| **Load** | speed & reliability under many concurrent users | [`loadtest/counter_load.js`](loadtest/counter_load.js) — k6 ramps virtual users, asserts latency/error thresholds | `make loadtest` |

> **The lesson: match the test type to the code.**
> *Pure logic* — validating a counter id (`counter.ValidateID`) or evaluating a
> feature flag (`flags.Evaluate`) — is perfect for exhaustive, fast **unit
> tests**. The *database I/O* around it (create / increment / delete) has little
> pure logic to isolate, so we verify it where it matters: as real HTTP calls
> hitting a real database — **integration tests**.

Full teaching notes: **[docs/section-4-testing-and-feature-flags.md](docs/section-4-testing-and-feature-flags.md)**

---

## The feature flag (Section 5 live demo)

The flag `new-button-color` decides whether a user sees the new (**red**) or
old (**grey**) Increment button. It uses **deterministic sticky bucketing**:

1. Each user id is hashed to a fixed **bucket** in `0–99`.
2. The feature is **ON** when `bucket < rolloutPercentage`.

That single rule gives us everything the demo needs:

- **~30% rollout** → the ~30 buckets below the line are on.
- **Ramp 30% → 60%** → only *adds* users; nobody who had it loses it (**sticky**).
- **Kill switch** (`enabled = false`) → everyone instantly back to old.

On top of that, the dashboard is a small **experimentation platform** — the
engineering that makes shipping safe (not the data-science side):

- **Targeting rules** — allowlist ("always on") / blocklist ("always off") for
  specific users, evaluated *before* the % rollout (like LaunchDarkly/Unleash).
- **Change history + one-click restore** — every config change is audited and
  reversible (the safety net behind shipping fast).
- **Live analytics** — real evaluations are logged and aggregated into the
  new/old split and recent-activity feed, so you watch the rollout land live.

Step-by-step runbook: **[docs/section-5-demo-script.md](docs/section-5-demo-script.md)**

---

## Project structure

```
cmd/
  counter-server/ main.go       – PUBLIC server (:8080): counter API + evaluate + counter app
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
  counter/       index.html + app.js + styles.css      – public counter app
  dashboard/     index.html + dashboard.js              – admin flag dashboard + analytics
                 dashboard.css + styles.css
                 bucket.js      – same hashing as Go, in the browser
loadtest/        counter_load.js – ★ k6 LOAD TEST (hits the counter server on :8080)
                 README.md
docs/            section-4-testing-and-feature-flags.md
                 section-5-demo-script.md
```

## API reference

The two servers own disjoint route sets (the only flag route on the public
server is the read-only `evaluate`). Anything absent from a server returns 404.

**Public counter server — `:8080`**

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
