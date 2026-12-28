package accounts

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"
)

func TestBoardGroupMoveIsolationPersistenceAndRollback(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.sqlite")
	db := openTestDB(t, path)
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	h := NewHandler(db, true, testSetupToken)
	setup := jsonRequestWithSetupToken(t, h, "POST", "/setup", map[string]string{"email": "a@example.test", "password": "correct horse battery"}, nil, testSetupToken)
	expect(t, setup.Code, 201, setup.Body.String())
	a := sessionFrom(t, setup)
	aID := responseID(t, setup.Body.Bytes())
	r := jsonRequest(t, h, "POST", "/api/v1/accounts", map[string]string{"email": "b@example.test", "password": "correct horse battery"}, a)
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
	otherP := create("projects", map[string]string{"name": "Andere"}, a)
	foreignP := create("projects", map[string]string{"name": "Privat"}, b)
	source := create("sections", map[string]string{"project_id": p, "name": "GNSS"}, a)
	target := create("sections", map[string]string{"project_id": p, "name": "DeepLearning"}, a)
	otherS := create("sections", map[string]string{"project_id": otherP, "name": "Anderes"}, a)
	foreignS := create("sections", map[string]string{"project_id": foreignP, "name": "Fremd"}, b)
	label := create("labels", map[string]string{"name": "Lernen"}, a)
	root := create("tasks", map[string]any{"title": "GNSS Ex2", "project_id": p, "section_id": source, "note": "Notiz", "link": "https://example.test/aufgabe", "priority": 3, "label_ids": []string{label}, "estimate_minutes": 120, "remaining_minutes": 45, "wished_day": "2026-11-26", "deadline": map[string]string{"value": "2026-11-27T18:00:00+01:00", "zone": "Europe/Berlin"}}, a)
	child := create("tasks", map[string]any{"title": "Kind", "parent_id": root, "note": "Kindnotiz", "label_ids": []string{label}}, a)
	grandchild := create("tasks", map[string]string{"title": "Enkel", "parent_id": child}, a)
	unrelated := create("tasks", map[string]string{"title": "Andere Aufgabe", "project_id": p, "section_id": source}, a)
	foreign := create("tasks", map[string]string{"title": "Privat", "project_id": foreignP, "section_id": foreignS}, b)
	inbox := create("tasks", map[string]string{"title": "Eingang"}, a)
	r = jsonRequest(t, h, "PATCH", "/api/v1/workspace/tasks/"+child, map[string]bool{"completed": true}, a)
	expect(t, r.Code, 204, r.Body.String())
	before := map[string]task{}
	for _, id := range []string{root, child, grandchild, unrelated} {
		before[id] = readTask(t, h, id, a)
	}
	body := func(from, to string) map[string]string {
		return map[string]string{"project_id": p, "from_section_id": from, "section_id": to}
	}
	move := func(id string, in any, c *http.Cookie, want int) *httptest.ResponseRecorder {
		t.Helper()
		r := jsonRequest(t, h, "POST", "/api/v1/workspace/tasks/"+id+"/move", in, c)
		expect(t, r.Code, want, r.Body.String())
		return r
	}
	r = move(root, body(source, target), a, 200)
	var result groupMoveResult
	if err := json.Unmarshal(r.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	expectedIDs := []string{root, child, grandchild}
	sort.Strings(expectedIDs)
	if result.ProjectID != p || result.SectionID != target || !reflect.DeepEqual(result.TaskIDs, expectedIDs) {
		t.Fatalf("bad move result: %+v", result)
	}
	for _, id := range []string{root, child, grandchild} {
		got := readTask(t, h, id, a)
		want := before[id]
		want.SectionID = target
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("move lost fields: got %+v want %+v", got, want)
		}
	}
	if !reflect.DeepEqual(readTask(t, h, unrelated, a), before[unrelated]) {
		t.Fatal("moved unrelated task")
	}
	for _, tc := range []struct {
		id   string
		in   any
		c    *http.Cookie
		want int
	}{
		{root, body(source, target), a, 409}, // stale source, even if target already matches
		{root, body(target, foreignS), a, 404}, {root, body(target, otherS), a, 404},
		{root, body(target, target), b, 404}, {foreign, body(foreignS, target), a, 404},
		{child, body(target, source), a, 400}, {grandchild, body(target, source), a, 400},
		{inbox, body("", target), a, 400}, {"missing", body(target, source), a, 404},
		{root, map[string]string{"project_id": otherP, "from_section_id": target, "section_id": otherS}, a, 409},
	} {
		move(tc.id, tc.in, tc.c, tc.want)
	}
	for _, in := range []any{map[string]any{}, map[string]any{"project_id": p, "from_section_id": target}, map[string]any{"project_id": p, "from_section_id": nil, "section_id": ""}, map[string]any{"project_id": p, "from_section_id": target, "section_id": nil}, map[string]any{"project_id": nil, "from_section_id": target, "section_id": ""}, map[string]any{"project_id": p, "from_section_id": target, "section_id": 1}} {
		move(root, in, a, 400)
	}
	// Expected-account header must protect this nested endpoint too.
	req := httptest.NewRequest("POST", "/api/v1/workspace/tasks/"+root+"/move", strings.NewReader(`{"project_id":"`+p+`","from_section_id":"`+target+`","section_id":""}`))
	req.AddCookie(b)
	req.Header.Set(accountHeader, aID)
	req.Header.Set("Content-Type", "application/json")
	out := httptest.NewRecorder()
	h.ServeHTTP(out, req)
	expect(t, out.Code, 409, out.Body.String())
	// Same-target no-op remains successful only with a current source.
	move(root, body(target, target), a, 200)
	move(root, body(target, source), nil, 401)
	missingHeader := httptest.NewRequest("POST", "/api/v1/workspace/tasks/"+root+"/move", strings.NewReader(`{}`))
	missingHeader.AddCookie(a)
	missingHeader.Header.Set("Content-Type", "application/json")
	missingResponse := httptest.NewRecorder()
	h.ServeHTTP(missingResponse, missingHeader)
	expect(t, missingResponse.Code, 400, missingResponse.Body.String())
	r = jsonRequest(t, h, "GET", "/api/v1/workspace/tasks/"+root+"/move", nil, a)
	expect(t, r.Code, 405, r.Body.String())
	// A trigger aborting any group member rolls back the whole group.
	if _, err := db.Exec(`CREATE TRIGGER fail_group BEFORE UPDATE OF section_id ON tasks WHEN OLD.id='` + child + `' BEGIN SELECT RAISE(ABORT,'isolated move failure'); END`); err != nil {
		t.Fatal(err)
	}
	move(root, body(target, source), a, 500)
	for _, id := range []string{root, child, grandchild} {
		if readTask(t, h, id, a).SectionID != target {
			t.Fatal("partial move committed")
		}
	}
	if _, err := db.Exec(`DROP TRIGGER fail_group`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TRIGGER ignore_group BEFORE UPDATE OF section_id ON tasks WHEN OLD.id='` + child + `' BEGIN SELECT RAISE(IGNORE); END`); err != nil {
		t.Fatal(err)
	}
	move(root, body(target, source), a, 500)
	for _, id := range []string{root, child, grandchild} {
		if readTask(t, h, id, a).SectionID != target {
			t.Fatal("short update committed a partial group")
		}
	}
	if _, err := db.Exec(`DROP TRIGGER ignore_group`); err != nil {
		t.Fatal(err)
	}
	move(root, body(target, ""), a, 200)
	for _, id := range []string{root, child, grandchild} {
		if readTask(t, h, id, a).SectionID != "" {
			t.Fatal("no-section move incomplete")
		}
	}
	move(root, body("", source), a, 200)
	// An externally split tree is rejected rather than partially repaired.
	if _, err := db.Exec(`UPDATE tasks SET section_id=? WHERE id=?`, target, grandchild); err != nil {
		t.Fatal(err)
	}
	move(root, body(source, target), a, 409)
	if readTask(t, h, root, a).SectionID != source {
		t.Fatal("inconsistent move changed root")
	}
	if _, err := db.Exec(`UPDATE tasks SET section_id=? WHERE id=?`, source, grandchild); err != nil {
		t.Fatal(err)
	}
	move(root, body(source, target), a, 200)
	for _, id := range []string{root, child, grandchild} {
		v := before[id]
		v.SectionID = target
		before[id] = v
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db = openTestDB(t, path)
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	h = NewHandler(db, true, testSetupToken)
	for _, id := range []string{root, child, grandchild, unrelated} {
		if got := readTask(t, h, id, a); !reflect.DeepEqual(got, before[id]) {
			t.Fatalf("restart differs: %+v", got)
		}
	}
	if got := readTask(t, h, foreign, b); got.SectionID != foreignS {
		t.Fatal("foreign placement changed")
	}
}

func TestBoardMoveOfLegacyV3Root(t *testing.T) {
	db := populatedV3(t)
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	h := NewHandler(db, true, testSetupToken)
	cookie := &http.Cookie{Name: sessionCookie, Value: "old-session"}
	r := jsonRequest(t, h, "POST", "/api/v1/workspace/sections", map[string]string{"name": "DeepLearning", "project_id": "p"}, cookie)
	expect(t, r.Code, 201, r.Body.String())
	target := responseID(t, r.Body.Bytes())
	r = jsonRequest(t, h, "POST", "/api/v1/workspace/tasks", map[string]string{"title": "New child", "parent_id": "t"}, cookie)
	expect(t, r.Code, 201, r.Body.String())
	child := responseID(t, r.Body.Bytes())
	r = jsonRequest(t, h, "POST", "/api/v1/workspace/tasks/t/move", map[string]string{"project_id": "p", "from_section_id": "s", "section_id": target}, cookie)
	expect(t, r.Code, 200, r.Body.String())
	for _, id := range []string{"t", child} {
		if readTask(t, h, id, cookie).SectionID != target {
			t.Fatal("legacy group did not move")
		}
	}
}

func TestConcurrentGroupMoveAndChildCreation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "parallel-board.sqlite")
	db := openTestDB(t, path)
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	h := NewHandler(db, true, testSetupToken)
	r := jsonRequestWithSetupToken(t, h, "POST", "/setup", map[string]string{"email": "a@example.test", "password": "correct horse battery"}, nil, testSetupToken)
	expect(t, r.Code, 201, r.Body.String())
	cookie := sessionFrom(t, r)
	create := func(kind string, in any) string {
		t.Helper()
		r := jsonRequest(t, h, "POST", "/api/v1/workspace/"+kind, in, cookie)
		expect(t, r.Code, 201, r.Body.String())
		return responseID(t, r.Body.Bytes())
	}
	p := create("projects", map[string]string{"name": "Studium"})
	from := create("sections", map[string]string{"project_id": p, "name": "GNSS"})
	to := create("sections", map[string]string{"project_id": p, "name": "DeepLearning"})
	db2 := openTestDB(t, path)
	if err := Migrate(db2); err != nil {
		t.Fatal(err)
	}
	h2 := NewHandler(db2, true, testSetupToken)
	// Both successful serial orders are deterministic: create-then-move is
	// covered above, while move-then-create must inherit the new section.
	movedRoot := create("tasks", map[string]string{"title": "Move first", "project_id": p, "section_id": from})
	r = jsonRequest(t, h, "POST", "/api/v1/workspace/tasks/"+movedRoot+"/move", map[string]string{"project_id": p, "from_section_id": from, "section_id": to}, cookie)
	expect(t, r.Code, 200, r.Body.String())
	lateChild := create("tasks", map[string]string{"title": "Created after move", "parent_id": movedRoot})
	if readTask(t, h, lateChild, cookie).SectionID != to {
		t.Fatal("late child inherited old placement")
	}
	for i := 0; i < 10; i++ {
		root := create("tasks", map[string]string{"title": "Parallel root", "project_id": p, "section_id": from})
		var beforeCount int
		if err := db.QueryRow(`SELECT COUNT(*) FROM tasks`).Scan(&beforeCount); err != nil {
			t.Fatal(err)
		}
		gate := make(chan struct{})
		var wg sync.WaitGroup
		wg.Add(2)
		var moved, created *httptest.ResponseRecorder
		go func() {
			defer wg.Done()
			<-gate
			moved = jsonRequest(t, h, "POST", "/api/v1/workspace/tasks/"+root+"/move", map[string]string{"project_id": p, "from_section_id": from, "section_id": to}, cookie)
		}()
		go func() {
			defer wg.Done()
			<-gate
			created = jsonRequest(t, h2, "POST", "/api/v1/workspace/tasks", map[string]string{"title": "Parallel child", "parent_id": root}, cookie)
		}()
		close(gate)
		wg.Wait()
		if moved.Code != 200 && moved.Code != 500 {
			t.Fatalf("unexpected concurrent move: %d %s", moved.Code, moved.Body)
		}
		if created.Code != 201 && created.Code != 500 {
			t.Fatalf("unexpected concurrent child: %d %s", created.Code, created.Body)
		}
		if moved.Code == 500 && created.Code == 500 {
			t.Fatal("neither concurrent operation made progress")
		}
		var afterCount, childCount int
		if err := db.QueryRow(`SELECT COUNT(*) FROM tasks`).Scan(&afterCount); err != nil {
			t.Fatal(err)
		}
		if err := db.QueryRow(`SELECT COUNT(*) FROM task_states WHERE parent_id=?`, root).Scan(&childCount); err != nil {
			t.Fatal(err)
		}
		expectedChildren := 0
		if created.Code == 201 {
			expectedChildren = 1
		}
		if afterCount != beforeCount+expectedChildren || childCount != expectedChildren {
			t.Fatalf("partial child after concurrent operation: tasks %d->%d children %d", beforeCount, afterCount, childCount)
		}
		rootTask := readTask(t, h, root, cookie)
		if created.Code == 201 {
			child := readTask(t, h, responseID(t, created.Body.Bytes()), cookie)
			if child.SectionID != rootTask.SectionID || child.ProjectID != rootTask.ProjectID {
				t.Fatalf("split concurrent group: root=%+v child=%+v", rootTask, child)
			}
		}
		if moved.Code == 200 && rootTask.SectionID != to {
			t.Fatal("successful move not persisted")
		}
		if moved.Code == 500 && rootTask.SectionID != from {
			t.Fatal("failed move partially persisted")
		}
	}
}
