# Load testing with k6

[k6](https://k6.io) is a load-testing tool where you write the test in
JavaScript but the engine runs in Go (so it can generate serious traffic from a
laptop). It is **not** installed by default — install it first.

## 1. Install k6

```bash
# macOS
brew install k6

# or see https://grafana.com/docs/k6/latest/set-up/install-k6/ for other OSes
```

Verify:

```bash
k6 version
```

## 2. Start the counter server

The load test hits the **public counter server** (:8080). In one terminal, from
the project root:

```bash
make run-counter        # or: go run ./cmd/counter-server
```

## 3. Run the load test

In another terminal:

```bash
k6 run loadtest/counter_load.js
```

Override the target if the server runs elsewhere:

```bash
k6 run -e BASE_URL=http://localhost:8080 loadtest/counter_load.js
```

## What to look at in the output

k6 prints a summary. The lines that matter for the talk:

| Metric | Meaning | Our threshold |
|---|---|---|
| `http_reqs` | total requests + requests/second (throughput) | — |
| `http_req_duration ... p(95)` | 95% of requests were faster than this | `< 500ms` |
| `http_req_failed` | fraction of failed requests | `< 1%` |
| `checks` | fraction of assertions (status/value) that passed | aim for 100% |
| `counter_lifecycle_ms` | our custom metric: full create→delete time | `p(95) < 800ms` |

If a **threshold fails, k6 exits non-zero** — that is how you turn a load test
into a CI gate: *"don't ship a build that gets slow under load."*

## Talking point: finding the bottleneck

The server intentionally uses a **single SQLite connection**
(`db.SetMaxOpenConns(1)` in `internal/db/db.go`). Push the VUs high enough
(edit the `stages` in `counter_load.js`, e.g. `target: 200`) and you'll watch
`p(95)` latency climb as requests queue behind that one connection. That is the
load test *doing its job*: revealing a limit you can't see with unit or
integration tests. Raising the connection pool is the fix — a great "measure,
then tune" story.
