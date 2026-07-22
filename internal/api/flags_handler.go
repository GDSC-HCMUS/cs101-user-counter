package api

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"usercounter/internal/flags"
)

// GET /api/flags/{key}
func (s *Server) handleGetFlag(w http.ResponseWriter, r *http.Request) {
	f, err := s.flags.Get(r.PathValue("key"))
	if errors.Is(err, flags.ErrNotFound) {
		writeError(w, http.StatusNotFound, "flag not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, f)
}

// PUT /api/flags/{key}
// Body: {"enabled": true, "rolloutPercentage": 60,
//        "allowlist": ["steve"], "blocklist": ["bob"], "actor": "admin"}
// This is what the dashboard calls when you change the switch, slider, or
// targeting rules. Every change is recorded in the audit log.
func (s *Server) handleUpdateFlag(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Enabled           bool     `json:"enabled"`
		RolloutPercentage int      `json:"rolloutPercentage"`
		Allowlist         []string `json:"allowlist"`
		Blocklist         []string `json:"blocklist"`
		Actor             string   `json:"actor"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	actor := body.Actor
	if actor == "" {
		actor = "admin"
	}

	cfg := flags.FlagConfig{
		Enabled:           body.Enabled,
		RolloutPercentage: body.RolloutPercentage,
		Allowlist:         body.Allowlist,
		Blocklist:         body.Blocklist,
	}
	f, err := s.flags.Update(r.PathValue("key"), cfg, actor)
	if errors.Is(err, flags.ErrNotFound) {
		writeError(w, http.StatusNotFound, "flag not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, f)
}

// GET /api/flags/{key}/evaluate?userId=alice
// Returns which variant this user gets, and records it for analytics.
// The counter frontend calls this to decide the button color.
func (s *Server) handleEvaluateFlag(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("userId")
	if userID == "" {
		writeError(w, http.StatusBadRequest, "missing userId query parameter")
		return
	}

	f, err := s.flags.Get(r.PathValue("key"))
	if errors.Is(err, flags.ErrNotFound) {
		writeError(w, http.StatusNotFound, "flag not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	eval := flags.Evaluate(f, userID)

	// Record the evaluation for the dashboard's analytics. This is best-effort:
	// a logging hiccup should never break the user's request.
	if err := s.flags.LogEvaluation(eval); err != nil {
		// Log-and-continue; the user still gets their variant.
		writeJSON(w, http.StatusOK, eval)
		return
	}
	writeJSON(w, http.StatusOK, eval)
}

// GET /api/flags/{key}/analytics
func (s *Server) handleFlagAnalytics(w http.ResponseWriter, r *http.Request) {
	f, err := s.flags.Get(r.PathValue("key"))
	if errors.Is(err, flags.ErrNotFound) {
		writeError(w, http.StatusNotFound, "flag not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	a, err := s.flags.Analytics(f)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, a)
}

// GET /api/flags/{key}/experiment
// Returns the platform's exposure/conversion tracking -- raw counts, no verdict.
func (s *Server) handleExperimentSummary(w http.ResponseWriter, r *http.Request) {
	res, err := s.flags.Summary(r.PathValue("key"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// POST /api/flags/{key}/simulate
// Body: {"users": 400}. Records a fresh batch of synthetic exposure/conversion
// events -- standing in for real traffic flowing through the platform.
func (s *Server) handleSimulate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Users int `json:"users"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)

	n := body.Users
	if n <= 0 {
		n = 400
	}
	if n > 20000 {
		n = 20000 // keep the demo snappy
	}

	key := r.PathValue("key")
	if err := s.flags.Simulate(key, n); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	res, err := s.flags.Summary(key)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// GET /api/flags/{key}/events.csv
// Exports the raw exposure/conversion events as CSV -- what the platform hands
// to the analytics/data-science team to actually judge the experiment.
func (s *Server) handleExportEvents(w http.ResponseWriter, r *http.Request) {
	events, err := s.flags.Events(r.PathValue("key"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", `attachment; filename="experiment_events.csv"`)
	cw := csv.NewWriter(w)
	cw.Write([]string{"variant", "converted", "ts"})
	for _, e := range events {
		cw.Write([]string{e.Variant, strconv.FormatBool(e.Converted), e.TS.Format(time.RFC3339)})
	}
	cw.Flush()
}

// GET /api/flags/{key}/history
// Returns the audit log for a flag, newest first.
func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	history, err := s.flags.History(r.PathValue("key"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, history)
}

// POST /api/flags/{key}/restore
// Body: {"version": 3}. Re-applies a past configuration snapshot.
func (s *Server) handleRestore(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Version int64  `json:"version"`
		Actor   string `json:"actor"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	actor := body.Actor
	if actor == "" {
		actor = "admin"
	}

	f, err := s.flags.Restore(r.PathValue("key"), body.Version, actor)
	if errors.Is(err, flags.ErrNotFound) {
		writeError(w, http.StatusNotFound, "flag or change not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, f)
}
