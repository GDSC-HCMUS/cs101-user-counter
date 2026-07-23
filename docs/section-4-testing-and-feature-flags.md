# Section 4 — Testing methods & shipping safely

Teaching notes for the talk. Everything here maps to real, runnable code in this
repo, using one running example: the **User Counter**.

> The story arc: *How do we know our code works? And once we believe it works,
> how do we release it to real users without breaking things?*
> The first question is **testing**. The second is **feature flags**.

---

## 0. The running example

A User Counter with four actions — **create, increment, read, delete** — and the
system design every web app shares:

```
User → Frontend → Backend API → Database
```

We'll write one test in each of three styles against this same system.

---

## 1. The testing pyramid

```
            ▲  fewer, slower, more "real"
       ┌─────────┐
       │  Load   │   many users at once — is it fast & reliable?
       ├─────────┤
       │Integr...│   real parts together — do they wire up correctly?
       ├─────────┤
       │  Unit   │   one function alone — is the logic correct?
       └─────────┘
            ▼  many, fast, isolated
```

You want **lots of unit tests** (cheap, instant), **fewer integration tests**,
and a **few load tests**. Each answers a *different* question — none replaces the
others.

---

## 2. Unit test — "is this one piece of logic correct?"

**Definition:** test the smallest unit of code (usually one function) in complete
isolation — no database, no network, no clock, no randomness.

**Why isolate?** If it breaks, you know *exactly* where. And with no I/O it runs
in milliseconds, so you can have thousands of them.

**What we unit-test:** `counter.ValidateID(id)` — the pure function that decides
whether a user-supplied counter id is allowed, *before* we ever touch the
database. A string goes in; an error (or `nil`) comes out. Same input, same
answer, every time — the hallmark of a unit-testable function.

```go
// internal/counter/counter.go  (simplified)
const MaxIDLen = 64

func ValidateID(id string) error {
    if id == "" {
        return fmt.Errorf("%w: id is empty", ErrInvalidID)
    }
    if len(id) > MaxIDLen {
        return fmt.Errorf("%w: id is too long", ErrInvalidID)
    }
    for _, r := range id {              // only letters, digits, '_' and '-'
        if !isIDChar(r) {
            return fmt.Errorf("%w: %q not allowed", ErrInvalidID, r)
        }
    }
    return nil
}
```

This is *pure logic* even though it lives in our mostly-I/O counter service —
and that's the point: **find the pure logic and unit-test it, wherever it
lives.** The database CRUD around it (create / increment / delete) we cover with
integration tests instead.

The unit tests (`internal/counter/counter_test.go`) use a **table** to cover
many cases in one place — the happy paths *and* the edges, which is where bugs
hide:

| id | allowed? | why |
|---|---|---|
| `alice`, `user42`, `team_a-01` | ✅ | letters / digits / `_` / `-` |
| `""` (empty) | ❌ | nothing to store |
| `alice smith` | ❌ | spaces aren't URL-safe |
| `a/b`, `cool😎` | ❌ | illegal characters |
| 65-character string | ❌ | over `MaxIDLen` |

```go
tests := []struct {
    id      string
    wantErr bool
}{
    {"alice", false},
    {"", true},
    {"alice smith", true},
    {strings.Repeat("a", MaxIDLen+1), true},
}
// one loop asserts ValidateID(tc.id) matches tc.wantErr for every row
```

We also lock down an **invariant**: every id `NewID()` generates must pass
`ValidateID` — otherwise creating a counter with no custom id would fail. One
tiny test guards against that whole class of bug.

```bash
make test-unit      # go test ./internal/counter/ ./internal/flags/ -v
```

> **The same technique, applied wider.** The feature-flag logic
> (`flags.Evaluate`) is *also* a pure function, so it earns an even richer
> unit-test suite — determinism, the **sticky** rollout property, the kill
> switch, targeting order. Those are the guarantees we'll lean on live in
> Section 5. Same tool, bigger payoff.

