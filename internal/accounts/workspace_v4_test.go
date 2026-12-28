package accounts

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func readTask(t *testing.T, h http.Handler, id string, c *http.Cookie) task {
	t.Helper()
	r := jsonRequest(t, h, "GET", "/api/v1/workspace/tasks/"+id, nil, c)
	expect(t, r.Code, 200, r.Body.String())
	var v task
	if err := json.Unmarshal(r.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestSubtasksIndependentCompletionAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "subtasks.sqlite")
	db := openTestDB(t, path)
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	h := NewHandler(db, true, testSetupToken)
	r := jsonRequestWithSetupToken(t, h, "POST", "/setup", map[string]string{"email": "a@example.test", "password": "correct horse battery"}, nil, testSetupToken)
	expect(t, r.Code, 201, r.Body.String())
	a := sessionFrom(t, r)
	aID := responseID(t, r.Body.Bytes())
	r = jsonRequest(t, h, "POST", "/api/v1/accounts", map[string]string{"email": "b@example.test", "password": "correct horse battery"}, a)
	expect(t, r.Code, 201, r.Body.String())
	r = jsonRequest(t, h, "POST", "/session", map[string]string{"email": "b@example.test", "password": "correct horse battery"}, nil)
	expect(t, r.Code, 200, r.Body.String())
	b := sessionFrom(t, r)
	bID := responseID(t, r.Body.Bytes())
	create := func(kind string, body any, c *http.Cookie) string {
		t.Helper()
		r := jsonRequest(t, h, "POST", "/api/v1/workspace/"+kind, body, c)
		expect(t, r.Code, 201, r.Body.String())
		return responseID(t, r.Body.Bytes())
	}
	p := create("projects", map[string]string{"name": "Studium"}, a)
	s := create("sections", map[string]string{"name": "GNSS", "project_id": p}, a)
	l := create("labels", map[string]string{"name": "Lernen"}, a)
	parent := create("tasks", map[string]any{"title": "GNSS Ex2", "project_id": p, "section_id": s, "note": "Abgabe", "link": "https://example.test", "priority": 3, "label_ids": []string{l}}, a)
	foreign := create("tasks", map[string]string{"title": "Privat"}, b)
	children := []string{}
	for i := 1; i <= 3; i++ {
		id := create("tasks", map[string]string{"title": fmt.Sprintf("Aufgabe %d", i), "parent_id": parent}, a)
		children = append(children, id)
		v := readTask(t, h, id, a)
		if v.ParentID != parent || v.ProjectID != p || v.SectionID != s || v.Completed {
			t.Fatalf("bad child: %+v", v)
		}
	}
	set := func(id string, done bool) {
		t.Helper()
		r := jsonRequest(t, h, "PATCH", "/api/v1/workspace/tasks/"+id, map[string]bool{"completed": done}, a)
		expect(t, r.Code, 204, r.Body.String())
	}
	for _, id := range children {
		set(id, true)
		set(id, true) // explicit repeats do not toggle
		if !readTask(t, h, id, a).Completed || readTask(t, h, parent, a).Completed {
			t.Fatal("completion cascaded")
		}
	}
	set(parent, true)
	set(children[0], false)
	if !readTask(t, h, parent, a).Completed || readTask(t, h, children[0], a).Completed {
		t.Fatal("reopening cascaded")
	}
	set(parent, false)
	if !readTask(t, h, children[1], a).Completed {
		t.Fatal("parent reopen reset children")
	}
	set(parent, true)
	grandchild := create("tasks", map[string]string{"title": "Detail", "parent_id": children[0]}, a)
	if readTask(t, h, grandchild, a).ParentID != children[0] {
		t.Fatal("nested child missing")
	}
	// Parent completion is allowed even while a child is open; never cascade.
	if readTask(t, h, children[0], a).Completed {
		t.Fatal("parent completed child")
	}
	inbox := create("tasks", map[string]string{"title": "Eingang"}, a)
	inboxChild := create("tasks", map[string]string{"title": "Eingang Kind", "parent_id": inbox}, a)
	if v := readTask(t, h, inboxChild, a); v.ProjectID != "" || v.SectionID != "" {
		t.Fatalf("inbox placement %+v", v)
	}
	for _, tc := range []struct {
		body any
		c    *http.Cookie
		want int
	}{
		{map[string]string{"title": "bad", "parent_id": parent}, b, 404},
		{map[string]string{"title": "bad", "parent_id": foreign}, a, 404},
		{map[string]string{"title": "bad", "parent_id": "missing"}, a, 404},
		{map[string]string{"title": "bad", "parent_id": parent, "project_id": "other"}, a, 400},
		{map[string]string{"title": "bad", "parent_id": parent, "project_id": p, "section_id": "other"}, a, 400},
	} {
		r := jsonRequest(t, h, "POST", "/api/v1/workspace/tasks", tc.body, tc.c)
		expect(t, r.Code, tc.want, r.Body.String())
	}
	for _, body := range []any{map[string]bool{"completed": true}, map[string]any{"title": "changed", "completed": true}} {
		r := jsonRequest(t, h, "PATCH", "/api/v1/workspace/tasks/"+parent, body, b)
		expect(t, r.Code, 404, r.Body.String())
	}
	r = jsonRequest(t, h, "GET", "/api/v1/workspace/tasks", nil, b)
	expect(t, r.Code, 200, r.Body.String())
	if strings.Contains(r.Body.String(), parent) || strings.Contains(r.Body.String(), children[0]) {
		t.Fatal("foreign hierarchy visible")
	}
	// Old-tab cookie B with expected account A may not update an A task.
	req := httptest.NewRequest("PATCH", "/api/v1/workspace/tasks/"+parent, strings.NewReader(`{"completed":false}`))
	req.AddCookie(b)
	req.Header.Set(accountHeader, aID)
	req.Header.Set("Content-Type", "application/json")
	out := httptest.NewRecorder()
	h.ServeHTTP(out, req)
	expect(t, out.Code, 409, out.Body.String())
	// Direct SQL protects ownership, dangling/self links and boolean domain.
	for _, args := range [][]any{{inbox, aID, foreign, 0}, {inbox, bID, foreign, 0}, {inbox, aID, "missing", 0}, {inbox, aID, inbox, 0}, {inbox, aID, parent, 2}, {"missing", aID, parent, 0}} {
		if _, err := db.Exec(`INSERT OR REPLACE INTO task_states(task_id,account_id,parent_id,completed) VALUES(?,?,?,?)`, args...); err == nil {
			t.Fatalf("accepted invalid state: %v", args)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db = openTestDB(t, path)
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	h = NewHandler(db, true, testSetupToken)
	v := readTask(t, h, parent, a)
	if !v.Completed || v.ParentID != "" || v.Note != "Abgabe" || v.Priority != 3 || v.Link != "https://example.test" || len(v.LabelIDs) != 1 || v.LabelIDs[0] != l {
		t.Fatalf("state lost: %+v", v)
	}
	for i, id := range children {
		v := readTask(t, h, id, a)
		if v.ParentID != parent || v.Completed != (i != 0) {
			t.Fatalf("child lost: %+v", v)
		}
	}
	r = jsonRequest(t, h, "GET", "/api/v1/workspace/tasks", nil, a)
	var list []task
	if err := json.Unmarshal(r.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	for _, v := range list {
		if got := readTask(t, h, v.ID, a); got.Completed != v.Completed || got.ParentID != v.ParentID {
			t.Fatal("list/detail inconsistent")
		}
	}
	rows, err := db.Query(`PRAGMA foreign_key_check`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	if rows.Next() {
		t.Fatal("foreign key check failed")
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}

func populatedV3(t *testing.T) *sql.DB {
	t.Helper()
	db := populatedV2(t)
	// Independent K07/V3 fixture; never call the production V3 migrator.
	for _, q := range []string{
		`DROP TABLE tasks`,
		`CREATE TABLE tasks (id TEXT PRIMARY KEY, account_id TEXT NOT NULL REFERENCES accounts(id), project_id TEXT, section_id TEXT, title TEXT NOT NULL, note TEXT NOT NULL DEFAULT '', link TEXT NOT NULL DEFAULT '', priority INTEGER NOT NULL DEFAULT 0 CHECK(priority BETWEEN 0 AND 3), UNIQUE(id,account_id), CHECK(section_id IS NULL OR project_id IS NOT NULL), FOREIGN KEY(project_id,account_id) REFERENCES projects(id,account_id), FOREIGN KEY(section_id,project_id,account_id) REFERENCES sections(id,project_id,account_id))`,
		`CREATE INDEX tasks_owner_idx ON tasks(account_id,project_id)`,
		`CREATE TABLE labels (id TEXT PRIMARY KEY, account_id TEXT NOT NULL REFERENCES accounts(id), name TEXT NOT NULL, UNIQUE(id,account_id), UNIQUE(account_id,name))`,
		`CREATE TABLE task_labels (task_id TEXT NOT NULL, label_id TEXT NOT NULL, account_id TEXT NOT NULL, PRIMARY KEY(task_id,label_id), FOREIGN KEY(task_id,account_id) REFERENCES tasks(id,account_id) ON DELETE CASCADE, FOREIGN KEY(label_id,account_id) REFERENCES labels(id,account_id))`,
		`INSERT INTO tasks VALUES('t','a','p','s','GNSS Ex2','Notiz','https://example.test',2),('inbox','a',NULL,NULL,'Eingang','','',0)`,
		`INSERT INTO labels VALUES('l','a','Lernen')`, `INSERT INTO task_labels VALUES('t','l','a')`, `INSERT INTO schema_migrations VALUES(3,1)`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func TestWorkspaceV4MigratesIndependentV3(t *testing.T) {
	db := populatedV3(t)
	for i := 0; i < 3; i++ {
		if err := Migrate(db); err != nil {
			t.Fatal(err)
		}
	}
	h := NewHandler(db, true, testSetupToken)
	c := &http.Cookie{Name: sessionCookie, Value: "old-session"}
	v := readTask(t, h, "t", c)
	if v.Completed || v.ParentID != "" || v.Note != "Notiz" || v.Priority != 2 || len(v.LabelIDs) != 1 {
		t.Fatalf("migration lost data: %+v", v)
	}
	if v := readTask(t, h, "inbox", c); v.Completed || v.ProjectID != "" {
		t.Fatalf("inbox: %+v", v)
	}
	r := jsonRequest(t, h, "PATCH", "/api/v1/workspace/tasks/t", map[string]bool{"completed": true}, c)
	expect(t, r.Code, 204, r.Body.String())
	if !readTask(t, h, "t", c).Completed {
		t.Fatal("legacy state not created")
	}
	for _, body := range []map[string]any{{}, {"completed": nil}, {"completed": "true"}, {"completed": 1}, {"title": nil}, {"title": " "}, {"parent_id": "inbox"}, {"title": "should not persist", "completed": nil}} {
		r = jsonRequest(t, h, "PATCH", "/api/v1/workspace/tasks/t", body, c)
		expect(t, r.Code, 400, r.Body.String())
	}
	r = jsonRequest(t, h, "PATCH", "/api/v1/workspace/tasks/t", map[string]any{"title": "Changed", "completed": false}, c)
	expect(t, r.Code, 204, r.Body.String())
	if v := readTask(t, h, "t", c); v.Title != "Changed" || v.Completed {
		t.Fatalf("combined patch: %+v", v)
	}
	// Roll back a title change if updating the state fails.
	if _, err := db.Exec(`CREATE TRIGGER fail_state BEFORE UPDATE ON task_states BEGIN SELECT RAISE(ABORT,'isolated failure'); END`); err != nil {
		t.Fatal(err)
	}
	r = jsonRequest(t, h, "PATCH", "/api/v1/workspace/tasks/t", map[string]any{"title": "Not persisted", "completed": true}, c)
	expect(t, r.Code, 500, r.Body.String())
	if v := readTask(t, h, "t", c); v.Title != "Changed" || v.Completed {
		t.Fatal("partial patch persisted")
	}
	if _, err := db.Exec(`CREATE TRIGGER fail_new_state BEFORE INSERT ON task_states BEGIN SELECT RAISE(ABORT,'isolated failure'); END`); err != nil {
		t.Fatal(err)
	}
	r = jsonRequest(t, h, "POST", "/api/v1/workspace/tasks", map[string]string{"title": "Not persisted", "parent_id": "t"}, c)
	expect(t, r.Code, 500, r.Body.String())
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM tasks`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("partial child: %d %v", n, err)
	}
}

func TestWorkspaceV4RejectsUnsupportedSchema(t *testing.T) {
	for _, tc := range []struct {
		name, ddl string
		applied   bool
	}{
		{"collision", `CREATE TABLE task_states(extra TEXT)`, false},
		{"index collision", `CREATE INDEX task_states_parent_idx ON tasks(title)`, false},
		{"temporary table", `CREATE TEMP TABLE task_states(extra TEXT)`, false},
		{"temporary view", `CREATE TEMP VIEW task_states AS SELECT * FROM tasks`, true},
		{"bad schema", `DROP TABLE task_states; CREATE TABLE task_states(task_id TEXT,account_id TEXT,parent_id TEXT,completed INTEGER)`, true},
		{"missing table", `DROP TABLE task_states`, true},
		{"missing index", `DROP INDEX task_states_parent_idx`, true},
		{"bad index", `DROP INDEX task_states_parent_idx; CREATE INDEX task_states_parent_idx ON task_states(parent_id)`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := populatedV3(t)
			if tc.applied {
				if err := Migrate(db); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := db.Exec(tc.ddl); err != nil {
				t.Fatal(err)
			}
			if err := Migrate(db); err == nil {
				t.Fatal("unsupported schema accepted")
			}
			var n int
			if err := db.QueryRow(`SELECT COUNT(*) FROM main.tasks`).Scan(&n); err != nil || n != 2 {
				t.Fatalf("data changed: %d %v", n, err)
			}
			if !tc.applied {
				if err := db.QueryRow(`SELECT COUNT(*) FROM main.schema_migrations WHERE version=4`).Scan(&n); err != nil || n != 0 {
					t.Fatalf("marker committed: %d %v", n, err)
				}
			}
		})
	}
}
