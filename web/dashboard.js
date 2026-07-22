// dashboard.js — the feature-flag admin UI.
//
// Two data sources:
//  * the flag config + analytics come from the backend API;
//  * the bucket grid and per-user variants are computed IN THE BROWSER using
//    bucket.js, so they update instantly as you drag the slider (no network).

const FLAG_KEY = "new-button-color";
const API = "";
const $ = (id) => document.getElementById(id);

let flag = { key: FLAG_KEY, enabled: true, rolloutPercentage: 30, allowlist: [], blocklist: [] };
let users = []; // [{id, bucket}]

// --- API ---------------------------------------------------------------------

async function loadFlag() {
  const res = await fetch(`${API}/api/flags/${FLAG_KEY}`);
  if (res.ok) flag = await res.json();
}

async function saveFlag() {
  await fetch(`${API}/api/flags/${FLAG_KEY}`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      enabled: flag.enabled,
      rolloutPercentage: flag.rolloutPercentage,
      allowlist: flag.allowlist || [],
      blocklist: flag.blocklist || [],
      actor: "admin",
    }),
  });
  toast(`Saved · ${flag.enabled ? flag.rolloutPercentage + "%" : "OFF"}`);
  await loadHistory(); // reflect the change in the audit log immediately
}

async function loadUsers() {
  const res = await fetch(`${API}/api/counters`);
  if (!res.ok) return;
  const counters = await res.json();
  users = counters.map((c) => ({ id: c.id, bucket: bucketFor(FLAG_KEY, c.id) }));
  users.sort((a, b) => a.bucket - b.bucket);
}

async function loadAnalytics() {
  const res = await fetch(`${API}/api/flags/${FLAG_KEY}/analytics`);
  if (res.ok) renderAnalytics(await res.json());
}

async function loadExperiment() {
  const res = await fetch(`${API}/api/flags/${FLAG_KEY}/experiment`);
  if (res.ok) renderExperiment(await res.json());
}

async function loadHistory() {
  const res = await fetch(`${API}/api/flags/${FLAG_KEY}/history`);
  if (res.ok) renderHistory(await res.json());
}

// --- rendering ---------------------------------------------------------------

function renderControls() {
  $("flag-key").textContent = flag.key;
  $("flag-desc").textContent = flag.description || "";
  if (flag.updatedAt) {
    $("flag-updated").textContent = "updated " + new Date(flag.updatedAt).toLocaleTimeString();
  }
  $("enabled-toggle").checked = flag.enabled;
  $("rollout-slider").value = flag.rolloutPercentage;
  $("pct-value").textContent = flag.rolloutPercentage;

  // Only overwrite the targeting inputs when they're not being edited, so we
  // don't yank text out from under the user mid-typing.
  const al = $("allowlist-input");
  const bl = $("blocklist-input");
  if (document.activeElement !== al) al.value = (flag.allowlist || []).join(", ");
  if (document.activeElement !== bl) bl.value = (flag.blocklist || []).join(", ");
}

function renderGrid() {
  const grid = $("bucket-grid");
  grid.innerHTML = "";
  // Map bucket -> user id for annotation.
  const byBucket = {};
  users.forEach((u) => { byBucket[u.bucket] = u.id; });

  for (let i = 0; i < 100; i++) {
    const cell = document.createElement("div");
    const uid = byBucket[i];
    // A targeted user's variant can differ from what their bucket alone implies,
    // so light the cell by the FULL evaluation (targeting included).
    const lit = uid !== undefined
      ? variantFor(flag, uid) === "new"
      : flag.enabled && i < flag.rolloutPercentage;
    cell.className = "bucket-cell" + (lit ? " on" : "");
    if (uid !== undefined) {
      cell.classList.add("user");
      const targeting = targetingFor(flag, uid);
      if (targeting === "allowed") cell.classList.add("target-on");
      if (targeting === "blocked") cell.classList.add("target-off");
      cell.textContent = uid.slice(0, 2);
      cell.title = `${uid} (bucket ${i})` + (targeting !== "rollout" ? ` — ${targeting} by targeting` : "");
    } else {
      cell.title = `bucket ${i}`;
    }
    grid.appendChild(cell);
  }
}

function renderUsersTable() {
  const tbody = $("users-tbody");
  tbody.innerHTML = "";
  users.forEach((u) => {
    const variant = variantFor(flag, u.id);
    const tr = document.createElement("tr");
    tr.innerHTML = `
      <td class="mono">${u.id}</td>
      <td class="mono">${u.bucket}</td>
      <td><span class="badge ${variant}">${variant}</span></td>`;
    tbody.appendChild(tr);
  });
}

function renderAnalytics(a) {
  $("stat-users").textContent = a.uniqueUsers;
  $("stat-new").textContent = a.onNew;
  $("stat-old").textContent = a.onOld;
  $("stat-total").textContent = a.totalEvaluations;

  const total = a.onNew + a.onOld;
  const newPct = total ? Math.round((a.onNew / total) * 100) : 0;
  const bar = $("prop-bar");
  bar.querySelector(".seg-new").style.width = newPct + "%";
  bar.querySelector(".seg-old").style.width = (100 - newPct) + "%";
  bar.querySelector(".seg-new").textContent = newPct ? newPct + "% new" : "";
  bar.querySelector(".seg-old").textContent = 100 - newPct ? (100 - newPct) + "% old" : "";

  const tbody = $("recent-tbody");
  tbody.innerHTML = "";
  a.recent.forEach((r) => {
    const tr = document.createElement("tr");
    tr.innerHTML = `
      <td class="mono">${r.userId}</td>
      <td><span class="badge ${r.variant}">${r.variant}</span></td>
      <td class="muted">${new Date(r.evaluatedAt).toLocaleTimeString()}</td>`;
    tbody.appendChild(tr);
  });
}

