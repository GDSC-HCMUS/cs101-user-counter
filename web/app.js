// app.js — the User Counter frontend.
//
// Flow: pick a user (counter id) -> the app fetches that counter's value AND
// asks the backend which feature-flag variant the user gets. The variant only
// changes the Increment button's COLOR; the counter itself works the same.

const FLAG_KEY = "new-button-color";
const API = ""; // same origin

let currentUser = localStorage.getItem("uc_user") || "steve";
let flag = { key: FLAG_KEY, enabled: true, rolloutPercentage: 30 };

const $ = (id) => document.getElementById(id);

// --- API calls ---------------------------------------------------------------

async function api(path, opts) {
  const res = await fetch(API + path, opts);
  return res;
}

async function ensureCounter(id) {
  const res = await api(`/api/counters/${encodeURIComponent(id)}`);
  if (res.status === 404) {
    await api(`/api/counters`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ id }),
    });
  }
}

async function getCounter(id) {
  const res = await api(`/api/counters/${encodeURIComponent(id)}`);
  if (!res.ok) return null;
  return res.json();
}

async function getFlag() {
  const res = await api(`/api/flags/${FLAG_KEY}`);
  if (res.ok) flag = await res.json();
  return flag;
}

async function evaluate(id) {
  const res = await api(`/api/flags/${FLAG_KEY}/evaluate?userId=${encodeURIComponent(id)}`);
  return res.json();
}

// --- rendering ---------------------------------------------------------------

async function refresh() {
  await getFlag();
  const [counter, evalResult] = await Promise.all([getCounter(currentUser), evaluate(currentUser)]);

  $("user-name").textContent = currentUser;
  $("user-bucket").textContent = `bucket ${evalResult.bucket}`;
  $("counter-value").textContent = counter ? counter.value : "—";

  const btn = $("btn-increment");
  const banner = $("variant-banner");
  if (evalResult.variant === "new") {
    btn.className = "btn-increment variant-new";
    banner.className = "variant-banner new";
    banner.innerHTML = `✨ You're in the <b>NEW</b> experience &middot; bucket ${evalResult.bucket} &lt; rollout ${flag.rolloutPercentage}%`;
  } else {
    btn.className = "btn-increment variant-old";
    banner.className = "variant-banner";
    const why = flag.enabled
      ? `bucket ${evalResult.bucket} &ge; rollout ${flag.rolloutPercentage}%`
      : `feature turned off for everyone`;
    banner.innerHTML = `Classic experience &middot; ${why}`;
  }

  renderUserList();
}

function renderUserList() {
  const list = $("user-list");
  list.innerHTML = "";
  DEMO_USERS.forEach((u) => {
    const b = document.createElement("button");
    const variant = variantFor(flag, u);
    b.className = "user-btn" + (u === currentUser ? " active" : "");
    b.innerHTML = `<span class="dot ${variant}"></span> ${u}`;
    b.onclick = () => selectUser(u);
    list.appendChild(b);
  });
}

// --- actions -----------------------------------------------------------------

async function selectUser(id) {
  currentUser = id;
  localStorage.setItem("uc_user", id);
  await ensureCounter(id);
  await refresh();
}

async function increment() {
  const res = await api(`/api/counters/${encodeURIComponent(currentUser)}/increment`, { method: "POST" });
  if (res.ok) {
    const c = await res.json();
    $("counter-value").textContent = c.value;
  }
}

async function deleteCounter() {
  await api(`/api/counters/${encodeURIComponent(currentUser)}`, { method: "DELETE" });
  // Recreate a fresh counter with the same id so the app stays usable in the demo.
  await api(`/api/counters`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ id: currentUser }),
  });
  toast(`Deleted "${currentUser}" — started a fresh counter at 0`);
  await refresh();
}

async function newRandomUser() {
  const res = await api(`/api/counters`, { method: "POST" });
  if (res.ok) {
    const c = await res.json();
    if (!DEMO_USERS.includes(c.id)) DEMO_USERS.push(c.id);
    await selectUser(c.id);
    toast(`Created new user ${c.id}`);
  }
}

// --- toast -------------------------------------------------------------------

let toastTimer;
function toast(msg) {
  const t = $("toast");
  t.textContent = msg;
  t.classList.add("show");
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => t.classList.remove("show"), 2200);
}

// --- boot --------------------------------------------------------------------

// The demo users the backend seeds. We also fetch the live list so any extra
// counters created during the demo show up too.
let DEMO_USERS = ["steve", "amy", "quinn", "chris", "wendy", "ivan", "sam", "bob", "uma", "carol"];

async function boot() {
  $("btn-increment").onclick = increment;
  $("btn-refresh").onclick = refresh;
  $("btn-delete").onclick = deleteCounter;
  $("btn-new-user").onclick = newRandomUser;

  // Merge in whatever counters already exist on the server.
  const res = await api(`/api/counters`);
  if (res.ok) {
    const all = await res.json();
    all.forEach((c) => { if (!DEMO_USERS.includes(c.id)) DEMO_USERS.push(c.id); });
  }

  await selectUser(currentUser);
}

boot();
