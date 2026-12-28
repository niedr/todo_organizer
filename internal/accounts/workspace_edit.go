package accounts

import (
	"database/sql"
	"errors"
	"net/http"
	"reflect"
)

// The editor submits the snapshot it opened. Compare inside the same
// transaction as the write, including labels and placement.
func (h *Handler) editTask(w http.ResponseWriter, r *http.Request, a account, id string) {
	var request struct {
		Base   *task            `json:"base"`
		Values *taskInput       `json:"values"`
		Blocks map[string]int64 `json:"blocks"`
	}
	// Two snapshots can each contain an 8k note and escaped JSON.
	if !decodeLimitedJSON(w, r, &request, 160*1024) {
		return
	}
	deleting := r.Method == http.MethodDelete
	if request.Base == nil || request.Base.ID != id || deleting != (request.Values == nil) || deleting != (request.Blocks != nil) {
		writeError(w, 400, "expected task snapshot and action")
		return
	}
	ctx := r.Context()
	fail := func() { writeError(w, 500, "internal error") }
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		fail()
		return
	}
	defer tx.Rollback()
	var current task
	err = current.scan(tx.QueryRowContext(ctx, taskSelect+" WHERE t.id=? AND t.account_id=?", id, a.ID))
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, 404, "not found")
		return
	}
	if err != nil {
		fail()
		return
	}
	current.LabelIDs, err = taskLabels(r, tx, a.ID, id)
	if err != nil {
		fail()
		return
	}
	if !reflect.DeepEqual(current, *request.Base) {
		writeError(w, 409, "task changed")
		return
	}
	if deleting {
		if !deleteSingleTask(w, r, tx, a, id, request.Blocks) {
			return
		}
	} else {
		in := request.Values
		if in.ParentID != current.ParentID || in.LabelIDs == nil || !in.Estimate.present || !in.Remaining.present || !in.Wish.present || !in.Due.present {
			writeError(w, 400, "incomplete task or changed parent")
			return
		}
		if !in.validate(w) || !in.referencesExist(w, r, tx, a) {
			return
		}
		if in.ProjectID != current.ProjectID || in.SectionID != current.SectionID {
			if current.ParentID != "" {
				writeError(w, 400, "move the parent task")
				return
			}
			var size, matching int
			err = tx.QueryRowContext(ctx, taskGroupCTE+`SELECT COUNT(*),COUNT(CASE WHEN COALESCE(project_id,'')=? AND COALESCE(section_id,'')=? THEN 1 END)
       FROM tasks WHERE account_id=? AND id IN (SELECT id FROM task_group)`, a.ID, id, a.ID, current.ProjectID, current.SectionID, a.ID).Scan(&size, &matching)
			if err != nil {
				fail()
				return
			}
			if size == 0 || size != matching {
				writeError(w, 409, "inconsistent task group")
				return
			}
			result, err := tx.ExecContext(ctx, taskGroupCTE+`UPDATE tasks SET project_id=NULLIF(?,''),section_id=NULLIF(?,'')
        WHERE account_id=? AND id IN (SELECT id FROM task_group)`, a.ID, id, a.ID, in.ProjectID, in.SectionID, a.ID)
			if err != nil {
				fail()
				return
			}
			if n, err := result.RowsAffected(); err != nil || n != int64(size) {
				fail()
				return
			}
		}
		if exactlyOne(tx.ExecContext(ctx, `UPDATE tasks SET title=?,note=?,link=?,priority=? WHERE id=? AND account_id=?`, in.Title, in.Note, in.Link, in.Priority, id, a.ID)) != nil {
			fail()
			return
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM task_labels WHERE task_id=? AND account_id=?`, id, a.ID); err != nil {
			fail()
			return
		}
		for _, label := range in.LabelIDs {
			if exactlyOne(tx.ExecContext(ctx, `INSERT INTO task_labels(task_id,label_id,account_id) VALUES(?,?,?)`, id, label, a.ID)) != nil {
				fail()
				return
			}
		}
		if err := in.planInput.save(ctx, tx, id, a.ID); err != nil {
			fail()
			return
		}
	}
	if tx.Commit() != nil {
		fail()
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Never cascade to children or erase a confirmed week entry. A reservation
// added or changed since the confirmation prompt invalidates that prompt.
func deleteSingleTask(w http.ResponseWriter, r *http.Request, tx *sql.Tx, a account, id string, expected map[string]int64) bool {
	ctx := r.Context()
	fail := func() bool { writeError(w, 500, "internal error"); return false }
	var protected bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM task_states WHERE parent_id=? AND account_id=?)
 OR EXISTS(SELECT 1 FROM work_blocks WHERE task_id=? AND account_id=? AND confirmed_at IS NOT NULL)`, id, a.ID, id, a.ID).Scan(&protected); err != nil {
		return fail()
	}
	if protected {
		writeError(w, 409, "task protected")
		return false
	}
	rows, err := tx.QueryContext(ctx, "SELECT id,version FROM work_blocks WHERE task_id=? AND account_id=?", id, a.ID)
	if err != nil {
		return fail()
	}
	defer rows.Close()
	actual := map[string]int64{}
	for rows.Next() {
		var key string
		var version int64
		if rows.Scan(&key, &version) != nil {
			return fail()
		}
		actual[key] = version
	}
	if rows.Err() != nil {
		return fail()
	}
	if !reflect.DeepEqual(expected, actual) {
		writeError(w, 409, "blocks changed")
		return false
	}
	if exactlyOne(tx.ExecContext(ctx, "DELETE FROM tasks WHERE id=? AND account_id=?", id, a.ID)) != nil {
		return fail()
	}
	return true
}
