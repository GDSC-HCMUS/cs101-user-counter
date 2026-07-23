package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"usercounter/internal/api"
	"usercounter/internal/db"
)

// ---------------------------------------------------------------------------
// INTEGRATION TESTS
//
// Unlike a unit test, an integration test checks that several real pieces work
// TOGETHER: the HTTP router, the request handlers, and a real SQLite database.
// We start an in-process test server (httptest) backed by a fresh database file
// in a temp directory, then talk to it over real HTTP.
//
// Run just these:   go test ./internal/api/ -v
// ---------------------------------------------------------------------------

// newTestServer spins up the full API against a brand-new SQLite database.
// t.TempDir() is cleaned up automatically, so every test starts empty.
func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "test.db")
	database, err := db.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.Migrate(database); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := db.Seed(database); err != nil {
		t.Fatalf("seed: %v", err)
	}
	t.Cleanup(func() { database.Close() })

	srv := httptest.NewServer(api.NewServer(database, "")) // "" = no static files
	t.Cleanup(srv.Close)
	return srv
}

// counterResponse mirrors the JSON the API returns for a counter.
type counterResponse struct {
	ID    string `json:"id"`
	Value int64  `json:"value"`
}

// The full lifecycle a user performs: create -> increment (x3) -> get -> delete.
// This is the single most valuable integration test: it exercises every counter
// endpoint and the database in one realistic flow.
func TestCounterLifecycle(t *testing.T) {
	srv := newTestServer(t)

	// 1) CREATE
	res, err := http.Post(srv.URL+"/api/counters", "application/json",
		bytes.NewBufferString(`{"id":"demo-counter"}`))
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create: want 201, got %d", res.StatusCode)
	}
	var created counterResponse
	decode(t, res, &created)
	if created.ID != "demo-counter" || created.Value != 0 {
		t.Fatalf("create: want {demo-counter,0}, got %+v", created)
	}

	// 2) INCREMENT three times; value should climb 1 -> 2 -> 3.
	for want := int64(1); want <= 3; want++ {
		res, err := http.Post(srv.URL+"/api/counters/demo-counter/increment", "", nil)
		if err != nil {
			t.Fatalf("increment request: %v", err)
		}
		var c counterResponse
		decode(t, res, &c)
		if c.Value != want {
			t.Fatalf("increment: want value %d, got %d", want, c.Value)
		}
	}

	// 3) GET the current value.
	res, err = http.Get(srv.URL + "/api/counters/demo-counter")
	if err != nil {
		t.Fatalf("get request: %v", err)
	}
	var got counterResponse
	decode(t, res, &got)
	if got.Value != 3 {
		t.Fatalf("get: want value 3, got %d", got.Value)
	}

	// 4) DELETE it.
	req, _ := http.NewRequest(http.MethodDelete, srv.URL+"/api/counters/demo-counter", nil)
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("delete request: %v", err)
	}
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("delete: want 204, got %d", res.StatusCode)
	}

	// 5) GET again -> 404, because it's gone.
	res, err = http.Get(srv.URL + "/api/counters/demo-counter")
	if err != nil {
		t.Fatalf("get-after-delete request: %v", err)
	}
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("get after delete: want 404, got %d", res.StatusCode)
	}
}

// Creating a counter with an illegal custom id must 400. This proves the pure
// counter.ValidateID logic (covered exhaustively by the UNIT tests) is actually
// wired into the create endpoint -- the seam a unit test alone can't check.
func TestCreateCounterRejectsInvalidID(t *testing.T) {
	srv := newTestServer(t)
	res, err := http.Post(srv.URL+"/api/counters", "application/json",
		bytes.NewBufferString(`{"id":"has a space"}`))
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid id: want 400, got %d", res.StatusCode)
	}
}

// Incrementing a counter that was never created must 404 rather than silently
// creating one. Error cases matter as much as happy paths.
func TestIncrementMissingCounterReturns404(t *testing.T) {
	srv := newTestServer(t)
	res, err := http.Post(srv.URL+"/api/counters/nope/increment", "", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("want 404, got %d", res.StatusCode)
	}
}

// The feature-flag endpoint must return "new" for someone below the rollout and
// "old" once we disable the flag. This proves the API layer wires the pure
// Evaluate() logic to real, stored config.
func TestFlagEvaluateAndKillSwitch(t *testing.T) {
	srv := newTestServer(t)
	key := db.DefaultFlagKey

	// Seed defaults: enabled at 30%. Find a user who is currently "new" by
	// bumping the rollout to 100% first, then reason about the kill switch.
	setFlag(t, srv, key, true, 100)
	eval := evaluate(t, srv, key, "alice")
	if eval.Variant != "new" {
		t.Fatalf("at 100%%, alice should be new, got %q", eval.Variant)
	}

	// Kill switch: disable the flag -> everyone is "old", even at 100%.
	setFlag(t, srv, key, false, 100)
	eval = evaluate(t, srv, key, "alice")
	if eval.Variant != "old" {
		t.Fatalf("with kill switch on, alice should be old, got %q", eval.Variant)
	}
}

