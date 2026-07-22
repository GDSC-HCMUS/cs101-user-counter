// dashboard.js — the feature-flag admin UI.
//
// Two data sources:
//  * the flag config + analytics come from the backend API;
//  * the bucket grid and per-user variants are computed IN THE BROWSER using
//    bucket.js, so they update instantly as you drag the slider (no network).

const FLAG_KEY = "new-button-color";
const API = "";
const $ = (id) => document.getElementById(id);

let flag = { key: FLAG_KEY, enabled: true, rolloutPercentage: 30 };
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
    body: JSON.stringify({ enabled: flag.enabled, rolloutPercentage: flag.rolloutPercentage }),
  });
  toast(`Saved · ${flag.enabled ? flag.rolloutPercentage + "%" : "OFF"}`);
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
}

function renderGrid() {
  const grid = $("bucket-grid");
  grid.innerHTML = "";
  // Map bucket -> user id for annotation.
  const byBucket = {};
  users.forEach((u) => { byBucket[u.bucket] = u.id; });

  for (let i = 0; i < 100; i++) {
    const cell = document.createElement("div");
    const lit = flag.enabled && i < flag.rolloutPercentage;
    cell.className = "bucket-cell" + (lit ? " on" : "");
    if (byBucket[i] !== undefined) {
      cell.classList.add("user");
      cell.textContent = byBucket[i].slice(0, 2);
      cell.title = `${byBucket[i]} (bucket ${i})`;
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

  // Poll analytics + user list so the dashboard feels live during the demo.
  setInterval(async () => {
    await loadUsers();
    renderUsersTable();
    renderGrid();
    await loadAnalytics();
  }, 2000);
}

boot();
