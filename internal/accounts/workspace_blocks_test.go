package accounts

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestWorkBlockLifecycle(t *testing.T) {
	db := populatedV4(t)
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	h := NewHandler(db, true, testSetupToken)
	owner := &http.Cookie{Name: sessionCookie, Value: "old-session"}
	const route = "/api/v1/workspace/blocks"
	call := func(c *http.Cookie, method, path string, body any, code int) []byte {
		t.Helper()
		r := jsonRequest(t, h, method, path, body, c)
		expect(t, r.Code, code, r.Body.String())
		return r.Body.Bytes()
	}
	start := taskDeadline{"2090-10-29T10:00:00Z", "UTC"}
	input := map[string]any{"task_id": "t", "start": start, "duration_minutes": 120}
	parse := func(raw []byte) workBlock {
		t.Helper()
		var b workBlock
		if err := json.Unmarshal(raw, &b); err != nil {
			t.Fatal(err)
		}
		return b
	}
	first := parse(call(owner, "POST", route, input, 201))
	second := parse(call(owner, "POST", route, input, 201))
	if first.ID == second.ID || first.Version != 1 || first.TaskID != "t" {
		t.Fatal(first, second)
	}
	otherCred := map[string]string{"email": "other@example.test", "password": "correct horse battery"}
	call(owner, "POST", "/api/v1/accounts", otherCred, 201)
	other := sessionFrom(t, jsonRequest(t, h, "POST", "/session", otherCred, nil))
	call(other, "POST", route, input, 404)
	path := route + "/" + first.ID
	update := map[string]any{"version": 1, "start": taskDeadline{"2090-10-29T14:00:00Z", "UTC"}}
	call(other, "PATCH", path, update, 404)
	if string(call(other, "GET", route, nil, 200)) != "[]\n" {
		t.Fatal("foreign block visible")
	}
	moved := parse(call(owner, "PATCH", path, update, 200))
	if moved.ID != first.ID || moved.Start-first.Start != 4*3600 || moved.Minutes != 120 || moved.Version != 2 {
		t.Fatal(moved)
	}
	call(owner, "PATCH", path, update, 409)
	call(owner, "PATCH", path, map[string]any{"version": 2, "cancel": true, "start": start}, 400)
	cancelled := parse(call(owner, "PATCH", path, map[string]any{"version": 2, "cancel": true}, 200))
	if !cancelled.Cancelled || cancelled.Start != moved.Start || cancelled.Version != 3 {
		t.Fatal(cancelled)
	}
	input["start"] = taskDeadline{"2026-03-29T02:30:00+01:00", "Europe/Berlin"}
	call(owner, "POST", route, input, 400)
	input["start"] = start
	input["duration_minutes"] = 0
	call(owner, "POST", route, input, 400)
	input["duration_minutes"] = 120
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	var list []workBlock
	if err := json.Unmarshal(call(owner, "GET", route, nil, 200), &list); err != nil || len(list) != 2 || list[0] != second || list[1] != cancelled {
		t.Fatal(list, err)
	}
	call(owner, "PATCH", "/api/v1/workspace/tasks/t", map[string]any{"completed": true}, 204)
	call(owner, "POST", route, input, 404)
	call(owner, "PATCH", "/api/v1/workspace/tasks/t", map[string]any{"completed": false}, 204)
	if err := json.Unmarshal(call(owner, "GET", route, nil, 200), &list); err != nil || !list[0].Cancelled || list[0].Version != 2 || list[1] != cancelled {
		t.Fatal(list, err)
	}
	// A-18: confirm separately, protect history and undo after task completion.
	input["start"] = taskDeadline{"2000-01-01T10:00:00Z", "UTC"}
	past := parse(call(owner, "POST", route, input, 201))
	input["start"] = start
	third := parse(call(owner, "POST", route, input, 201))
	path = route + "/" + third.ID
	confirm := map[string]any{"version": 1, "confirmed": true}
	call(other, "PATCH", path, confirm, 404)
	call(owner, "PATCH", path, map[string]any{"version": 1, "confirmed": true, "cancel": true}, 400)
	before := call(owner, "GET", "/api/v1/workspace/tasks/t", nil, 200)
	saved := parse(call(owner, "PATCH", path, confirm, 200))
	if saved.ConfirmedAt == nil || saved.Version != 2 || string(before) != string(call(owner, "GET", "/api/v1/workspace/tasks/t", nil, 200)) {
		t.Fatal(saved)
	}
	call(owner, "PATCH", path, confirm, 409)
	call(owner, "PATCH", path, map[string]any{"version": 2, "cancel": true}, 409)
	call(owner, "PATCH", "/api/v1/workspace/tasks/t", map[string]any{"completed": true}, 204)
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	undone := parse(call(owner, "PATCH", path, map[string]any{"version": 2, "confirmed": false}, 200))
	if undone.ConfirmedAt != nil || undone.Version != 3 || !undone.Cancelled {
		t.Fatal(undone)
	}
	oldPath := route + "/" + past.ID
	for i, confirmed := range []bool{true, false, true} {
		result := parse(call(owner, "PATCH", oldPath, map[string]any{"version": i + 1, "confirmed": confirmed}, 200))
		if (result.ConfirmedAt != nil) != confirmed || result.Cancelled {
			t.Fatal(result)
		}
	}
	call(owner, "PATCH", route+"/"+first.ID, map[string]any{"version": 3, "confirmed": true}, 409)

}

func TestExistingReservationUpgrade(t *testing.T) {
	db := populatedV4(t)
	if _, err := db.Exec(blocksDDL + `; INSERT INTO schema_migrations VALUES(6,1);
 INSERT INTO work_blocks VALUES('b','a','t',100,120,'UTC',5,0)`); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := Migrate(db); err != nil {
			t.Fatal(err)
		}
		var b workBlock
		if err := b.scan(db.QueryRow("SELECT " + blockFields + " FROM work_blocks")); err != nil || b.ConfirmedAt != nil || b.Version != 5 || b.Minutes != 120 || b.Start != 100 {
			t.Fatal(b, err)
		}
	}
}
