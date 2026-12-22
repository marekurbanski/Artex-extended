package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

// UpdateTaskBrief rewrites a task's description and goal everywhere they are
// stored: tasks, the owning exploration, and the exploration's origin node
// (whose summary embeds them). Goals/intents/findings are not touched.
func (d *DB) UpdateTaskBrief(ctx context.Context, taskID int64, description, goal string) error {
	tx, err := d.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var expID int64
	if err := tx.QueryRowContext(ctx, `SELECT exploration_id FROM tasks WHERE id=$1 AND deleted_at IS NULL FOR UPDATE`, taskID).Scan(&expID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE tasks SET description=$2, goal=$3 WHERE id=$1`, taskID, description, goal); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE explorations SET description=$2, goal=$3 WHERE id=$1`, expID, description, goal); err != nil {
		return err
	}

	var originID int64
	var raw []byte
	err = tx.QueryRowContext(ctx, `SELECT id, payload FROM exploration_nodes WHERE exploration_id=$1 AND state='origin' ORDER BY id LIMIT 1`, expID).Scan(&originID, &raw)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if err == nil {
		payload := map[string]any{}
		if len(raw) > 0 {
			if err := json.Unmarshal(raw, &payload); err != nil {
				return fmt.Errorf("origin payload: %w", err)
			}
		}
		payload["summary"] = "Task origin: " + description + "; Goal: " + goal
		payload["description"] = description
		payload["goal"] = goal
		out, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE exploration_nodes SET payload=$2 WHERE id=$1`, originID, out); err != nil {
			return err
		}
	}
	return tx.Commit()
}
