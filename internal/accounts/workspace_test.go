package accounts

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func responseID(t *testing.T, rbody []byte) string {
	t.Helper()
	var v struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rbody, &v); err != nil || v.ID == "" {
		t.Fatalf("missing id: %s %v", rbody, err)
	}
	return v.ID
}
func expect(t *testing.T, got, want int, body string) {
	t.Helper()
	if got != want {
		t.Fatalf("status %d, want %d: %s", got, want, body)
	}
}
func TestWorkspaceIsolationAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "workspace.sqlite")
	db := openTestDB(t, path)
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	h := NewHandler(db, true, testSetupToken)
	owner := jsonRequestWithSetupToken(t, h, "POST", "/setup", map[string]string{"email": "one@example.test", "password": "correct horse battery"}, nil, testSetupToken)
	expect(t, owner.Code, 201, owner.Body.String())
	c1 := sessionFrom(t, owner)
	r := jsonRequest(t, h, "POST", "/api/v1/accounts", map[string]string{"email": "two@example.test", "password": "correct horse battery"}, c1)
	expect(t, r.Code, 201, r.Body.String())
	r = jsonRequest(t, h, "POST", "/session", map[string]string{"email": "two@example.test", "password": "correct horse battery"}, nil)
	expect(t, r.Code, 200, r.Body.String())
	c2 := sessionFrom(t, r)
	post := func(path string, body any, c *http.Cookie) string {
		t.Helper()
		r := jsonRequest(t, h, "POST", "/api/v1/workspace/"+path, body, c)
		expect(t, r.Code, 201, r.Body.String())
		return responseID(t, r.Body.Bytes())
	}
	p1 := post("projects", map[string]string{"name": "Studium"}, c1)
	p2 := post("projects", map[string]string{"name": "Privat"}, c1)
	foreign := post("projects", map[string]string{"name": "Fremd"}, c2)
	s1 := post("sections", map[string]string{"project_id": p1, "name": "GNSS"}, c1)
	s2 := post("sections", map[string]string{"project_id": p2, "name": "Andere"}, c1)
	id := post("tasks", map[string]string{"project_id": p1, "section_id": s1, "title": "Ex2"}, c1)
	var ownerID string
	if err := db.QueryRow("SELECT account_id FROM projects WHERE id=?", p1).Scan(&ownerID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO tasks(id, account_id, project_id, section_id, title) VALUES(?,?,?,?,?)`, "invalid", ownerID, p1, s2, "invalid"); err == nil {
		t.Fatal("composite foreign key allowed a section from another project")
	}
	for _, tc := range []struct {
		method, path string
		body         any
		cookie       *http.Cookie
		want         int
	}{
		{"GET", "/api/v1/workspace/tasks/" + id, nil, c2, 404}, {"PATCH", "/api/v1/workspace/tasks/" + id, map[string]string{"title": "fremd"}, c2, 404},
		{"POST", "/api/v1/workspace/sections", map[string]string{"project_id": p1, "name": "fremd"}, c2, 404},
		{"POST", "/api/v1/workspace/tasks", map[string]string{"project_id": p1, "section_id": s1, "title": "fremd"}, c2, 404},
		{"POST", "/api/v1/workspace/tasks", map[string]string{"project_id": p1, "section_id": s2, "title": "mismatch"}, c1, 404},
		{"POST", "/api/v1/workspace/tasks", map[string]string{"project_id": foreign, "section_id": s1, "title": "mismatch"}, c1, 404},
		{"GET", "/api/v1/workspace/tasks", nil, nil, 401},
	} {
		r := jsonRequest(t, h, tc.method, tc.path, tc.body, tc.cookie)
		expect(t, r.Code, tc.want, r.Body.String())
	}
	for _, kind := range []string{"projects", "sections", "tasks"} {
		r := jsonRequest(t, h, "GET", "/api/v1/workspace/"+kind, nil, c2)
		expect(t, r.Code, 200, r.Body.String())
		if strings.Contains(r.Body.String(), p1) || strings.Contains(r.Body.String(), s1) || strings.Contains(r.Body.String(), "Ex2") {
			t.Fatalf("foreign data in %s: %s", kind, r.Body)
		}
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM tasks").Scan(&count); err != nil || count != 1 {
		t.Fatalf("task count %d: %v", count, err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db2 := openTestDB(t, path)
	if err := Migrate(db2); err != nil {
		t.Fatal(err)
	}
	h = NewHandler(db2, true, testSetupToken)
	r = jsonRequest(t, h, "GET", "/api/v1/workspace/tasks/"+id, nil, c1)
	expect(t, r.Code, 200, r.Body.String())
	if !strings.Contains(r.Body.String(), "Ex2") {
		t.Fatal(r.Body.String())
	}
	r = jsonRequest(t, h, "PATCH", "/api/v1/workspace/tasks/"+id, map[string]string{"title": "Ex2 geändert"}, c1)
	expect(t, r.Code, 204, r.Body.String())
	r = jsonRequest(t, h, "GET", "/api/v1/workspace/tasks", nil, c1)
	if !strings.Contains(r.Body.String(), "Ex2 geändert") {
		t.Fatal(r.Body.String())
	}
}

func TestWorkspacePageAvailable(t *testing.T) {
	h, _ := testServer(t)
	r := jsonRequest(t, h, "GET", "/", nil, nil)
	expect(t, r.Code, 200, r.Body.String())
	for _, marker := range []string{`id="login" method="post" action="/session"`, `id="project"`, `id="section"`, `id="task"`, `id="list"`} {
		if !strings.Contains(r.Body.String(), marker) {
			t.Fatalf("missing %s", marker)
		}
	}
}

func TestWorkspaceMigrationRejectsMissingTableAfterMarker(t *testing.T) {
	db := openTestDB(t, filepath.Join(t.TempDir(), "missing.sqlite"))
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DROP TABLE tasks`); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(db); err == nil || !strings.Contains(err.Error(), "workspace migration 2 is incomplete") {
		t.Fatalf("got %v, want rejection", err)
	}
}

