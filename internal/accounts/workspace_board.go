package accounts

import (
	"database/sql"
	"errors"
	"net/http"
)

// UNION deduplicates only IDs; malformed external cycles cannot loop forever.
// Every edge and every task is bound to the authenticated account.
const taskGroupCTE = `WITH RECURSIVE task_group(id) AS (
 SELECT id FROM tasks WHERE account_id=? AND id=?
 UNION
 SELECT c.id FROM task_states st JOIN task_group p ON st.parent_id=p.id
 JOIN tasks c ON c.id=st.task_id AND c.account_id=st.account_id
 WHERE st.account_id=?
) `

type groupMoveResult struct {
	ProjectID string   `json:"project_id"`
	SectionID string   `json:"section_id"`
	TaskIDs   []string `json:"task_ids"`
}

func (h *Handler) moveTaskGroup(w http.ResponseWriter, r *http.Request, a account, id string) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	// Pointers require all fields and reject null; empty section strings are valid.
	var in struct {
		ProjectID     *string `json:"project_id"`
		FromSectionID *string `json:"from_section_id"`
		SectionID     *string `json:"section_id"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	if in.ProjectID == nil || *in.ProjectID == "" || in.FromSectionID == nil || in.SectionID == nil {
		writeError(w, 400, "invalid group move")
		return
	}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, 500, "internal error")
		return
	}
	defer tx.Rollback()
	var projectID, sectionID, parentID string
	err = tx.QueryRowContext(r.Context(), `SELECT COALESCE(t.project_id,''),COALESCE(t.section_id,''),COALESCE(st.parent_id,'') FROM tasks t LEFT JOIN task_states st ON st.task_id=t.id AND st.account_id=t.account_id WHERE t.id=? AND t.account_id=?`, id, a.ID).Scan(&projectID, &sectionID, &parentID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, 404, "not found")
		return
	}
	if err != nil {
		writeError(w, 500, "internal error")
		return
	}
	if parentID != "" || projectID == "" {
		writeError(w, 400, "only project root tasks can move")
		return
	}
	if projectID != *in.ProjectID || sectionID != *in.FromSectionID {
		writeError(w, 409, "task placement changed")
		return
	}
	if *in.SectionID != "" {
		var found int
		if err := tx.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM sections WHERE id=? AND project_id=? AND account_id=?`, *in.SectionID, projectID, a.ID).Scan(&found); err != nil {
			writeError(w, 500, "internal error")
			return
		}
		if found != 1 {
			writeError(w, 404, "not found")
			return
		}
	}
	rows, err := tx.QueryContext(r.Context(), taskGroupCTE+`SELECT t.id,COALESCE(t.project_id,''),COALESCE(t.section_id,'') FROM tasks t JOIN task_group g ON g.id=t.id WHERE t.account_id=? ORDER BY t.id`, a.ID, id, a.ID, a.ID)
	if err != nil {
		writeError(w, 500, "internal error")
		return
	}
	ids := []string{}
	consistent := true
	for rows.Next() {
		var childID, childProject, childSection string
		if err := rows.Scan(&childID, &childProject, &childSection); err != nil {
			rows.Close()
			writeError(w, 500, "internal error")
			return
		}
		ids = append(ids, childID)
		if childProject != projectID || childSection != sectionID {
			consistent = false
		}
	}
	err = rows.Err()
	closeErr := rows.Close()
	if err != nil || closeErr != nil {
		writeError(w, 500, "internal error")
		return
	}
	if !consistent || len(ids) == 0 {
		writeError(w, 409, "inconsistent task group")
		return
	}
	// A same-target move is an explicitly validated no-op, not a source-check bypass.
	if sectionID != *in.SectionID {
		res, err := tx.ExecContext(r.Context(), taskGroupCTE+`UPDATE tasks SET section_id=NULLIF(?,'') WHERE account_id=? AND id IN (SELECT id FROM task_group)`, a.ID, id, a.ID, *in.SectionID, a.ID)
		if err != nil {
			writeError(w, 500, "internal error")
			return
		}
		n, err := res.RowsAffected()
		if err != nil || n != int64(len(ids)) {
			writeError(w, 500, "internal error")
			return
		}
	}
	if err := tx.Commit(); err != nil {
		writeError(w, 500, "internal error")
		return
	}
	writeJSON(w, 200, groupMoveResult{ProjectID: projectID, SectionID: *in.SectionID, TaskIDs: ids})
}