// Analytics should count the distinct users we've evaluated.
func TestFlagAnalyticsCountsUsers(t *testing.T) {
	srv := newTestServer(t)
	key := db.DefaultFlagKey

	for _, u := range []string{"alice", "bob", "carol", "alice"} { // alice twice
		evaluate(t, srv, key, u)
	}

	res, err := http.Get(srv.URL + "/api/flags/" + key + "/analytics")
	if err != nil {
		t.Fatalf("analytics request: %v", err)
	}
	var a struct {
		TotalEvaluations int `json:"totalEvaluations"`
		UniqueUsers      int `json:"uniqueUsers"`
	}
	decode(t, res, &a)
	if a.TotalEvaluations != 4 {
		t.Errorf("want 4 total evaluations, got %d", a.TotalEvaluations)
	}
	if a.UniqueUsers != 3 { // alice, bob, carol
		t.Errorf("want 3 unique users, got %d", a.UniqueUsers)
	}
}

// Simulating traffic then reading the experiment summary should report both
// arms with exposure counts -- the platform's tracking, no verdict.
func TestSimulateAndExperimentSummary(t *testing.T) {
	srv := newTestServer(t)
	key := db.DefaultFlagKey

	body, _ := json.Marshal(map[string]int{"users": 400})
	res, err := http.Post(srv.URL+"/api/flags/"+key+"/simulate", "application/json",
		bytes.NewReader(body))
	if err != nil {
		t.Fatalf("simulate request: %v", err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("simulate: want 200, got %d", res.StatusCode)
	}

	var sum struct {
		New         struct{ Exposed int `json:"exposed"` } `json:"new"`
		Old         struct{ Exposed int `json:"exposed"` } `json:"old"`
		TotalEvents int                                     `json:"totalEvents"`
	}
	get, err := http.Get(srv.URL + "/api/flags/" + key + "/experiment")
	if err != nil {
		t.Fatalf("experiment request: %v", err)
	}
	decode(t, get, &sum)

	if sum.TotalEvents != 400 {
		t.Errorf("total events = %d, want 400", sum.TotalEvents)
	}
	if sum.New.Exposed == 0 || sum.Old.Exposed == 0 {
		t.Errorf("both arms should have exposures, got new=%d old=%d", sum.New.Exposed, sum.Old.Exposed)
	}
}

// Targeting: an allowlisted user is served "new" even at 0% rollout.
func TestTargetingAllowlistOverridesRollout(t *testing.T) {
	srv := newTestServer(t)
	key := db.DefaultFlagKey

	// 0% rollout, but "carol" is on the allowlist.
	body, _ := json.Marshal(map[string]any{
		"enabled": true, "rolloutPercentage": 0, "allowlist": []string{"carol"},
	})
	req, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/flags/"+key, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if _, err := http.DefaultClient.Do(req); err != nil {
		t.Fatalf("update request: %v", err)
	}

	if eval := evaluate(t, srv, key, "carol"); eval.Variant != "new" {
		t.Errorf("allowlisted carol at 0%% should be new, got %q", eval.Variant)
	}
	if eval := evaluate(t, srv, key, "bob"); eval.Variant != "old" {
		t.Errorf("non-targeted bob at 0%% should be old, got %q", eval.Variant)
	}
}

// Audit log: a change is recorded, and restoring a past version re-applies it.
func TestHistoryAndRestore(t *testing.T) {
	srv := newTestServer(t)
	key := db.DefaultFlagKey

	// Seeded flag starts at 30%. Change it to 90%.
	setFlag(t, srv, key, true, 90)

	// History should now contain that change (newest first).
	var history []struct {
		ID       int64 `json:"id"`
		Snapshot struct {
			RolloutPercentage int `json:"rolloutPercentage"`
		} `json:"snapshot"`
	}
	get, err := http.Get(srv.URL + "/api/flags/" + key + "/history")
	if err != nil {
		t.Fatalf("history request: %v", err)
	}
	decode(t, get, &history)
	if len(history) == 0 {
		t.Fatalf("expected at least one history entry")
	}
	if history[0].Snapshot.RolloutPercentage != 90 {
		t.Fatalf("newest snapshot should be 90%%, got %d", history[0].Snapshot.RolloutPercentage)
	}

	// Restore that 90% snapshot after moving to something else.
	setFlag(t, srv, key, true, 10)
	restoreID := history[0].ID
	body, _ := json.Marshal(map[string]int64{"version": restoreID})
	res, err := http.Post(srv.URL+"/api/flags/"+key+"/restore", "application/json",
		bytes.NewReader(body))
	if err != nil {
		t.Fatalf("restore request: %v", err)
	}
	var restored struct {
		RolloutPercentage int `json:"rolloutPercentage"`
	}
	decode(t, res, &restored)
	if restored.RolloutPercentage != 90 {
		t.Errorf("after restore, rollout = %d%%, want 90%%", restored.RolloutPercentage)
	}
}

// --- test helpers ---

func decode(t *testing.T, res *http.Response, v any) {
	t.Helper()
	defer res.Body.Close()
	if err := json.NewDecoder(res.Body).Decode(v); err != nil {
		t.Fatalf("decode response: %v", err)
	}
}

type evalResponse struct {
	Variant string `json:"variant"`
	On      bool   `json:"on"`
	Bucket  int    `json:"bucket"`
}

func evaluate(t *testing.T, srv *httptest.Server, key, user string) evalResponse {
	t.Helper()
	res, err := http.Get(srv.URL + "/api/flags/" + key + "/evaluate?userId=" + user)
	if err != nil {
		t.Fatalf("evaluate request: %v", err)
	}
	var e evalResponse
	decode(t, res, &e)
	return e
}

func setFlag(t *testing.T, srv *httptest.Server, key string, enabled bool, pct int) {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"enabled": enabled, "rolloutPercentage": pct})
	req, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/flags/"+key, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("set flag request: %v", err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("set flag: want 200, got %d", res.StatusCode)
	}
	res.Body.Close()
}
