package accounts

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Compare SQL tokens, not whitespace-stripped text: TEXT NOT NULL and
// TEXTNOT NULL must never compare equal. Quoted literals remain unchanged.
func normalizedWorkspaceDDL(s string) string {
	var tokens []string
	word := func(c byte) bool {
		return c >= 128 || c == '_' || c == '$' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
	}
	for i := 0; i < len(s); {
		c := s[i]
		if c == ' ' || c >= '\t' && c <= '\r' {
			i++
			continue
		}
		start := i
		if word(c) {
			for i < len(s) && word(s[i]) {
				i++
			}
			b := []byte(s[start:i])
			for j, ch := range b {
				if ch >= 'A' && ch <= 'Z' {
					b[j] = ch + ('a' - 'A')
				}
			}
			tokens = append(tokens, string(b))
			continue
		}
		if c == '\'' || c == '"' || c == '`' || c == '[' {
			end := c
			if c == '[' {
				end = ']'
			}
			i++
			for i < len(s) {
				if s[i] == end {
					i++
					if i < len(s) && s[i] == end && c != '[' {
						i++
						continue
					}
					break
				}
				i++
			}
			tokens = append(tokens, s[start:i])
			continue
		}
		i++
		tokens = append(tokens, s[start:i])
	}
	return strings.Join(tokens, "\x00")
}

// Refuse unknown table shapes rather than rebuilding them and risking data loss.
func validateWorkspaceSchema(tx *sql.Tx, version int) error {
	expected := map[string]string{
		"projects": `CREATE TABLE projects (id TEXT PRIMARY KEY, account_id TEXT NOT NULL REFERENCES accounts(id), name TEXT NOT NULL, UNIQUE(id, account_id))`,
		"sections": `CREATE TABLE sections (id TEXT PRIMARY KEY, account_id TEXT NOT NULL, project_id TEXT NOT NULL, name TEXT NOT NULL, UNIQUE(id, project_id, account_id), FOREIGN KEY(project_id, account_id) REFERENCES projects(id, account_id))`,
		"tasks":    `CREATE TABLE tasks (id TEXT PRIMARY KEY, account_id TEXT NOT NULL, project_id TEXT NOT NULL, section_id TEXT NOT NULL, title TEXT NOT NULL, FOREIGN KEY(project_id, account_id) REFERENCES projects(id, account_id), FOREIGN KEY(section_id, project_id, account_id) REFERENCES sections(id, project_id, account_id))`,
	}
	if version == 3 {
		expected["tasks"] = `CREATE TABLE tasks (id TEXT PRIMARY KEY, account_id TEXT NOT NULL REFERENCES accounts(id), project_id TEXT, section_id TEXT, title TEXT NOT NULL, note TEXT NOT NULL DEFAULT '', link TEXT NOT NULL DEFAULT '', priority INTEGER NOT NULL DEFAULT 0 CHECK(priority BETWEEN 0 AND 3), UNIQUE(id,account_id), CHECK(section_id IS NULL OR project_id IS NOT NULL), FOREIGN KEY(project_id,account_id) REFERENCES projects(id,account_id), FOREIGN KEY(section_id,project_id,account_id) REFERENCES sections(id,project_id,account_id))`
		expected["labels"] = `CREATE TABLE labels (id TEXT PRIMARY KEY, account_id TEXT NOT NULL REFERENCES accounts(id), name TEXT NOT NULL, UNIQUE(id,account_id), UNIQUE(account_id,name))`
		expected["task_labels"] = `CREATE TABLE task_labels (task_id TEXT NOT NULL, label_id TEXT NOT NULL, account_id TEXT NOT NULL, PRIMARY KEY(task_id,label_id), FOREIGN KEY(task_id,account_id) REFERENCES tasks(id,account_id) ON DELETE CASCADE, FOREIGN KEY(label_id,account_id) REFERENCES labels(id,account_id))`
	}
	for name, want := range expected {
		var got string
		if err := tx.QueryRow(`SELECT sql FROM main.sqlite_master WHERE type='table' AND name=?`, name).Scan(&got); err != nil {
			return errors.New("unsupported database schema: missing workspace table " + name)
		}
		if normalizedWorkspaceDDL(got) != normalizedWorkspaceDDL(want) {
			return errors.New("unsupported database schema: unexpected workspace table " + name)
		}
	}
	return nil
}

