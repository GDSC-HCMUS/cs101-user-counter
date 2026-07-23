package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"usercounter/internal/counter"
)

// POST /api/counters
// Optional body: {"id": "alice"}. If id is omitted, a random one is generated.
func (s *Server) handleCreateCounter(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID string `json:"id"`
	}
	// An empty body is fine; ignore decode errors for that case.
	_ = json.NewDecoder(r.Body).Decode(&body)

	id := body.ID
	if id == "" {
		id = counter.NewID() // generated ids are always valid, so no need to check
	} else if err := counter.ValidateID(id); err != nil {
		// A user-supplied id runs through the same PURE validation we unit-test.
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	c, err := s.counters.Create(id)
	if errors.Is(err, counter.ErrExists) {
		writeError(w, http.StatusConflict, "counter already exists")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

// GET /api/counters
func (s *Server) handleListCounters(w http.ResponseWriter, r *http.Request) {
	list, err := s.counters.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// GET /api/counters/{id}
func (s *Server) handleGetCounter(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := s.counters.Get(id)
	if errors.Is(err, counter.ErrNotFound) {
		writeError(w, http.StatusNotFound, "counter not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, c)
}

// POST /api/counters/{id}/increment
func (s *Server) handleIncrementCounter(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := s.counters.Increment(id)
	if errors.Is(err, counter.ErrNotFound) {
		writeError(w, http.StatusNotFound, "counter not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, c)
}

// DELETE /api/counters/{id}
func (s *Server) handleDeleteCounter(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	err := s.counters.Delete(id)
	if errors.Is(err, counter.ErrNotFound) {
		writeError(w, http.StatusNotFound, "counter not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
