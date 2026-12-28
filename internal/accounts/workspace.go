package accounts

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"
)

// migrateProjects adds only new tables; the existing account/session data remains untouched.
func migrateProjects(tx *sql.Tx) error {
	var applied int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM main.schema_migrations WHERE version=2`).Scan(&applied); err != nil {
		return err
	}
	if applied != 0 {
		var tables int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM main.sqlite_master WHERE type='table' AND name IN ('projects', 'sections', 'tasks')`).Scan(&tables); err != nil {
			return err
		}
		if tables != 3 {
			return errors.New("unsupported database schema: workspace migration 2 is incomplete")
		}
		return nil
	}
	var existing int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM main.sqlite_master WHERE name IN ('projects', 'sections', 'tasks')`).Scan(&existing); err != nil {
		return err
	}
	if existing != 0 {
		return errors.New("unsupported database schema: workspace tables exist without migration 2")
	}
	for _, q := range []string{
		`CREATE TABLE IF NOT EXISTS projects (id TEXT PRIMARY KEY, account_id TEXT NOT NULL REFERENCES accounts(id), name TEXT NOT NULL, UNIQUE(id, account_id))`,
		`CREATE TABLE IF NOT EXISTS sections (id TEXT PRIMARY KEY, account_id TEXT NOT NULL, project_id TEXT NOT NULL, name TEXT NOT NULL, UNIQUE(id, project_id, account_id), FOREIGN KEY(project_id, account_id) REFERENCES projects(id, account_id))`,
		`CREATE TABLE IF NOT EXISTS tasks (id TEXT PRIMARY KEY, account_id TEXT NOT NULL, project_id TEXT NOT NULL, section_id TEXT NOT NULL, title TEXT NOT NULL, FOREIGN KEY(project_id, account_id) REFERENCES projects(id, account_id), FOREIGN KEY(section_id, project_id, account_id) REFERENCES sections(id, project_id, account_id))`,
		`CREATE INDEX IF NOT EXISTS projects_owner_idx ON projects(account_id)`,
		`CREATE INDEX IF NOT EXISTS sections_owner_idx ON sections(account_id, project_id)`,
		`CREATE INDEX IF NOT EXISTS tasks_owner_idx ON tasks(account_id, project_id)`,
	} {
		if _, err := tx.Exec(q); err != nil {
			return err
		}
	}
	_, err := tx.Exec(`INSERT OR IGNORE INTO main.schema_migrations(version, applied_at) VALUES (2, ?)`, time.Now().Unix())
	return err
}

type project struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
type section struct {
	ID        string `json:"id"`
	ProjectID string `json:"project_id"`
	Name      string `json:"name"`
}
type task struct {
	taskPlan
	ID        string   `json:"id"`
	ProjectID string   `json:"project_id"`
	SectionID string   `json:"section_id"`
	Title     string   `json:"title"`
	Note      string   `json:"note"`
	Link      string   `json:"link"`
	Priority  int      `json:"priority"`
	LabelIDs  []string `json:"label_ids"`
	ParentID  string   `json:"parent_id"`
	Completed bool     `json:"completed"`
}
type workspaceInput struct {
	Name      string `json:"name,omitempty"`
	Title     string `json:"title,omitempty"`
	ProjectID string `json:"project_id,omitempty"`
	SectionID string `json:"section_id,omitempty"`
}

func (h *Handler) workspace(w http.ResponseWriter, r *http.Request, a account) {
	expected := r.Header.Get(accountHeader)
	if expected == "" {
		writeError(w, http.StatusBadRequest, "workspace account header required")
		return
	}
	if expected != a.ID {
		writeError(w, http.StatusConflict, "workspace account changed")
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/workspace/")
	parts := strings.Split(path, "/")
	if parts[0] == "blocks" {
		if len(parts) == 1 {
			h.blocks(w, r, a, "")
			return
		}
		if len(parts) == 2 && parts[1] != "" {
			h.blocks(w, r, a, parts[1])
			return
		}
	}
	if len(parts) == 3 && parts[0] == "tasks" && parts[1] != "" && parts[2] == "move" {
		h.moveTaskGroup(w, r, a, parts[1])
		return
	}
	if len(parts) == 2 && parts[0] == "tasks" && parts[1] != "" {
		h.workspaceTask(w, r, a, parts[1])
		return
	}
	if len(parts) != 1 || (path != "projects" && path != "sections" && path != "tasks" && path != "labels") {
		http.NotFound(w, r)
		return
	}
	if r.Method == http.MethodGet {
		h.listWorkspace(w, r, a, path)
		return
	}
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	if path == "tasks" {
		h.createTask(w, r, a)
		return
	}
	var in workspaceInput
	if !decodeJSON(w, r, &in) {
		return
	}
	id, err := randomID()
	if err != nil {
		writeError(w, 500, "internal error")
		return
	}
	var query string
	var args []any
	var result any
	switch path {
	case "projects":
		if !validName(in.Name) || in.Title != "" || in.ProjectID != "" || in.SectionID != "" {
			writeError(w, 400, "invalid project")
			return
		}
		result = project{id, strings.TrimSpace(in.Name)}
		query = `INSERT INTO projects(id, account_id, name) VALUES(?,?,?)`
		args = []any{id, a.ID, strings.TrimSpace(in.Name)}
	case "sections":
		if !validName(in.Name) || in.Title != "" || in.ProjectID == "" || in.SectionID != "" {
			writeError(w, 400, "invalid section")
			return
		}
		result = section{id, in.ProjectID, strings.TrimSpace(in.Name)}
		query = `INSERT INTO sections(id, account_id, project_id, name) SELECT ?,account_id,id,? FROM projects WHERE id=? AND account_id=?`
		args = []any{id, strings.TrimSpace(in.Name), in.ProjectID, a.ID}
	case "labels":
		if !validName(in.Name) || in.Title != "" || in.ProjectID != "" || in.SectionID != "" {
			writeError(w, 400, "invalid label")
			return
		}
		result = label{id, strings.TrimSpace(in.Name)}
		query = `INSERT INTO labels(id, account_id, name) VALUES(?,?,?)`
		args = []any{id, a.ID, strings.TrimSpace(in.Name)}
	}
	res, err := h.db.ExecContext(r.Context(), query, args...)
	if err != nil {
		if path == "labels" && isUniqueConstraint(err) {
			writeError(w, 409, "label already exists")
			return
		}
		writeError(w, 500, "internal error")
		return
	}
	n, err := res.RowsAffected()
	if err != nil {
		writeError(w, 500, "internal error")
		return
	}
	if n != 1 {
		writeError(w, 404, "not found")
		return
	}
	writeJSON(w, 201, result)
}
func validName(s string) bool { s = strings.TrimSpace(s); return len(s) > 0 && len(s) <= 500 }

func (h *Handler) listWorkspace(w http.ResponseWriter, r *http.Request, a account, kind string) {
	var query string
	switch kind {
	case "projects":
		query = `SELECT id,name FROM projects WHERE account_id=? ORDER BY name,id`
	case "sections":
		query = `SELECT id,project_id,name FROM sections WHERE account_id=? ORDER BY name,id`
	case "tasks":
		query = taskSelect + ` WHERE t.account_id=? ORDER BY t.title,t.id`
	case "labels":
		query = `SELECT id,name FROM labels WHERE account_id=? ORDER BY name,id`
	}
	rows, err := h.db.QueryContext(r.Context(), query, a.ID)
	if err != nil {
		writeError(w, 500, "internal error")
		return
	}
	defer rows.Close()
	values := []any{}
	for rows.Next() {
		switch kind {
		case "projects":
			var v project
			err = rows.Scan(&v.ID, &v.Name)
			values = append(values, v)
		case "sections":
			var v section
			err = rows.Scan(&v.ID, &v.ProjectID, &v.Name)
			values = append(values, v)
		case "tasks":
			var v task
			err = v.scan(rows)
			v.LabelIDs = []string{}
			values = append(values, v)
		case "labels":
			var v label
			err = rows.Scan(&v.ID, &v.Name)
			values = append(values, v)
		}
		if err != nil {
			writeError(w, 500, "internal error")
			return
		}
	}
	if rows.Err() != nil {
		writeError(w, 500, "internal error")
		return
	}
	if err := rows.Close(); err != nil {
		writeError(w, 500, "internal error")
		return
	}
	if kind == "tasks" {
		for i, item := range values {
			v := item.(task)
			ids, err := h.taskLabelIDs(r, a.ID, v.ID)
			if err != nil {
				writeError(w, 500, "internal error")
				return
			}
			v.LabelIDs = ids
			values[i] = v
		}
	}
	writeJSON(w, 200, values)
}
func (h *Handler) workspaceTask(w http.ResponseWriter, r *http.Request, a account, id string) {
	switch r.Method {
	case http.MethodGet:
		var v task
		err := v.scan(h.db.QueryRowContext(r.Context(), taskSelect+` WHERE t.id=? AND t.account_id=?`, id, a.ID))
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, 404, "not found")
			return
		}
		if err != nil {
			writeError(w, 500, "internal error")
			return
		}
		v.LabelIDs, err = h.taskLabelIDs(r, a.ID, v.ID)
		if err != nil {
			writeError(w, 500, "internal error")
			return
		}
		writeJSON(w, 200, v)
	case http.MethodPut, http.MethodDelete:
		h.editTask(w, r, a, id)
	case http.MethodPatch:
		h.patchTask(w, r, a, id)
	default:
		methodNotAllowed(w)
	}
}
