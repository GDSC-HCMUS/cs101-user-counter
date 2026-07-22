package api

import (
	"encoding/json"
	"errors"
	"net/http"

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
// Body: {"enabled": true, "rolloutPercentage": 60}
// This is what the dashboard calls when you move the slider or flip the switch.
func (s *Server) handleUpdateFlag(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Enabled           bool `json:"enabled"`
		RolloutPercentage int  `json:"rolloutPercentage"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	f, err := s.flags.Update(r.PathValue("key"), body.Enabled, body.RolloutPercentage)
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
