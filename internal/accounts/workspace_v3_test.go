package accounts

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWorkspaceV3IsolationAndFields(t *testing.T) {
	h, db := testServer(t)
	r := jsonRequestWithSetupToken(t, h, "POST", "/setup", map[string]string{"email": "a@example.test", "password": "correct horse battery"}, nil, testSetupToken)
	expect(t, r.Code, 201, r.Body.String())
	a := sessionFrom(t, r)
	r = jsonRequest(t, h, "POST", "/api/v1/accounts", map[string]string{"email": "b@example.test", "password": "correct horse battery"}, a)
	expect(t, r.Code, 201, r.Body.String())
	r = jsonRequest(t, h, "POST", "/session", map[string]string{"email": "b@example.test", "password": "correct horse battery"}, nil)
	expect(t, r.Code, 200, r.Body.String())
	b := sessionFrom(t, r)
	create := func(kind string, body any, c *http.Cookie) string {
		t.Helper()
		r := jsonRequest(t, h, "POST", "/api/v1/workspace/"+kind, body, c)
		expect(t, r.Code, 201, r.Body.String())
		return responseID(t, r.Body.Bytes())
	}
	p := create("projects", map[string]string{"name": "Studium"}, a)
	p2 := create("projects", map[string]string{"name": "Anderes"}, a)
	foreignP := create("projects", map[string]string{"name": "Fremd"}, b)
	s := create("sections", map[string]string{"project_id": p, "name": "GNSS"}, a)
	otherSection := create("sections", map[string]string{"project_id": p2, "name": "Andere"}, a)
	l := create("labels", map[string]string{"name": "Lernen"}, a)
	fl := create("labels", map[string]string{"name": "Geheim"}, b)
	input := map[string]any{"project_id": p, "section_id": s, "title": "GNSS Ex2", "note": "Text <script>ungefährlich</script>", "link": "https://example.test/a", "priority": 2, "label_ids": []string{l}}
	id := create("tasks", input, a)
	create("tasks", map[string]any{"title": "Eingang", "label_ids": []string{l}}, a)
	create("tasks", map[string]any{"title": "Ohne Abschnitt", "project_id": p2, "label_ids": []string{l}}, a)
	r = jsonRequest(t, h, "GET", "/api/v1/workspace/tasks/"+id, nil, a)
	expect(t, r.Code, 200, r.Body.String())
	var v task
	if err := json.Unmarshal(r.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	if v.Note != input["note"] || v.Link != input["link"] || v.Priority != 2 || len(v.LabelIDs) != 1 || v.LabelIDs[0] != l {
		t.Fatalf("bad task: %+v", v)
	}
	for _, tc := range []struct {
		body map[string]any
		want int
	}{
		{map[string]any{"title": "bad", "label_ids": []string{fl}}, 404}, {map[string]any{"title": "bad", "project_id": foreignP}, 404},
		{map[string]any{"title": "bad", "section_id": s}, 400}, {map[string]any{"title": "bad", "project_id": p, "section_id": otherSection}, 404},
		{map[string]any{"title": "bad", "link": "javascript:alert(1)"}, 400}, {map[string]any{"title": "bad", "priority": 4}, 400}, {map[string]any{"title": "bad", "label_ids": []string{l, l}}, 400},
	} {
		r := jsonRequest(t, h, "POST", "/api/v1/workspace/tasks", tc.body, a)
		expect(t, r.Code, tc.want, r.Body.String())
	}
	r = jsonRequest(t, h, "GET", "/api/v1/workspace/labels", nil, b)
	if strings.Contains(r.Body.String(), l) {
		t.Fatal("foreign label visible")
	}
	r = jsonRequest(t, h, "GET", "/api/v1/workspace/tasks/"+id, nil, b)
	expect(t, r.Code, 404, r.Body.String())
	var account string
	if err := db.QueryRow(`SELECT account_id FROM projects WHERE id=?`, p).Scan(&account); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ project, section any }{{nil, s}, {foreignP, nil}, {p, otherSection}} {
		if _, err := db.Exec(`INSERT INTO tasks(id,account_id,project_id,section_id,title) VALUES(?,?,?,?,?)`, "invalid", account, tc.project, tc.section, "x"); err == nil {
			t.Fatal("invalid direct task insert accepted")
		}
	}
	if _, err := db.Exec(`INSERT INTO task_labels(task_id,label_id,account_id) VALUES(?,?,?)`, id, fl, account); err == nil {
		t.Fatal("foreign label accepted by DB")
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM tasks`).Scan(&count); err != nil || count != 3 {
		t.Fatalf("partial task insertion: %d %v", count, err)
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

func populatedV2(t *testing.T) *sql.DB {
	t.Helper()
	db := openTestDB(t, filepath.Join(t.TempDir(), "v2.sqlite"))
	for _, q := range []string{
		`CREATE TABLE schema_migrations(version INTEGER PRIMARY KEY,applied_at INTEGER NOT NULL)`, `INSERT INTO schema_migrations VALUES(1,1),(2,1)`,
		`CREATE TABLE accounts(id TEXT PRIMARY KEY,email TEXT NOT NULL UNIQUE COLLATE NOCASE,password_hash TEXT NOT NULL,role TEXT NOT NULL CHECK(role IN ('operator','user')),created_at INTEGER NOT NULL,operator_slot INTEGER UNIQUE CHECK(operator_slot IS NULL OR operator_slot=1))`,
		`CREATE TABLE sessions(token_hash TEXT PRIMARY KEY,account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,created_at INTEGER NOT NULL,expires_at INTEGER NOT NULL)`,
		`CREATE TABLE projects(id TEXT PRIMARY KEY,account_id TEXT NOT NULL REFERENCES accounts(id),name TEXT NOT NULL,UNIQUE(id,account_id))`,
		`CREATE TABLE sections(id TEXT PRIMARY KEY,account_id TEXT NOT NULL,project_id TEXT NOT NULL,name TEXT NOT NULL,UNIQUE(id,project_id,account_id),FOREIGN KEY(project_id,account_id) REFERENCES projects(id,account_id))`,
		`CREATE TABLE tasks(id TEXT PRIMARY KEY,account_id TEXT NOT NULL,project_id TEXT NOT NULL,section_id TEXT NOT NULL,title TEXT NOT NULL,FOREIGN KEY(project_id,account_id) REFERENCES projects(id,account_id),FOREIGN KEY(section_id,project_id,account_id) REFERENCES sections(id,project_id,account_id))`,
		`CREATE INDEX tasks_owner_idx ON tasks(account_id,project_id)`,
		`INSERT INTO accounts VALUES('a','a@example.test','hash','operator',1,1)`, `INSERT INTO projects VALUES('p','a','Studium')`, `INSERT INTO sections VALUES('s','a','p','GNSS')`, `INSERT INTO tasks VALUES('t','a','p','s','Ex2')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO sessions VALUES(?,?,1,?)`, hashToken("old-session"), "a", time.Now().Add(time.Hour).Unix()); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestWorkspaceV3MigratesPopulatedV2(t *testing.T) {
	db := populatedV2(t)
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	h := NewHandler(db, true, testSetupToken)
	r := jsonRequest(t, h, "GET", "/api/v1/workspace/tasks/t", nil, &http.Cookie{Name: sessionCookie, Value: "old-session"})
	expect(t, r.Code, 200, r.Body.String())
	if !strings.Contains(r.Body.String(), "Ex2") || !strings.Contains(r.Body.String(), `"section_id":"s"`) {
		t.Fatal(r.Body.String())
	}
	rows, err := db.Query(`PRAGMA foreign_key_check`)
	if err != nil {
		t.Fatal(err)
	}
	if rows.Next() {
		t.Fatal("foreign key check failed")
	}
	rows.Close()
}
func TestWorkspaceDDLComparisonPreservesTokensAndLiterals(t *testing.T) {
	for _, tc := range []struct {
		a, b  string
		equal bool
	}{
		{`note TEXT NOT NULL`, `note TEXTNOT NULL`, false},
		{`DEFAULT 'a b'`, `DEFAULT 'ab'`, false},
		{`CREATE TABLE t (id TEXT)`, `create table t(id text)`, true},
	} {
		if got := normalizedWorkspaceDDL(tc.a) == normalizedWorkspaceDDL(tc.b); got != tc.equal {
			t.Fatalf("comparison %q vs %q = %v", tc.a, tc.b, got)
		}
	}
}

func TestWorkspaceV3RejectsUnsupportedSchemas(t *testing.T) {
	t.Run("v2 extra column", func(t *testing.T) {
		db := populatedV2(t)
		if _, err := db.Exec(`ALTER TABLE tasks ADD COLUMN unknown_data TEXT`); err != nil {
			t.Fatal(err)
		}
		if err := Migrate(db); err == nil || !strings.Contains(err.Error(), "unexpected workspace table tasks") {
			t.Fatalf("got %v", err)
		}
		var count int
		if err := db.QueryRow(`SELECT COUNT(*) FROM tasks WHERE id='t'`).Scan(&count); err != nil || count != 1 {
			t.Fatalf("data changed: %d %v", count, err)
		}
	})
	t.Run("v3 token boundary changes constraint", func(t *testing.T) {
		db := openTestDB(t, filepath.Join(t.TempDir(), "bad-token.sqlite"))
		if err := Migrate(db); err != nil {
			t.Fatal(err)
		}
		for _, q := range []string{`DROP TABLE task_labels`, `DROP TABLE tasks`, `CREATE TABLE tasks (id TEXT PRIMARY KEY, account_id TEXT NOT NULL REFERENCES accounts(id), project_id TEXT, section_id TEXT, title TEXT NOT NULL, note TEXTNOT NULL DEFAULT '', link TEXT NOT NULL DEFAULT '', priority INTEGER NOT NULL DEFAULT 0 CHECK(priority BETWEEN 0 AND 3), UNIQUE(id,account_id), CHECK(section_id IS NULL OR project_id IS NOT NULL), FOREIGN KEY(project_id,account_id) REFERENCES projects(id,account_id), FOREIGN KEY(section_id,project_id,account_id) REFERENCES sections(id,project_id,account_id))`, `CREATE TABLE task_labels (task_id TEXT NOT NULL, label_id TEXT NOT NULL, account_id TEXT NOT NULL, PRIMARY KEY(task_id,label_id), FOREIGN KEY(task_id,account_id) REFERENCES tasks(id,account_id) ON DELETE CASCADE, FOREIGN KEY(label_id,account_id) REFERENCES labels(id,account_id))`} {
			if _, err := db.Exec(q); err != nil {
				t.Fatal(err)
			}
		}
		if err := Migrate(db); err == nil || !strings.Contains(err.Error(), "unexpected workspace table tasks") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("v3 missing foreign keys", func(t *testing.T) {
		db := openTestDB(t, filepath.Join(t.TempDir(), "v3.sqlite"))
		if err := Migrate(db); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`DROP TABLE task_labels`); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`CREATE TABLE task_labels(task_id TEXT,label_id TEXT,account_id TEXT)`); err != nil {
			t.Fatal(err)
		}
		if err := Migrate(db); err == nil || !strings.Contains(err.Error(), "unexpected workspace table task_labels") {
			t.Fatalf("got %v", err)
		}
	})
}

func TestWorkspaceV3RejectsDependencies(t *testing.T) {
	for _, tc := range []struct{ name, ddl string }{
		{"view", `CREATE VIEW task_view AS SELECT * FROM tasks`},
		{"trigger", `CREATE TRIGGER task_trigger AFTER UPDATE ON projects BEGIN DELETE FROM tasks WHERE id='t'; END`},
		{"foreign key", `CREATE TABLE related(id TEXT PRIMARY KEY, task_id TEXT REFERENCES tasks(id) ON DELETE CASCADE)`},
		{"extra index", `CREATE UNIQUE INDEX extra_task_title ON tasks(title)`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := populatedV2(t)
			if _, err := db.Exec(tc.ddl); err != nil {
				t.Fatal(err)
			}
			if tc.name == "foreign key" {
				if _, err := db.Exec(`INSERT INTO related VALUES('related','t')`); err != nil {
					t.Fatal(err)
				}
			}
			if err := Migrate(db); err == nil || !strings.Contains(err.Error(), "before migration 3") {
				t.Fatalf("got %v", err)
			}
			var count int
			if err := db.QueryRow(`SELECT COUNT(*) FROM tasks WHERE id='t'`).Scan(&count); err != nil || count != 1 {
				t.Fatalf("task lost: %d %v", count, err)
			}
			if tc.name == "foreign key" {
				if err := db.QueryRow(`SELECT COUNT(*) FROM related`).Scan(&count); err != nil || count != 1 {
					t.Fatalf("dependent lost: %d %v", count, err)
				}
			}
		})
	}
}

func TestWorkspaceV3RejectsMisleadingIndexAndSQLitePrefixDependency(t *testing.T) {
	t.Run("unexpected named index", func(t *testing.T) {
		db := populatedV2(t)
		if _, err := db.Exec(`DROP INDEX tasks_owner_idx`); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`CREATE UNIQUE INDEX tasks_owner_idx ON tasks(title)`); err != nil {
			t.Fatal(err)
		}
		if err := Migrate(db); err == nil || !strings.Contains(err.Error(), "unexpected task index") {
			t.Fatalf("got %v", err)
		}
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM tasks WHERE id='t'`).Scan(&n); err != nil || n != 1 {
			t.Fatalf("task lost: %d %v", n, err)
		}
	})
	t.Run("sqliteExtra incoming foreign key", func(t *testing.T) {
		db := populatedV2(t)
		if _, err := db.Exec(`CREATE TABLE sqliteExtra(id TEXT PRIMARY KEY, task_id TEXT REFERENCES tasks(id) ON DELETE CASCADE)`); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO sqliteExtra VALUES('x','t')`); err != nil {
			t.Fatal(err)
		}
		if err := Migrate(db); err == nil || !strings.Contains(err.Error(), "foreign key references tasks") {
			t.Fatalf("got %v", err)
		}
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM sqliteExtra WHERE id='x'`).Scan(&n); err != nil || n != 1 {
			t.Fatalf("dependent lost: %d %v", n, err)
		}
	})
}

