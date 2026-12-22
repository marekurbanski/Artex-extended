package server

// In-place update: the panel never rebuilds itself. It only writes a request
// file into ARTEX_UPDATE_DIR, a directory the host shares with artex-updater.sh.
// The host script does the rebuild and the swap, and writes status.json and
// updater.json there, which this file reads back for the Update page.

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	updateRequestFile = "request.json"
	updateStatusFile  = "status.json"
	updateHeartbeat   = "updater.json"
	// The host script refreshes updater.json every few seconds while idle.
	updaterStaleAfter = 90 * time.Second
)

type updateJob struct {
	State        string `json:"state"`
	Step         string `json:"step"`
	Message      string `json:"message"`
	To           string `json:"to,omitempty"`
	Updated      string `json:"updated,omitempty"`
	UpdaterAlive bool   `json:"updater_alive"`
	Enabled      bool   `json:"enabled"`
}

func updateDir() string { return strings.TrimSpace(os.Getenv("ARTEX_UPDATE_DIR")) }

func readJSONFile(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

// updaterAlive reports whether the host script has written its heartbeat recently.
func updaterAlive(dir string, now time.Time) bool {
	st, err := os.Stat(filepath.Join(dir, updateHeartbeat))
	return err == nil && now.Sub(st.ModTime()) < updaterStaleAfter
}

// GET /api/update/job: progress of the last or current in-place update.
func (s *Server) updateJobStatus(w http.ResponseWriter, r *http.Request) {
	job := updateJob{State: "idle"}
	dir := updateDir()
	if dir == "" {
		writeJSON(w, http.StatusOK, job)
		return
	}
	job.Enabled = true
	job.UpdaterAlive = updaterAlive(dir, time.Now())
	var st updateJob
	if err := readJSONFile(filepath.Join(dir, updateStatusFile), &st); err == nil {
		job.State, job.Step, job.Message, job.To, job.Updated = st.State, st.Step, st.Message, st.To, st.Updated
	}
	writeJSON(w, http.StatusOK, job)
}

// POST /api/update/apply: ask the host updater to install the latest release.
func (s *Server) updateApply(w http.ResponseWriter, r *http.Request) {
	dir := updateDir()
	if dir == "" {
		writeErr(w, http.StatusConflict, "in-place updates are off: the panel was not started by artex-start.sh")
		return
	}
	now := time.Now()
	if !updaterAlive(dir, now) {
		writeErr(w, http.StatusConflict, "the update helper is not running on the host: run ./artex-start.sh")
		return
	}
	var cur updateJob
	if err := readJSONFile(filepath.Join(dir, updateStatusFile), &cur); err == nil && (cur.State == "running" || cur.State == "queued") {
		writeErr(w, http.StatusConflict, "an update is already running")
		return
	}
	latest := updates.status(BuildVersion)
	if !latest.UpdateAvailable {
		writeErr(w, http.StatusConflict, "no newer release is available")
		return
	}
	req := map[string]string{
		"requested_at": now.UTC().Format(time.RFC3339),
		"from":         BuildVersion,
		"to":           latest.Latest,
	}
	b, _ := json.Marshal(req)
	tmp := filepath.Join(dir, ".request.tmp")
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := os.Rename(tmp, filepath.Join(dir, updateRequestFile)); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"state": "queued", "to": latest.Latest})
}
