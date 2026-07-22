// Package api wires HTTP routes to the counter and flags stores.
package api

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"usercounter/internal/counter"
	"usercounter/internal/flags"
)

// Server is the application's HTTP handler.
type Server struct {
	counters *counter.Store
	flags    *flags.Store
	handler  http.Handler
}

// NewServer builds the router. webDir is the folder of static frontend files
// served at "/"; pass "" to disable static serving (useful in tests).
func NewServer(db *sql.DB, webDir string) *Server {
	s := &Server{
		counters: counter.NewStore(db),
		flags:    flags.NewStore(db),
	}

	mux := http.NewServeMux()

	// --- Counter API (the "system under test") ---
	mux.HandleFunc("POST /api/counters", s.handleCreateCounter)
	mux.HandleFunc("GET /api/counters", s.handleListCounters)
	mux.HandleFunc("GET /api/counters/{id}", s.handleGetCounter)
	mux.HandleFunc("POST /api/counters/{id}/increment", s.handleIncrementCounter)
	mux.HandleFunc("DELETE /api/counters/{id}", s.handleDeleteCounter)

	// --- Feature flag API ---
	mux.HandleFunc("GET /api/flags/{key}", s.handleGetFlag)
	mux.HandleFunc("PUT /api/flags/{key}", s.handleUpdateFlag)
	mux.HandleFunc("GET /api/flags/{key}/evaluate", s.handleEvaluateFlag)
	mux.HandleFunc("GET /api/flags/{key}/analytics", s.handleFlagAnalytics)

	// --- Experiment tracking (platform records assignments + events) ---
	mux.HandleFunc("GET /api/flags/{key}/experiment", s.handleExperimentSummary)
	mux.HandleFunc("POST /api/flags/{key}/simulate", s.handleSimulate)
	mux.HandleFunc("GET /api/flags/{key}/events.csv", s.handleExportEvents)

	// --- Audit log / change history ---
	mux.HandleFunc("GET /api/flags/{key}/history", s.handleHistory)
	mux.HandleFunc("POST /api/flags/{key}/restore", s.handleRestore)

	// --- Static frontend (counter app + dashboard) ---
	if webDir != "" {
		mux.Handle("/", http.FileServer(http.Dir(webDir)))
	}

	s.handler = withCORS(mux)
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.handler.ServeHTTP(w, r)
}

// withCORS allows the frontend to be hosted separately from the API (e.g. a
// dedicated client server on another port), which mirrors the system design
// User -> Client server -> Backend API server.
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// --- small JSON helpers ---

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v != nil {
		if err := json.NewEncoder(w).Encode(v); err != nil {
			log.Printf("write json: %v", err)
		}
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
