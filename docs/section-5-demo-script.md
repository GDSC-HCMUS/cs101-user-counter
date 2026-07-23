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
make reset        # fresh database (flag ON at 30%, 10 demo users seeded)
make run-counter  # terminal 1 → public counter app  http://localhost:8080
make run-flags    # terminal 2 → admin dashboard      http://localhost:8090
```

The app is **two separate servers** sharing one database: the public counter app
(:8080) and the admin-only dashboard (:8090). Open two browser tabs:

- **Tab A — Counter app:** http://localhost:8080/ — what a real user sees. It
  opens on a **sign-in screen**; you'll type a username in Act 1. The username
  becomes that user's counter id *and* their feature-flag bucket.
- **Tab B — Dashboard:** http://localhost:8090/ — the admin /
  experimentation view. It runs on a *separate server*: the public :8080 server
  has no flag-config endpoints and won't even serve this page, so a real user
  can't reach the rollout config.

> The counter app remembers your name in the browser, so a **reload keeps you
> signed in** — that's what lets us reload and watch a grey button turn red.
> **Use a different name** (top-right) starts over as someone else.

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

1. On the sign-in screen, type **steve** and hit **Start**. *(This creates
   steve's counter — or reuses it if it already exists.)*
2. steve (bucket 7) opens with a **red Increment button** and the banner
   *"You're in the NEW experience."* Click **Increment** a few times — the
   counter works normally. *(The flag only changes the button's color, not what
   it does.)*
3. Click **Use a different name** (top-right) and sign in as **chris** (bucket
   35). Same app, same page — but the button is now **plain grey**. chris is in
   the *old* experience at 30%. *"The flag alone decides the color, per user."*

**In Tab B (Dashboard):** show the **bucket grid** — the first **30 squares glow
red**. *"Each red square is 1% of users — and red is the exact button color those
users get in the app. 30 red = 30% rollout. The outlined squares are our known
demo users."* Point to steve/amy/quinn inside the red zone and chris/bob (grey)
outside it.

---

## Act 2 — "Ramp it up to 60%"

**In Tab B (Dashboard):**

1. Click the **60%** preset (or drag the slider to 60). The grid instantly lights
   up to **60 red squares**. The **Users & their buckets** table updates: chris,
   wendy, ivan flip to **new**.
2. Narrate: *"I just changed who gets the feature — no code deploy, no restart."*

**In Tab A (Counter app):** you're still signed in as **chris** (grey).

3. **Reload the page** (the ↻ Reload button, or just refresh the browser). The
   button turns **red** — chris just entered the rollout. 🎉 *"chris reloaded and
   the feature was simply there. No install, no deploy."*
4. **Use a different name** → **steve** again. Still **red**. Emphasize: *"steve
   was already in at 30%, and he stayed in. Ramping up never kicks anyone out —
   that's the sticky property we unit-tested in Section 4."*
5. Sign in as **sam** (bucket 63). Still **grey** — 63 is above 60. Predictable.

Back in **Tab B**, the **Live analytics** panel shows the new/old split shifting
toward "new" as these evaluations are logged.

---

## Act 3 — "Something's wrong — kill it"

**In Tab B (Dashboard):**

1. Click the big **⛔ Kill switch** button (or flip the **Feature enabled** toggle
   off). The entire grid goes grey.
2. Narrate: *"Suppose we get error alerts. One click disables the feature for
   **everyone** — no deploy, no rollback branch, instant."*

**In Tab A (Counter app):**

3. **Reload** (as any user — try **steve**, who was red a moment ago). The button
   is back to **plain grey** for everyone, regardless of bucket. *"One toggle,
   and every user is on the safe old path again — instantly."*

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
   grid**: carol's cell (bottom-right, bucket 97 — normally *grey/off* at 30%)
   **fills red with a green ring** — red because she's now ON, the ring because
   it's a targeting override. *"carol is our beta customer — I want her on the new
   experience no matter what the percentage is."*
2. In **Always OFF (blocklist)** type `steve`, press Enter. steve's cell (top row,
   bucket 7 — normally *red/on*) **turns grey with a red dashed outline** — forced
   off despite his bucket. *"steve hit a bug, so I'm forcing him back to old —
   again, without touching the rollout."*
3. **Confirm it in Tab A:** sign in as **carol** and reload → **red**, even though
   bucket 97 is far outside a 30% rollout. Sign in as **steve** and reload →
   **grey**, even though his bucket is well inside it. *Targeting beats the
   percentage.*
4. Land the point: *"The platform decides **who**, not just how many. This is how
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

## Act 7 — Live analytics: the platform records what really happens

Scroll to the **Live analytics** panel. This is where you pick up Quan's
A/B-testing handoff **from the platform side** — with real data from this room.

1. Frame the split up front: *"A/B testing has two halves. Deciding whether new
   truly beat old — the statistics — is the analytics team's job. The **platform's**
   job is to run the experiment safely: assign every user consistently and record
   what happened."*
2. Point at the panel — it's been filling in the whole demo. *"Every time someone
   in this room signed in, the platform logged which variant they were shown.
   That's this new/old split, live — real exposures, not a simulation."* Have a few
   more people sign in and watch **users seen** and the split update within ~2s.
3. Land the handoff: *"Consistent assignment plus reliable exposure logging is
   exactly what a later conversion analysis stands on. The platform guarantees the
   data is trustworthy; whether new actually won is the analysts' call — with real
   product metrics, not this panel."*

**One-liner to land it:** *"The platform's job isn't to declare the winner — it's
to make shipping the change **safe**, and to log data the analysts can trust."*

## If something goes sideways

- **Buttons all look the same / no color:** hard-refresh the tab (Cmd-Shift-R).
  The frontend caches JS.
- **Stuck as the wrong user, or on the sign-in screen:** click **Use a different
  name** to reset. (The app remembers your last name in the browser.)
- **Dashboard numbers look off:** run `make reset`, restart both servers
  (`make run-counter`, `make run-flags`). Fresh DB.
- **A user isn't flipping when expected:** re-check its bucket with
  `make buckets`. At P%, ON means `bucket < P`.
- **Want a clean analytics panel:** `make reset` clears all evaluation history.

---

## The one-sentence wrap

> *"Tests give us confidence the code is correct; feature flags let us release it
> to real users gradually, keep each user's experience consistent, and undo a bad
> change in one click — without ever redeploying."*