func TestWorkspaceV3ChecksMainSchemaForeignKeys(t *testing.T) {
	t.Run("temporary table shadows dependent table", func(t *testing.T) {
		db := populatedV2(t)
		db.SetMaxOpenConns(1)
		db.SetMaxIdleConns(1)
		for _, q := range []string{`CREATE TABLE dependent(id TEXT PRIMARY KEY, task_id TEXT REFERENCES tasks(id) ON DELETE CASCADE)`, `INSERT INTO dependent VALUES('x','t')`, `CREATE TEMP TABLE dependent(id TEXT)`} {
			if _, err := db.Exec(q); err != nil {
				t.Fatal(err)
			}
		}
		if err := Migrate(db); err == nil || !strings.Contains(err.Error(), "foreign key references tasks") {
			t.Fatalf("got %v", err)
		}
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM main.dependent WHERE id='x'`).Scan(&n); err != nil || n != 1 {
			t.Fatalf("dependent lost: %d %v", n, err)
		}
	})
	t.Run("foreign key without explicit target column", func(t *testing.T) {
		db := populatedV2(t)
		if _, err := db.Exec(`CREATE TABLE unrelated(owner TEXT REFERENCES accounts)`); err != nil {
			t.Fatal(err)
		}
		if err := Migrate(db); err != nil {
			t.Fatalf("unrelated implicit foreign key rejected: %v", err)
		}
	})
	t.Run("temporary workspace table with v3 marker", func(t *testing.T) {
		db := openTestDB(t, filepath.Join(t.TempDir(), "temp-v3.sqlite"))
		if err := Migrate(db); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`CREATE TEMP TABLE tasks(id TEXT)`); err != nil {
			t.Fatal(err)
		}
		if err := Migrate(db); err == nil || !strings.Contains(err.Error(), "temporary workspace object") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("temporary workspace table", func(t *testing.T) {
		db := populatedV2(t)
		db.SetMaxOpenConns(1)
		db.SetMaxIdleConns(1)
		if _, err := db.Exec(`CREATE TEMP TABLE tasks(id TEXT)`); err != nil {
			t.Fatal(err)
		}
		if err := Migrate(db); err == nil || !strings.Contains(err.Error(), "temporary workspace object") {
			t.Fatalf("got %v", err)
		}
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM main.tasks WHERE id='t'`).Scan(&n); err != nil || n != 1 {
			t.Fatalf("task lost: %d %v", n, err)
		}
	})
}