// SQLite rewrites dependent schema on table rename. Unknown views, triggers or
// inbound foreign keys must not be silently rewritten or cascade-delete data.
func rejectV2Dependencies(tx *sql.Tx) error {
	var count int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM (SELECT type,tbl_name,sql FROM main.sqlite_master UNION ALL SELECT type,tbl_name,sql FROM sqlite_temp_master) WHERE type='view' OR (type='trigger' AND (lower(tbl_name)='tasks' OR instr(lower(sql),'tasks')>0))`).Scan(&count); err != nil {
		return err
	}
	if count != 0 {
		return errors.New("unsupported database schema: workspace dependencies before migration 3")
	}
	if err := tx.QueryRow(`SELECT COUNT(*) FROM main.sqlite_master WHERE type='index' AND tbl_name='tasks' AND sql IS NOT NULL AND name!='tasks_owner_idx'`).Scan(&count); err != nil {
		return err
	}
	if count != 0 {
		return errors.New("unsupported database schema: extra task index before migration 3")
	}
	var indexDDL string
	if err := tx.QueryRow(`SELECT sql FROM main.sqlite_master WHERE type='index' AND name='tasks_owner_idx' AND tbl_name='tasks'`).Scan(&indexDDL); err != nil {
		return errors.New("unsupported database schema: missing task index before migration 3")
	}
	if normalizedWorkspaceDDL(indexDDL) != normalizedWorkspaceDDL(`CREATE INDEX tasks_owner_idx ON tasks(account_id,project_id)`) {
		return errors.New("unsupported database schema: unexpected task index before migration 3")
	}
	rows, err := tx.Query(`SELECT name FROM main.sqlite_master WHERE type='table' AND substr(lower(name),1,7) != 'sqlite_'`)
	if err != nil {
		return err
	}
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return err
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, name := range names {
		fks, err := tx.Query(`SELECT "table" FROM pragma_foreign_key_list(?, 'main')`, name)
		if err != nil {
			return err
		}
		for fks.Next() {
			var table string
			if err := fks.Scan(&table); err != nil {
				fks.Close()
				return err
			}
			if strings.EqualFold(table, "tasks") {
				fks.Close()
				return errors.New("unsupported database schema: foreign key references tasks before migration 3")
			}
		}
		if err := fks.Err(); err != nil {
			fks.Close()
			return err
		}
		if err := fks.Close(); err != nil {
			return err
		}
	}
	return nil
}

func rejectTemporaryWorkspaceObjects(tx *sql.Tx) error {
	var count int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM sqlite_temp_master WHERE type IN ('table','view') AND lower(name) IN ('tasks','tasks_v2','projects','sections','labels','task_labels','task_states','task_plans','work_blocks','accounts','sessions','schema_migrations')`).Scan(&count); err != nil {
		return err
	}
	if count != 0 {
		return errors.New("unsupported database schema: temporary workspace object")
	}
	return nil
}

func migrateWorkspaceV3(tx *sql.Tx) error {
	var applied int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM main.schema_migrations WHERE version=3`).Scan(&applied); err != nil {
		return err
	}
	if err := rejectTemporaryWorkspaceObjects(tx); err != nil {
		return err
	}
	if applied != 0 {
		return validateWorkspaceSchema(tx, 3)
	}
	if err := validateWorkspaceSchema(tx, 2); err != nil {
		return err
	}
	if err := rejectV2Dependencies(tx); err != nil {
		return err
	}
	var existing int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM main.sqlite_master WHERE name IN ('labels','task_labels','tasks_v2')`).Scan(&existing); err != nil {
		return err
	}
	if existing != 0 {
		return errors.New("unsupported database schema: migration 3 objects already exist")
	}
	for _, q := range []string{
		`ALTER TABLE main.tasks RENAME TO tasks_v2`,
		`CREATE TABLE main.tasks (id TEXT PRIMARY KEY, account_id TEXT NOT NULL REFERENCES accounts(id), project_id TEXT, section_id TEXT, title TEXT NOT NULL, note TEXT NOT NULL DEFAULT '', link TEXT NOT NULL DEFAULT '', priority INTEGER NOT NULL DEFAULT 0 CHECK(priority BETWEEN 0 AND 3), UNIQUE(id,account_id), CHECK(section_id IS NULL OR project_id IS NOT NULL), FOREIGN KEY(project_id,account_id) REFERENCES projects(id,account_id), FOREIGN KEY(section_id,project_id,account_id) REFERENCES sections(id,project_id,account_id))`,
		`INSERT INTO main.tasks(id,account_id,project_id,section_id,title) SELECT id,account_id,project_id,section_id,title FROM main.tasks_v2`,
		`DROP TABLE main.tasks_v2`,
		`CREATE INDEX main.tasks_owner_idx ON tasks(account_id,project_id)`,
		`CREATE TABLE main.labels (id TEXT PRIMARY KEY, account_id TEXT NOT NULL REFERENCES accounts(id), name TEXT NOT NULL, UNIQUE(id,account_id), UNIQUE(account_id,name))`,
		`CREATE TABLE main.task_labels (task_id TEXT NOT NULL, label_id TEXT NOT NULL, account_id TEXT NOT NULL, PRIMARY KEY(task_id,label_id), FOREIGN KEY(task_id,account_id) REFERENCES tasks(id,account_id) ON DELETE CASCADE, FOREIGN KEY(label_id,account_id) REFERENCES labels(id,account_id))`,
	} {
		if _, err := tx.Exec(q); err != nil {
			return err
		}
	}
	_, err := tx.Exec(`INSERT INTO main.schema_migrations(version,applied_at) VALUES(3,?)`, time.Now().Unix())
	return err
}

func (h *Handler) taskLabelIDs(r *http.Request, accountID, taskID string) ([]string, error) {
	return taskLabels(r, h.db, accountID, taskID)
}

