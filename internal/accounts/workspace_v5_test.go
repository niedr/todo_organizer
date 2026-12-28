package accounts

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// Historical V4 task/state/label data and a functioning old session. Do not
// build the fixture by running the current application migration backwards.
func populatedV4(t *testing.T) *sql.DB {
	t.Helper()
	db := populatedV3(t)
	for _, q := range []string{
		`CREATE TABLE task_states (task_id TEXT NOT NULL PRIMARY KEY, account_id TEXT NOT NULL, parent_id TEXT, completed INTEGER NOT NULL DEFAULT 0 CHECK(completed IN (0,1)), CHECK(parent_id IS NULL OR parent_id != task_id), FOREIGN KEY(task_id,account_id) REFERENCES tasks(id,account_id) ON DELETE CASCADE, FOREIGN KEY(parent_id,account_id) REFERENCES tasks(id,account_id))`,
		`CREATE INDEX task_states_parent_idx ON task_states(account_id,parent_id)`,
		`INSERT INTO tasks(id,account_id,project_id,section_id,title) VALUES('child','a','p','s','Teil 1')`,
		`INSERT INTO task_states VALUES('child','a','t',1)`, `INSERT INTO schema_migrations VALUES(4,1)`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func TestTaskPlanningPatchAndPersistence(t *testing.T) {
	db := populatedV4(t)
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	h := NewHandler(db, true, testSetupToken)
	c := &http.Cookie{Name: sessionCookie, Value: "old-session"}
	const route = "/api/v1/workspace/tasks"
	request := func(method, path string, body any, cookie *http.Cookie, code int) *httptest.ResponseRecorder {
		t.Helper()
		r := jsonRequest(t, h, method, path, body, cookie)
		expect(t, r.Code, code, r.Body.String())
		return r
	}
	checkPlan := func(r *httptest.ResponseRecorder, want map[string]any) {
		t.Helper()
		var obj map[string]any
		if err := json.Unmarshal(r.Body.Bytes(), &obj); err != nil {
			t.Fatal(err)
		}
		for _, key := range []string{"estimate_minutes", "remaining_minutes", "wished_day", "deadline"} {
			v, present := obj[key]
			if !present || !reflect.DeepEqual(v, want[key]) {
				t.Fatalf("%s: got %v (present %v), want %v", key, v, present, want[key])
			}
		}
	}
	checkPlan(request("GET", route+"/t", nil, c, 200), nil)
	if v := readTask(t, h, "t", c); v.Title != "GNSS Ex2" || v.Note != "Notiz" || !reflect.DeepEqual(v.LabelIDs, []string{"l"}) {
		t.Fatalf("V4 task changed: %+v", v)
	}
	if v := readTask(t, h, "child", c); v.ParentID != "t" || !v.Completed {
		t.Fatalf("V4 child changed: %+v", v)
	}
	checkPlan(request("POST", route, map[string]any{"title": "Ohne Planung"}, c, 201), nil)
	due := map[string]any{"value": "2026-10-25T02:30:00+02:00", "zone": "Europe/Berlin"}
	want := map[string]any{"estimate_minutes": float64(120), "remaining_minutes": float64(0), "wished_day": "2026-10-24", "deadline": due}
	r := request("POST", route, map[string]any{"title": "Geplant", "parent_id": "t", "estimate_minutes": 120, "remaining_minutes": 0, "wished_day": "2026-10-24", "deadline": due}, c, 201)
	checkPlan(r, want)
	id := responseID(t, r.Body.Bytes())
	path := route + "/" + id
	checkPlan(request("GET", path, nil, c, 200), want)
	patch := func(body any) {
		t.Helper()
		request("PATCH", path, body, c, 204)
		checkPlan(request("GET", path, nil, c, 200), want)
	}
	want["remaining_minutes"] = float64(30)
	patch(map[string]any{"remaining_minutes": 30})
	want["estimate_minutes"] = float64(90)
	patch(map[string]any{"estimate_minutes": 90}) // correcting the estimate must not change the manual remainder
	want["wished_day"] = "2026-10-26"
	patch(map[string]string{"wished_day": "2026-10-26"})
	due = map[string]any{"value": "2026-10-25T02:30:00+01:00", "zone": "Europe/Berlin"}
	want["deadline"] = due
	patch(map[string]any{"deadline": due})
	want["remaining_minutes"] = nil
	patch(map[string]any{"remaining_minutes": nil})
	want["deadline"] = map[string]any{"value": "2028-02-29"}
	patch(map[string]any{"deadline": want["deadline"], "title": "Geändert", "completed": true})
	if v := readTask(t, h, id, c); !v.Completed || v.Title != "Geändert" {
		t.Fatal("combined patch lost state")
	}
	// Failure or silently ignored write of the last part must roll back the whole update/creation.
	before := readTask(t, h, id, c)
	for _, raise := range []string{"IGNORE", "ABORT,'test failure'"} {
		if _, err := db.Exec(`CREATE TRIGGER stop_plan BEFORE INSERT ON task_plans BEGIN SELECT RAISE(` + raise + `); END`); err != nil {
			t.Fatal(err)
		}
		request("PATCH", path, map[string]any{"remaining_minutes": 7, "completed": false, "title": "rollback"}, c, 500)
		request("POST", route, map[string]any{"parent_id": "t", "title": "rollback", "estimate_minutes": 7, "label_ids": []string{"l"}}, c, 500)
		if !reflect.DeepEqual(before, readTask(t, h, id, c)) {
			t.Fatal("partial state update")
		}
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM tasks WHERE title='rollback'`).Scan(&n); err != nil || n != 0 {
			t.Fatal("partial task creation", n, err)
		}
		if _, err := db.Exec(`DROP TRIGGER stop_plan`); err != nil {
			t.Fatal(err)
		}
	}
	request("POST", "/api/v1/accounts", map[string]string{"email": "other@example.test", "password": "correct horse battery"}, c, 201)
	otherLogin := request("POST", "/session", map[string]string{"email": "other@example.test", "password": "correct horse battery"}, nil, 200)
	other := sessionFrom(t, otherLogin)
	request("PATCH", path, map[string]any{"remaining_minutes": 25}, other, 404)
	request("GET", path, nil, other, 404)
	if r := request("GET", route, nil, other, 200); r.Body.String() != "[]\n" {
		t.Fatal("other account list is not empty")
	}
	if _, err := db.Exec(`INSERT INTO task_plans(task_id,account_id,remaining_minutes) VALUES('t',?,5)`, responseID(t, otherLogin.Body.Bytes())); err == nil {
		t.Fatal("foreign plan accepted")
	}
	want["remaining_minutes"] = float64(0)
	patch(map[string]any{"remaining_minutes": 0})
	var dbPath string
	if err := db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&dbPath); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db = openTestDB(t, dbPath)
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	h = NewHandler(db, true, testSetupToken)
	checkPlan(request("GET", path, nil, c, 200), want)
	r = request("GET", route, nil, c, 200)
	var list []map[string]any
	if err := json.Unmarshal(r.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	matched := 0
	for _, v := range list {
		if v["id"] == id || v["id"] == "t" {
			matched++
			for k, w := range want {
				if v["id"] == "t" {
					w = nil
				}
				if got, ok := v[k]; !ok || !reflect.DeepEqual(got, w) {
					t.Fatalf("list/detail mismatch for %s/%s", v["id"], k)
				}
			}
		}
	}
	if matched != 2 {
		t.Fatalf("list matches %d", matched)
	}
	want["deadline"], want["estimate_minutes"], want["wished_day"], want["remaining_minutes"] = nil, nil, nil, nil
	patch(map[string]any{"deadline": nil, "estimate_minutes": nil, "wished_day": nil, "remaining_minutes": nil})
}

func TestTaskPlanningRejectsInvalidInput(t *testing.T) {
	db := populatedV4(t)
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	h := NewHandler(db, true, testSetupToken)
	c := &http.Cookie{Name: sessionCookie, Value: "old-session"}
	before := readTask(t, h, "t", c)
	due := func(value, zone string) map[string]any {
		return map[string]any{"deadline": map[string]string{"value": value, "zone": zone}}
	}
	for _, invalid := range []map[string]any{
		{"estimate_minutes": -1}, {"remaining_minutes": 1.5}, {"remaining_minutes": 2147483648}, {"estimate_minutes": "20"},
		{"wished_day": "2025-02-29"}, {"wished_day": "0000-01-01"}, {"wished_day": ""},
		{"deadline": "2026-10-25"}, {"deadline": map[string]string{}}, {"deadline": map[string]string{"value": "2026-10-25", "unknown": "key"}},
		due("2026-10-25", "Europe/Berlin"), due("2026-10-25T02:30:00+01:00", ""),
		due("2026-03-29T02:30:00+01:00", "Europe/Berlin"), due("2026-10-25T02:30:00+03:00", "Europe/Berlin"),
		due("2026-10-25T02:30:00Z", "Local"), due("2026-10-25T02:30:00Z", "invalid/timezone"), due("2026-10-25T02:30:00+01:00", "Europe//Berlin"),
	} {
		invalid["title"] = "Do not save"
		for _, method := range []string{"POST", "PATCH"} {
			path := "/api/v1/workspace/tasks"
			if method == "PATCH" {
				path += "/t"
			}
			r := jsonRequest(t, h, method, path, invalid, c)
			if r.Code != 400 {
				t.Fatalf("%s %v: %d", method, invalid, r.Code)
			}
		}
	}
	if !reflect.DeepEqual(before, readTask(t, h, "t", c)) {
		t.Fatal("invalid patch changed task")
	}
}

func TestWorkspaceV5MigrationFailsClosed(t *testing.T) {
	for _, tc := range []struct {
		name, ddl string
		applied   bool
	}{
		{"unmarked table", `CREATE TABLE task_plans(extra TEXT)`, false},
		{"temporary shadow", `CREATE TEMP VIEW task_plans AS SELECT * FROM tasks`, false},
		{"missing table", `DROP TABLE task_plans`, true},
		{"wrong table", `DROP TABLE task_plans; CREATE TABLE task_plans(task_id TEXT PRIMARY KEY,estimate_minutes INTEGER)`, true},
		{"marker failure", `CREATE TRIGGER stop_marker BEFORE INSERT ON schema_migrations WHEN NEW.version=5 BEGIN SELECT RAISE(IGNORE); END`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := populatedV4(t)
			if tc.applied {
				if err := Migrate(db); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := db.Exec(tc.ddl); err != nil {
				t.Fatal(err)
			}
			if err := Migrate(db); err == nil {
				t.Fatal("accepted invalid schema")
			}
			var n int
			if err := db.QueryRow(`SELECT COUNT(*) FROM task_states WHERE task_id='child' AND completed=1`).Scan(&n); err != nil || n != 1 {
				t.Fatal("V4 data changed", err, n)
			}
			if !tc.applied {
				if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version=5`).Scan(&n); err != nil || n != 0 {
					t.Fatal("unexpected marker", err, n)
				}
			}
			if tc.name == "marker failure" {
				if err := db.QueryRow(`SELECT COUNT(*) FROM main.sqlite_master WHERE name='task_plans'`).Scan(&n); err != nil || n != 0 {
					t.Fatal("migration did not roll back", err, n)
				}
			}
		})
	}
}