function pct(rate) {
  return (rate * 100).toFixed(1) + "%";
}

function renderExperiment(r) {
  $("ab-old-rate").textContent = r.old.exposed ? pct(r.old.rate) : "—";
  $("ab-new-rate").textContent = r.new.exposed ? pct(r.new.rate) : "—";
  $("ab-old-detail").textContent = `${r.old.converted} / ${r.old.exposed} conversions`;
  $("ab-new-detail").textContent = `${r.new.converted} / ${r.new.exposed} conversions`;

  const note = $("ab-note");
  if (!r.totalEvents) {
    note.className = "ab-verdict neutral";
    note.textContent = "No events yet — generate some traffic to see the platform record exposures.";
  } else {
    note.className = "ab-verdict neutral";
    note.innerHTML = `<b>${r.totalEvents.toLocaleString()}</b> events logged &amp; ready to export. ` +
      `Whether the difference is <i>real</i> is the analytics team's call — not the platform's.`;
  }
}

function renderHistory(entries) {
  const tbody = $("history-tbody");
  tbody.innerHTML = "";
  if (!entries.length) {
    tbody.innerHTML = `<tr><td colspan="4" class="muted">No changes yet.</td></tr>`;
    return;
  }
  entries.forEach((e) => {
    const tr = document.createElement("tr");
    const when = new Date(e.changedAt).toLocaleTimeString();
    tr.innerHTML = `
      <td class="muted">${when}</td>
      <td class="mono">${e.actor}</td>
      <td>${e.summary}</td>
      <td></td>`;
    const btn = document.createElement("button");
    btn.className = "restore-btn ghost";
    btn.textContent = "Restore";
    btn.onclick = () => restore(e.id);
    tr.lastElementChild.appendChild(btn);
    tbody.appendChild(tr);
  });
}

async function restore(version) {
  const res = await fetch(`${API}/api/flags/${FLAG_KEY}/restore`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ version, actor: "admin" }),
  });
  if (res.ok) {
    flag = await res.json();
    renderFlagDependent();
    await loadHistory();
    toast(`Restored change #${version}`);
  }
}

// Redraw everything that depends on the flag config (instant, client-side).
function renderFlagDependent() {
  renderControls();
  renderGrid();
  renderUsersTable();
}

// --- interactions ------------------------------------------------------------

function wire() {
  const slider = $("rollout-slider");
  // 'input' fires while dragging -> update UI live without hitting the server.
  slider.addEventListener("input", () => {
    flag.rolloutPercentage = Number(slider.value);
    $("pct-value").textContent = slider.value;
    renderGrid();
    renderUsersTable();
  });
  // 'change' fires on release -> persist to the backend.
  slider.addEventListener("change", saveFlag);

  $("enabled-toggle").addEventListener("change", async (e) => {
    flag.enabled = e.target.checked;
    renderFlagDependent();
    await saveFlag();
  });

  document.querySelectorAll(".preset-btn[data-pct]").forEach((btn) => {
    btn.addEventListener("click", async () => {
      flag.rolloutPercentage = Number(btn.dataset.pct);
      flag.enabled = true;
      renderFlagDependent();
      await saveFlag();
    });
  });

  $("kill-btn").addEventListener("click", async () => {
    flag.enabled = false;
    renderFlagDependent();
    await saveFlag();
  });

  // Targeting inputs: parse the comma list on change (blur / Enter), then save.
  const parseInput = (el) => el.value.split(",").map((s) => s.trim()).filter(Boolean);
  $("allowlist-input").addEventListener("change", async (e) => {
    flag.allowlist = parseInput(e.target);
    renderFlagDependent();
    await saveFlag();
  });
  $("blocklist-input").addEventListener("change", async (e) => {
    flag.blocklist = parseInput(e.target);
    renderFlagDependent();
    await saveFlag();
  });

  $("sim-btn").addEventListener("click", async (e) => {
    const btn = e.target;
    btn.disabled = true;
    btn.textContent = "Generating…";
    const res = await fetch(`${API}/api/flags/${FLAG_KEY}/simulate`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ users: 400 }),
    });
    if (res.ok) {
      renderExperiment(await res.json());
      toast("Recorded 400 events");
    }
    btn.disabled = false;
    btn.textContent = "📈 Generate 400 events";
  });
}

// --- toast -------------------------------------------------------------------

let toastTimer;
function toast(msg) {
  const t = $("toast");
  t.textContent = msg;
  t.classList.add("show");
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => t.classList.remove("show"), 1800);
}

// --- boot --------------------------------------------------------------------

async function boot() {
  wire();
  await loadFlag();
  await loadUsers();
  renderFlagDependent();
  await loadAnalytics();
  await loadExperiment();
  await loadHistory();

  // Poll analytics + user list so the dashboard feels live during the demo.
  setInterval(async () => {
    await loadUsers();
    renderUsersTable();
    renderGrid();
    await loadAnalytics();
    await loadExperiment();
  }, 2000);
}

boot();
