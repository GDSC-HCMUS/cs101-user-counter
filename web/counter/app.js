// app.js — the User Counter frontend.
//
// Flow:
//   1. Sign in with a username -> we create that counter (or reuse it if it
//      already exists), and remember it so a page reload keeps you signed in.
//   2. Increment your counter. A feature flag decides the button's COLOR:
//      grey (old experience) or red (new experience). The counter itself
//      behaves identically either way.
//   3. Reload the page after the team changes the rollout to watch grey -> red.
//
// The variant is decided by the BACKEND (GET .../evaluate), so the page always
// shows exactly what the server would serve a real user.

const FLAG_KEY = "new-button-color";
const API = ""; // same origin
const $ = (id) => document.getElementById(id);

let currentUser = localStorage.getItem("uc_user") || "";

// --- API ---------------------------------------------------------------------

async function getCounter(id) {
  const res = await fetch(`${API}/api/counters/${encodeURIComponent(id)}`);
  if (!res.ok) return null;
  return res.json();
}

async function evaluate(id) {
  const res = await fetch(`${API}/api/flags/${FLAG_KEY}/evaluate?userId=${encodeURIComponent(id)}`);
  return res.json();
}

// Create the counter, or reuse it if the id is already taken. The backend
// returns 201 (created), 409 (already exists) or 400 (invalid id).
async function signIn(id) {
  const res = await fetch(`${API}/api/counters`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ id }),
  });
  if (res.status === 201 || res.status === 409) return { ok: true };
  if (res.status === 400) {
    return { ok: false, error: "Only letters, digits, “_” and “-” (max 64 characters)." };
  }
  return { ok: false, error: "Something went wrong — please try again." };
}

// --- screens -----------------------------------------------------------------

function showScreen(which) {
  $("screen-signin").classList.toggle("active", which === "signin");
  $("screen-counter").classList.toggle("active", which === "counter");
}

// --- counter screen ----------------------------------------------------------

// Fetch the current value AND the feature-flag variant, then paint the screen.
async function refresh() {
  const [counter, evalResult] = await Promise.all([
    getCounter(currentUser),
    evaluate(currentUser),
  ]);

  $("user-name").textContent = currentUser;
  $("user-bucket").textContent = `bucket ${evalResult.bucket}`;
  $("counter-value").textContent = counter ? counter.value : "0";

  const btn = $("btn-increment");
  const banner = $("variant-banner");
  if (evalResult.variant === "new") {
    btn.className = "btn-increment variant-new";
    banner.className = "variant-banner new";
    banner.innerHTML = `🔴 You're in the <b>NEW</b> experience — the red button.`;
  } else {
    btn.className = "btn-increment variant-old";
    banner.className = "variant-banner";
    banner.innerHTML = `⚪ Classic experience — the grey button.`;
  }
}

async function increment() {
  const res = await fetch(`${API}/api/counters/${encodeURIComponent(currentUser)}/increment`, {
    method: "POST",
  });
  if (res.ok) {
    const c = await res.json();
    $("counter-value").textContent = c.value;
  }
}

function signOut() {
  localStorage.removeItem("uc_user");
  currentUser = "";
  $("signin-input").value = "";
  $("signin-error").textContent = "";
  showScreen("signin");
  $("signin-input").focus();
}

// --- boot --------------------------------------------------------------------

function wireSignIn() {
  $("signin-form").addEventListener("submit", async (e) => {
    e.preventDefault();
    const id = $("signin-input").value.trim();
    const errEl = $("signin-error");
    if (!id) {
      errEl.textContent = "Please enter a username.";
      return;
    }
    errEl.textContent = "";

    const btn = $("signin-btn");
    btn.disabled = true;
    const { ok, error } = await signIn(id);
    btn.disabled = false;
    if (!ok) {
      errEl.textContent = error;
      return;
    }

    currentUser = id;
    localStorage.setItem("uc_user", id);
    showScreen("counter");
    await refresh();
  });
}

async function boot() {
  wireSignIn();
  $("btn-increment").onclick = increment;
  $("btn-refresh").onclick = () => location.reload();
  $("btn-signout").onclick = signOut;

  if (currentUser) {
    // Ensure the counter still exists (it may have been wiped by `make reset`).
    const { ok } = await signIn(currentUser);
    if (ok) {
      showScreen("counter");
      await refresh();
      return;
    }
    // Stored name is somehow invalid now — fall back to the sign-in screen.
    signOut();
    return;
  }

  showScreen("signin");
  $("signin-input").focus();
}

boot();