func taskLabels(r *http.Request, db interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, accountID, taskID string) ([]string, error) {
	rows, err := db.QueryContext(r.Context(), `SELECT label_id FROM task_labels WHERE account_id=? AND task_id=? ORDER BY label_id`, accountID, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

type label struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
type taskInput struct {
	planInput
	ParentID  string   `json:"parent_id"`
	ProjectID string   `json:"project_id"`
	SectionID string   `json:"section_id"`
	Title     string   `json:"title"`
	Note      string   `json:"note"`
	Link      string   `json:"link"`
	Priority  int      `json:"priority"`
	LabelIDs  []string `json:"label_ids"`
}

func validLink(s string) bool {
	if s == "" {
		return true
	}
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" && u.User == nil
}
func (in *taskInput) validate(w http.ResponseWriter) bool {
	in.Title = strings.TrimSpace(in.Title)
	in.Link = strings.TrimSpace(in.Link)
	if !in.planInput.valid() || !validName(in.Title) || len(in.Note) > 8000 || len(in.Link) > 2000 || !validLink(in.Link) || in.Priority < 0 || in.Priority > 3 || len(in.LabelIDs) > 50 || (in.SectionID != "" && in.ProjectID == "") {
		writeError(w, 400, "invalid task")
		return false
	}
	seen := map[string]bool{}
	for _, id := range in.LabelIDs {
		if id == "" || seen[id] {
			writeError(w, 400, "invalid labels")
			return false
		}
		seen[id] = true
	}
	return true
}

func (in *taskInput) referencesExist(w http.ResponseWriter, r *http.Request, tx *sql.Tx, a account) bool {
	if in.ProjectID != "" {
		var found int
		if err := tx.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM projects WHERE id=? AND account_id=?`, in.ProjectID, a.ID).Scan(&found); err != nil {
			writeError(w, 500, "internal error")
			return false
		}
		if found != 1 {
			writeError(w, 404, "not found")
			return false
		}
	}
	if in.SectionID != "" {
		var found int
		if err := tx.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM sections WHERE id=? AND project_id=? AND account_id=?`, in.SectionID, in.ProjectID, a.ID).Scan(&found); err != nil {
			writeError(w, 500, "internal error")
			return false
		}
		if found != 1 {
			writeError(w, 404, "not found")
			return false
		}
	}
	for _, labelID := range in.LabelIDs {
		var found int
		if err := tx.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM labels WHERE id=? AND account_id=?`, labelID, a.ID).Scan(&found); err != nil {
			writeError(w, 500, "internal error")
			return false
		}
		if found != 1 {
			writeError(w, 404, "not found")
			return false
		}
	}
	return true
}

func (h *Handler) createTask(w http.ResponseWriter, r *http.Request, a account) {
	var in taskInput
	if !decodeJSON(w, r, &in) {
		return
	}
	if !in.validate(w) {
		return
	}
	id, err := randomID()
	if err != nil {
		writeError(w, 500, "internal error")
		return
	}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, 500, "internal error")
		return
	}
	defer tx.Rollback()
	if in.ParentID != "" {
		var projectID, sectionID string
		err := tx.QueryRowContext(r.Context(), `SELECT COALESCE(project_id,''),COALESCE(section_id,'') FROM tasks WHERE id=? AND account_id=?`, in.ParentID, a.ID).Scan(&projectID, &sectionID)
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, 404, "not found")
			return
		}
		if err != nil {
			writeError(w, 500, "internal error")
			return
		}
		if (in.ProjectID != "" && in.ProjectID != projectID) || (in.SectionID != "" && in.SectionID != sectionID) {
			writeError(w, 400, "child placement differs from parent")
			return
		}
		in.ProjectID, in.SectionID = projectID, sectionID
	}
	if !in.referencesExist(w, r, tx, a) {
		return
	}
	_, err = tx.ExecContext(r.Context(), `INSERT INTO tasks(id,account_id,project_id,section_id,title,note,link,priority) VALUES(?,?,NULLIF(?,''),NULLIF(?,''),?,?,?,?)`, id, a.ID, in.ProjectID, in.SectionID, in.Title, in.Note, in.Link, in.Priority)
	if err != nil {
		writeError(w, 500, "internal error")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `INSERT INTO task_states(task_id,account_id,parent_id) VALUES(?,?,NULLIF(?,''))`, id, a.ID, in.ParentID); err != nil {
		writeError(w, 500, "internal error")
		return
	}
	for _, labelID := range in.LabelIDs {
		if _, err := tx.ExecContext(r.Context(), `INSERT INTO task_labels(task_id,label_id,account_id) VALUES(?,?,?)`, id, labelID, a.ID); err != nil {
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
	if in.LabelIDs == nil {
		in.LabelIDs = []string{}
	}
	writeJSON(w, 201, task{taskPlan: in.planInput.values(), ID: id, ProjectID: in.ProjectID, SectionID: in.SectionID, Title: in.Title, Note: in.Note, Link: in.Link, Priority: in.Priority, LabelIDs: in.LabelIDs, ParentID: in.ParentID})
}