**Takeaway for students:** *pure functions are a gift — they're trivial to test
exhaustively. Push your important logic into pure functions, then unit-test them
hard.*

---

## 3. Integration test — "do the real parts work together?"

**Definition:** test several real components wired together. Here: the HTTP
router + the request handlers + a **real SQLite database**. Only the outside
world (the browser) is replaced by a test client.

**Why:** unit tests can all pass while the app is still broken — a typo in a
route, a wrong SQL column, a bad status code. Integration tests catch the
*seams* between parts.

**What we integration-test:** the whole counter lifecycle over real HTTP.

```go
// internal/api/api_test.go  (the core test)
func TestCounterLifecycle(t *testing.T) {
    srv := newTestServer(t)          // real API + fresh SQLite in a temp dir

    // create → 201, value 0
    // increment ×3 → value climbs 1,2,3
    // get → value 3
    // delete → 204
    // get again → 404   (it's really gone)
}
```

Note `newTestServer` spins up a brand-new database per test (`t.TempDir()`), so
tests are **isolated** and repeatable — a key habit.

We also check the **seam** between the two sections: creating a counter with an
illegal id (`{"id":"has a space"}`) must return **400**. The *rule* ("is this id
valid?") is proven by the unit tests; the *wiring* ("does the endpoint actually
call that rule and turn a failure into a 400?") is proven here. Neither test
alone is enough.

```bash
make test-integration    # go test ./internal/api/ -v
```

**Takeaway:** *unit tests prove the logic; integration tests prove the wiring.
Test error paths (the 404, the 400!) as carefully as the happy path.*

---

## 4. Load test — "does it stay fast & reliable under many users?"

**Definition:** simulate many concurrent users and measure **latency** and
**error rate**. This is about *performance and reliability*, not correctness.

**Why:** code that's correct for one user can fall over for a thousand. You only
find that out by generating load.

**Tool:** [k6](https://k6.io) — you write the scenario in JavaScript; the engine
(written in Go) generates the traffic.

```js
// loadtest/counter_load.js  (shape)
export const options = {
  stages: [                                   // virtual users over time
    { duration: "20s", target: 30 },          // ramp up
    { duration: "40s", target: 30 },          // hold
    { duration: "10s", target: 0 },           // ramp down
  ],
  thresholds: {                               // PASS/FAIL gates
    http_req_failed:   ["rate<0.01"],         // < 1% errors
    http_req_duration: ["p(95)<500"],         // 95% under 500ms
  },
};
export default function () {
  // each virtual user: create → increment ×5 → read → delete, with checks
}
```

Key vocabulary to define on the slide:

- **VU (virtual user):** one simulated concurrent user.
- **Throughput:** requests per second the system handles.
- **p95 latency:** 95% of requests were faster than this — a better health
  signal than the average, which hides slow outliers.
- **Threshold:** a pass/fail rule. If it fails, k6 exits non-zero, so a load
  test can **gate a deploy in CI**.

```bash
# terminal 1
make run
# terminal 2
make loadtest
```

**Bonus talking point (find the bottleneck):** the server uses a *single* SQLite
connection on purpose. Crank the VUs up (`target: 200`) and watch p95 latency
climb as requests queue. The load test *reveals* a limit that unit and
integration tests never could. That's the whole point.

---

## 5. Shipping safely with feature flags

Tests raise your confidence *before* you merge. But no test suite is perfect, and
some things (does the new design convert better?) can only be learned in
production. **Feature flags** let you release safely anyway.

A **feature flag** is a runtime switch that decides whether a piece of code is
active — *without a new deploy*. Our flag: show the new button color, or not.

### Progressive delivery (a.k.a. canary / percentage rollout)

Instead of flipping a feature to 100% of users at once, roll it out gradually:

```
 1% → 5% → 30% → 60% → 100%
     watch dashboards / errors at each step; roll back instantly if bad
```

If something breaks at 5%, only 5% of users saw it, and you flip it off in
seconds — no redeploy, no waiting.

### How our rollout works: deterministic sticky bucketing

```
bucket(user) = hash("new-button-color:" + userId) % 100     // fixed per user
ON when  bucket < rolloutPercentage
```

Because each user's bucket **never changes**:

| Action | Effect |
|---|---|
| rollout 30% | buckets 0–29 are on (~30% of users) |
| ramp 30% → 60% | buckets 30–59 turn on too — **already-on users stay on** |
| **kill switch** (disable) | everyone is off, instantly |

This is exactly how real tools (LaunchDarkly, Unleash, Flagsmith) do percentage
rollouts. The same hash runs in Go *and* in the browser (`web/bucket.js`), so
client and server always agree.

### The three safety properties, named

- **Sticky / consistent:** a user doesn't flip-flop between versions on refresh.
- **Kill switch:** one toggle sends everyone back to the safe old path — the
  fastest possible "undo" for a bad release.
- **Decouples deploy from release:** you can merge code dark (flag off) and turn
  it on later, for a subset, on your schedule.

### Honest caveat (a great discussion point)

With pure hash bucketing, *lowering* the percentage un-enrolls the top buckets —
so those users would flip back to old. That's fine for us (we only ramp **up**,
then use the kill switch). If you needed stickiness even while lowering %, you'd
**store each user's assignment** the first time they're bucketed. Good tradeoff
to mention: simplicity vs. permanence.

---

## 5b. The experimentation platform (the engineering behind safe shipping)

A single on/off toggle is the *idea* of a feature flag. A real **experimentation
platform** is the *engineering* around it that lets a team ship fast without
breaking things. Our dashboard is a miniature one. Its jobs — the platform side,
not the data-science side — are:

**1. Consistent assignment (the "SDK").** The same deterministic bucketing runs
on the server (`flags.Evaluate`) *and* in the browser (`web/bucket.js`), so a
user's variant is stable everywhere and never flickers. That agreement is what an
SDK buys you.

**2. Targeting rules — decide *who*, not just *how many*.** Beyond the percentage,
the platform can force specific users on or off. Evaluation runs in a fixed
order, exactly like LaunchDarkly / Unleash:

```
1. kill switch   -> disabled? everyone gets old
2. blocklist     -> this user is forced OFF   (even at 100%)
3. allowlist     -> this user is forced ON    (even at 0%)
4. % rollout     -> bucket < rolloutPercentage
```

That ordering is **pure logic**, so it's the section's headline **unit test**
(`internal/flags/flags_test.go` → `TestEvaluate_Targeting`): allowlisted user on
at 0%, blocklisted user off at 100%, kill switch beats both.

**3. Exposure logging (live analytics).** Every evaluation is recorded, so the
dashboard's **Live analytics** panel shows in real time *who was shown which
variant* — the new/old split and a running feed of recent exposures. Reliable,
consistent logging like this is what any later analysis stands on; deciding
whether new truly *beat* old — the statistics, from real product metrics — is the
analysts' job, not the platform's.

**4. Audit log + instant rollback.** Every config change is recorded (who, when,
what: `rollout 30%→60%`), and any past state can be **restored in one click**.
Combined with the kill switch, this is the real "ship safely" story: you can
always *see* what changed and *undo* it without a deploy.

> **The clean split to land for the audience:** the *platform* (engineering) makes
> a change **safe to ship and easy to undo**, and logs trustworthy exposure data.
> The *analyst* (data science) decides **whether it worked**. Quan's slide 21 was
> the analyst's question; this section is the platform that makes it possible.

## 6. One-line summary per method

- **Unit** — *is the logic right?* (fast, isolated, many)
- **Integration** — *do the parts fit together?* (real DB + HTTP)
- **Load** — *does it survive real traffic?* (latency + errors under VUs)
- **Feature flags** — *release safely:* ramp up, stay sticky, kill instantly.