func TestWorkspaceMigrationRejectsExistingTables(t *testing.T) {
	db := openTestDB(t, filepath.Join(t.TempDir(), "collision.sqlite"))
	if _, err := db.Exec(`CREATE TABLE projects(id TEXT)`); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(db); err == nil || !strings.Contains(err.Error(), "workspace tables exist without migration 2") {
		t.Fatalf("got %v, want rejection", err)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE name='schema_migrations'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("migration not rolled back: %d %v", count, err)
	}
}

func TestWorkspaceMigrationFromK06(t *testing.T) {
	db := openTestDB(t, filepath.Join(t.TempDir(), "k06.sqlite"))
	// Independent fixture for the K06 tables, before invoking the new migrator.
	for _, q := range []string{
		`CREATE TABLE schema_migrations(version INTEGER PRIMARY KEY, applied_at INTEGER NOT NULL)`,
		`INSERT INTO schema_migrations VALUES(1, 1)`,
		`CREATE TABLE accounts(id TEXT PRIMARY KEY, email TEXT NOT NULL UNIQUE COLLATE NOCASE, password_hash TEXT NOT NULL, role TEXT NOT NULL CHECK(role IN ('operator','user')), created_at INTEGER NOT NULL, operator_slot INTEGER UNIQUE CHECK(operator_slot IS NULL OR operator_slot=1))`,
		`CREATE TABLE sessions(token_hash TEXT PRIMARY KEY, account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE, created_at INTEGER NOT NULL, expires_at INTEGER NOT NULL)`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("correct horse battery"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO accounts VALUES(?, ?, ?, 'operator', ?, 1)`, "owner", "owner@example.test", string(hash), time.Now().Unix()); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO sessions VALUES(?, ?, ?, ?)`, hashToken("old-token"), "owner", time.Now().Unix(), time.Now().Add(time.Hour).Unix()); err != nil {
		t.Fatal(err)
	}
	h := NewHandler(db, true, testSetupToken)
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	r := jsonRequest(t, h, "GET", "/api/v1/me", nil, &http.Cookie{Name: sessionCookie, Value: "old-token"})
	expect(t, r.Code, 200, r.Body.String())
	r = jsonRequest(t, h, "POST", "/session", map[string]string{"email": "owner@example.test", "password": "correct horse battery"}, nil)
	expect(t, r.Code, 200, r.Body.String())
	r = jsonRequest(t, h, "GET", "/api/v1/workspace/projects", nil, sessionFrom(t, r))
	expect(t, r.Code, 200, r.Body.String())
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version=2").Scan(&count); err != nil || count != 1 {
		t.Fatalf("migration count %d: %v", count, err)
	}
}
