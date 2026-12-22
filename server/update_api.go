package server

import (
	"net/http"
	"time"
)

// GET /api/update: cached update status (the first call after startup has
// already been checked in the background).
func (s *Server) updateStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, updates.status(BuildVersion))
}

// POST /api/update/check: fetch the latest release now.
func (s *Server) updateCheckNow(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, updates.forceCheck(r.Context(), time.Now(), BuildVersion))
}
