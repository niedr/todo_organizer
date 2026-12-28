package accounts

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

// Additive state: a missing row is an open root task (existing V3 data).
// Parent links are immutable through the API. New IDs can only refer to an
// existing task, so API writes cannot create cycles; arbitrary SQL still can.
const taskStatesDDL = `CREATE TABLE task_states (task_id TEXT NOT NULL PRIMARY KEY, account_id TEXT NOT NULL, parent_id TEXT, completed INTEGER NOT NULL DEFAULT 0 CHECK(completed IN (0,1)), CHECK(parent_id IS NULL OR parent_id != task_id), FOREIGN KEY(task_id,account_id) REFERENCES tasks(id,account_id) ON DELETE CASCADE, FOREIGN KEY(parent_id,account_id) REFERENCES tasks(id,account_id))`

func migrateWorkspaceV4(tx *sql.Tx) error {
	var applied int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM main.schema_migrations WHERE version=4`).Scan(&applied); err != nil {
		return err
	}
	var ddl string
	err := tx.QueryRow(`SELECT sql FROM main.sqlite_master WHERE type='table' AND name='task_states'`).Scan(&ddl)
	if applied != 0 {
		if err != nil || normalizedWorkspaceDDL(ddl) != normalizedWorkspaceDDL(taskStatesDDL) {
			return errors.New("unsupported database schema: unexpected workspace table task_states")
		}
		var indexDDL string
		if err := tx.QueryRow(`SELECT sql FROM main.sqlite_master WHERE type='index' AND name='task_states_parent_idx' AND tbl_name='task_states'`).Scan(&indexDDL); err != nil || normalizedWorkspaceDDL(indexDDL) != normalizedWorkspaceDDL(`CREATE INDEX task_states_parent_idx ON task_states(account_id,parent_id)`) {
			return errors.New("unsupported database schema: unexpected task state index")
		}
		return nil
	}
	var existing int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM main.sqlite_master WHERE name IN ('task_states','task_states_parent_idx')`).Scan(&existing); err != nil {
		return err
	}
	if existing != 0 {
		return errors.New("unsupported database schema: migration 4 objects already exist")
	}
	for _, q := range []string{taskStatesDDL, `CREATE INDEX task_states_parent_idx ON task_states(account_id,parent_id)`} {
		if _, err := tx.Exec(q); err != nil {
			return err
		}
	}
	_, err = tx.Exec(`INSERT INTO main.schema_migrations(version,applied_at) VALUES(4,?)`, time.Now().Unix())
	return err
}

func (h *Handler) patchTask(w http.ResponseWriter, r *http.Request, a account, id string) {
	// RawMessage distinguishes missing, null and false. Null is not an update.
	var in struct {
		planInput
		Title     json.RawMessage `json:"title"`
		Completed json.RawMessage `json:"completed"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	var title string
	var completed bool
	if !in.planInput.valid() || (!in.planInput.present() && len(in.Title) == 0 && len(in.Completed) == 0) || len(in.Title) > 0 && (string(in.Title) == "null" || json.Unmarshal(in.Title, &title) != nil || !validName(title)) || len(in.Completed) > 0 && (string(in.Completed) == "null" || json.Unmarshal(in.Completed, &completed) != nil) {
		writeError(w, 400, "invalid task update")
		return
	}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, 500, "internal error")
		return
	}
	defer tx.Rollback()
	var found int
	if err := tx.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM tasks WHERE id=? AND account_id=?`, id, a.ID).Scan(&found); err != nil {
		writeError(w, 500, "internal error")
		return
	}
	if found != 1 {
		writeError(w, 404, "not found")
		return
	}
	if len(in.Title) > 0 {
		if err := exactlyOne(tx.ExecContext(r.Context(), `UPDATE tasks SET title=? WHERE id=? AND account_id=?`, strings.TrimSpace(title), id, a.ID)); err != nil {
			writeError(w, 500, "internal error")
			return
		}
	}
	if len(in.Completed) > 0 {
		// Explicit target state, never a toggle; do not change the parent on retry.
		res, err := tx.ExecContext(r.Context(), `INSERT INTO task_states(task_id,account_id,completed) VALUES(?,?,?) ON CONFLICT(task_id) DO UPDATE SET completed=excluded.completed WHERE task_states.account_id=excluded.account_id`, id, a.ID, completed)
		if err != nil {
			writeError(w, 500, "internal error")
			return
		}
		n, err := res.RowsAffected()
		if err != nil || n != 1 {
			writeError(w, 500, "internal error")
			return
		}
	}
	if completed {
		if _, err := tx.ExecContext(r.Context(), `UPDATE work_blocks SET cancelled=1,version=version+1 WHERE account_id=? AND task_id=? AND cancelled=0 AND confirmed_at IS NULL AND start_at>=?`, a.ID, id, time.Now().Unix()); err != nil {
			writeError(w, 500, "internal error")
			return
		}
	}
	if err := in.planInput.save(r.Context(), tx, id, a.ID); err != nil {
		writeError(w, 500, "internal error")
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, 500, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
