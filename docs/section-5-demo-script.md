# Section 5 — Live demo runbook

A click-by-click script for the live feature-flag demo. Rehearse it once; it
takes ~5 minutes.

## Opening — picking up from Quan's section

You come on right after Quan's slide 22 ("How to do A/B testing"). Two sentences
to connect the sections before you touch the keyboard:

> "Quan just showed that we ship risky changes **behind feature flags** so we can
> revert in one click — let me show you the **platform** that makes that possible,
> live."

> "And he ended on **A/B testing**. The statistics — did new really beat old — are
> the analytics team's job. My job, the platform's job, is to run the experiment
> **safely**: assign users consistently, log the data, and undo anything instantly.
> That's what I'll show."

This frames your demo as the **engineering platform** behind two things Quan
introduced conceptually (feature flags on slide 18, experimentation on slide 21),
and cleanly hands the *statistics* to the analysts — keeping you on the platform
side.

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

## Act 5 — Targeting: "decide *who*, not just *how many*"

Reset the flag to 30% first. In **Tab B**, scroll to **Rollout control →
Targeting rules**.

1. In **Always ON (allowlist)** type `carol`, press Enter. Watch the **bucket
   grid**: carol's cell (bottom-right, bucket 97 — normally *off* at 30%) lights up
   with a **green ring**. *"carol is our beta customer — I want her on the new
   experience no matter what the percentage is."*
2. In **Always OFF (blocklist)** type `steve`, press Enter. steve's cell (top row,
   bucket 7 — normally *on*) goes dark with a **red dashed outline**. *"steve hit a
   bug, so I'm forcing him back to old — again, without touching the rollout."*
3. Land the point: *"The platform decides **who**, not just how many. This is how
   you dog-food with the internal team, or protect one big customer — evaluated
   before the percentage, exactly like LaunchDarkly."*

## Act 6 — Change history & instant rollback (the safety net)

Scroll to the **Change history** card.

1. Point at the audit log: *"Every change I just made is here — who, when, and
   what: `rollout 30%→60%`, `allowlist []→[carol]`. Nothing happens silently."*
2. Click **Restore** on an earlier row. The whole dashboard snaps back to that
   configuration. *"One click rolls back any change — and notice the restore is
   itself logged. This is the real 'ship safely': you can always see what changed
   and undo it, with no deploy."*

## Act 7 — Experiment tracking: the platform's half of A/B testing

Scroll to the **Experiment tracking** card. This is where you pick up Quan's
A/B-testing handoff **from the platform side**.

1. Frame the split up front: *"A/B testing has two halves. Deciding whether new
   truly beat old — the statistics — is the analytics team's job. The **platform's**
   job is to run the experiment safely: assign every user consistently and record
   what happened."*
2. Click **📈 Generate 400 events**. The two arms fill with **exposures** and
   **conversions** — e.g. OLD ~30%, NEW ~44%. Stress: *"The platform shows the raw
   counts. It deliberately does **not** shout 'new wins' — that's not its call."*
3. Click **⬇ Export events (CSV)**. *"This is the handoff: the platform hands clean,
   trustworthy event data to the data scientists, who run the significance test.
   Consistent assignment + reliable logging is what makes their analysis valid."*

**One-liner to land it:** *"The platform's job isn't to declare the winner — it's
to make shipping the change **safe**, and to hand the analysts data they can
trust."*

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
