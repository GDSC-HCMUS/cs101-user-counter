# Section 5 — Live demo runbook

A click-by-click script for the live feature-flag demo. Rehearse it once; it
takes ~5 minutes.

---

## Before you start

```bash
make reset      # fresh database (flag ON at 30%, 10 demo users seeded)
make run        # starts http://localhost:8080
```

Open two browser tabs:

- **Tab A — Counter app:** http://localhost:8080/
- **Tab B — Dashboard:** http://localhost:8080/dashboard.html

Keep this cheat-sheet of demo users and their fixed buckets visible (run
`make buckets` to reprint):

| user | bucket | ON at 30%? | ON at 60%? |
|---|---|---|---|
| steve | 7 | ✅ | ✅ |
| amy | 13 | ✅ | ✅ |
| quinn | 25 | ✅ | ✅ |
| chris | 35 | ❌ | ✅ *(flips)* |
| wendy | 45 | ❌ | ✅ *(flips)* |
| ivan | 56 | ❌ | ✅ *(flips)* |
| sam | 63 | ❌ | ❌ |
| bob | 75 | ❌ | ❌ |
| uma | 85 | ❌ | ❌ |
| carol | 97 | ❌ | ❌ |

> Rule of thumb: at rollout **P%**, a user is ON when **bucket < P**.

---

## Act 1 — "The feature is live for ~30% of users"

**In Tab A (Counter app):**

1. It opens as **steve** (bucket 7). The Increment button is a **purple→pink
   gradient** and the banner says *"You're in the NEW experience."*
2. Click **Increment** a few times — the counter works normally. *(The flag only
   changes the button's color, not what it does.)*
3. In **Switch user**, click **chris** (bucket 35). The button turns **plain
   gray** — chris is in the *old* experience at 30%.
4. Click a couple more users to show the split: **amy** (new), **bob** (old).
   Point out the little colored dot on each user button — that's their current
   variant, computed live.

**In Tab B (Dashboard):** show the **bucket grid** — the first **30** squares are
lit. *"Each square is 1% of users. 30 lit = 30% rollout. The outlined squares are
our known demo users."* Point to steve/amy/quinn inside the lit zone and
chris/bob outside it.

---

## Act 2 — "Ramp it up to 60%"

**In Tab B (Dashboard):**

1. Click the **60%** preset (or drag the slider to 60). The grid instantly lights
   up to 60 squares. The **Users & their buckets** table updates: chris, wendy,
   ivan flip to **new**.
2. Narrate: *"I just changed who gets the feature — no code deploy, no restart."*

**In Tab A (Counter app):**

3. Select **chris** again (or hit **Refresh**). The button is now the **new
   gradient** — chris just entered the rollout. 🎉
4. Select **steve** again. Still **new**. Emphasize: *"steve was already in at
   30%, and he stayed in. Ramping up never kicks anyone out — that's the sticky
   property we unit-tested in Section 4."*
5. Select **sam** (bucket 63). Still **old** — 63 is above 60. Predictable.

Back in **Tab B**, the **Live analytics** panel shows the new/old split shifting
toward "new" as you re-select users (each selection logs an evaluation).

---

## Act 3 — "Something's wrong — kill it"

**In Tab B (Dashboard):**

1. Click the big **⛔ Kill switch** button (or flip the **Feature enabled** toggle
   off). The entire grid goes gray.
2. Narrate: *"Suppose we get error alerts. One click disables the feature for
   **everyone** — no deploy, no rollback branch, instant."*

**In Tab A (Counter app):**

3. Refresh / re-select **steve** — the button is back to **plain gray**. Everyone
   is on old again, regardless of their bucket. The banner reads *"feature turned
   off for everyone."*

---

## Act 4 (optional) — "And here's how we knew it was fast enough"

Tie back to the load test from Section 4:

```bash
# terminal 2 (server still running)
make loadtest
```

While it runs, narrate the ramp of virtual users; when it finishes, point at
`http_req_duration p(95)` and `http_req_failed` versus the thresholds. *"Green
thresholds mean we're safe to ship. If they were red, CI would block the
release."*

---

## If something goes sideways

- **Buttons all look the same / no color:** hard-refresh the tab (Cmd-Shift-R).
  The frontend caches JS.
- **Dashboard numbers look off:** run `make reset`, restart `make run`. Fresh DB.
- **A user isn't flipping when expected:** re-check its bucket with
  `make buckets`. At P%, ON means `bucket < P`.
- **Want a clean analytics panel:** `make reset` clears all evaluation history.

---

## The one-sentence wrap

> *"Tests give us confidence the code is correct; feature flags let us release it
> to real users gradually, keep each user's experience consistent, and undo a bad
> change in one click — without ever redeploying."*
