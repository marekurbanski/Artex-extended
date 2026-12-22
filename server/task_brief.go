package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/Autumn-27/artex/db"
)

const (
	maxTaskBriefRunes        = 20000
	maxTaskBriefRequestBytes = 128 << 10
)

// updateTaskBrief edits the task's description and goal (the brief the planner
// works from). The new goal is picked up by the planner on its next round.
func (s *Server) updateTaskBrief(w http.ResponseWriter, r *http.Request) {
	taskID := r.PathValue("id")
	t, ok := s.m.Task(taskID)
	if !ok {
		writeErr(w, http.StatusNotFound, "task not found")
		return
	}
	idNum, err := parseTaskID(taskID)
	if err != nil {
		writeErr(w, http.StatusNotFound, "task not found")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxTaskBriefRequestBytes)
	var req struct {
		Description     *string `json:"description"`
		Goal            *string `json:"goal"`
		RegenerateGoals bool    `json:"regenerate_goals"` // re-decompose the goal into new open goals; old open goals are replaced
	}
	if err := decode(w, r, &req); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeErr(w, http.StatusRequestEntityTooLarge, "request body too large")
		} else {
			writeErr(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	s.m.mu.RLock()
	desc, goal := t.Description, t.Goal
	s.m.mu.RUnlock()
	if req.Description != nil {
		desc = strings.TrimSpace(*req.Description)
	}
	if req.Goal != nil {
		goal = strings.TrimSpace(*req.Goal)
	}
	if strings.TrimSpace(goal) == "" {
		writeErr(w, http.StatusBadRequest, "goal cannot be empty: the planner needs a goal to work towards")
		return
	}
	if utf8.RuneCountInString(desc) > maxTaskBriefRunes || utf8.RuneCountInString(goal) > maxTaskBriefRunes {
		writeErr(w, http.StatusBadRequest, "description and goal must each be at most 20000 characters")
		return
	}
	if err := s.m.pg.UpdateTaskBrief(r.Context(), idNum, desc, goal); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.m.mu.Lock()
	oldDesc, oldGoal := t.Description, t.Goal
	t.Description = desc
	t.Goal = goal
	s.m.mu.Unlock()
	changed := oldDesc != desc || oldGoal != goal
	if changed {
		t.NotifyTaskBriefEdited(oldDesc, desc, oldGoal, goal) // planner re-judges goals/directions on its next round
		// Only a real change revives a completed/paused task: a save with no edits must not restart work.
		s.reviveTask(t)
	}
	regenerated := 0
	if req.RegenerateGoals && changed {
		if !s.engine.beginTaskOperation(t.ID) {
			writeErr(w, http.StatusConflict, "Task is being deleted; brief saved but goals were not regenerated")
			return
		}
		n, err := s.regenerateTaskGoals(r.Context(), t)
		s.engine.decInflight(t.ID)
		if err != nil {
			// The brief is already saved: report the failed regeneration as a field, not as a failed save.
			writeJSON(w, http.StatusOK, map[string]any{"description": desc, "goal": goal, "regenerated_goals": n, "regeneration_error": err.Error()})
			return
		}
		regenerated = n
	}
	writeJSON(w, http.StatusOK, map[string]any{"description": desc, "goal": goal, "regenerated_goals": regenerated})
}

// regenerateTaskGoals decomposes the task's current goal into new goals, saves
// them, and only then removes the previous open goals. Met or waived goals stay.
func (s *Server) regenerateTaskGoals(ctx context.Context, t *Task) (int, error) {
	specs, err := s.createGoals(ctx, t, nil)
	if err != nil {
		return 0, fmt.Errorf("decompose goal: %w", err)
	}
	old, err := t.Store.ListByKind(db.KindGoal, 500)
	if err != nil {
		return 0, fmt.Errorf("list goals: %w", err)
	}
	var oldOpen []int64
	for _, n := range old {
		if n.State == "open" {
			oldOpen = append(oldOpen, n.ID)
		}
	}
	origin, _ := t.Store.OriginFactID()
	texts := make([]string, 0, len(specs))
	for _, sp := range specs {
		payload := map[string]any{"text": sp.Text}
		if sp.VulnClass != "" {
			payload["vulnclass"] = sp.VulnClass
		}
		id, err := t.Store.AddGoal(payload, "system")
		if err != nil {
			return len(texts), fmt.Errorf("save new goal: %w", err)
		}
		if origin > 0 && id > 0 {
			_ = t.Store.Link(origin, db.RelSpawns, id)
		}
		texts = append(texts, sp.Text)
	}
	for _, id := range oldOpen {
		if err := t.Store.DeleteGoal(id); err != nil {
			return len(texts), fmt.Errorf("remove previous goal %d: %w", id, err)
		}
	}
	t.NotifyGoal(texts)
	s.reviveTask(t)
	return len(texts), nil
}