func TestWorkspaceV3RejectsTemporaryViewAfterMigration(t *testing.T) {
	db := openTestDB(t, filepath.Join(t.TempDir(), "temp-view.sqlite"))
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TEMP VIEW tasks AS SELECT 'hidden' AS id`); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(db); err == nil || !strings.Contains(err.Error(), "temporary workspace object") {
		t.Fatalf("got %v", err)
	}
}

func TestWorkspaceV3MigrationRollback(t *testing.T) {
	db := populatedV2(t)
	// Force a transaction failure after table rebuild, not a production DB.
	if _, err := db.Exec(`CREATE TRIGGER reject_v3 BEFORE INSERT ON schema_migrations WHEN NEW.version=3 BEGIN SELECT RAISE(ABORT, 'test rollback'); END`); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(db); err == nil || !strings.Contains(err.Error(), "test rollback") {
		t.Fatalf("expected trigger failure, got %v", err)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version=3`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("marker: %d %v", count, err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name IN ('labels','task_labels','tasks_v2')`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("partial migration: %d %v", count, err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM tasks WHERE id='t' AND title='Ex2'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("original task lost: %d %v", count, err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err := validateWorkspaceSchema(tx, 2); err != nil {
		t.Fatalf("original schema changed: %v", err)
	}
}
