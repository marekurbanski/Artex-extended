package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

// updateTaskCompany changes which company a task is scoped to. The new company is
// added through the normal operator scope path first (existence check, operator
// approval and egress snapshot), then every other company row of this task is
// removed, so a failure leaves the old company in place.
func (s *Server) updateTaskCompany(w http.ResponseWriter, r *http.Request) {
	t, ok := s.m.Task(r.PathValue("id"))
	if !ok {
		writeErr(w, http.StatusNotFound, "task not found")
		return
	}
	as := s.m.Assets()
	if as == nil {
		writeErr(w, http.StatusServiceUnavailable, "asset store not enabled")
		return
	}
	taskID, err := parseTaskID(t.ID)
	if err != nil {
		writeErr(w, http.StatusNotFound, "task not found")
		return
	}
	var body struct {
		CompanyID *int64 `json:"company_id"` // null or 0 removes the company
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	wantID := int64(0)
	if body.CompanyID != nil {
		wantID = *body.CompanyID
	}
	if wantID > 0 {
		if _, err := as.AddOperatorScope(taskID, "company", strconv.FormatInt(wantID, 10), "company set by operator"); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	rows, err := as.ListTaskScope(taskID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	for _, row := range rows {
		if row.TaskID != taskID || row.Kind != "company" {
			continue
		}
		if row.CompanyID != nil && *row.CompanyID == wantID && wantID > 0 {
			continue
		}
		if _, err := as.DeleteTaskScope(taskID, row.ID); err != nil {
			writeErr(w, http.StatusInternalServerError, errors.Join(errors.New("remove previous company"), err).Error())
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]int64{"company_id": wantID})
}
