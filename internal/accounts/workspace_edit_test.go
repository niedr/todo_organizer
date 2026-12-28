package accounts

import (
	"net/http"
	"reflect"
	"testing"
)

func TestEditTaskIsolationAndDelete(t *testing.T) {
	db := populatedV4(t)
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	h := NewHandler(db, true, testSetupToken)
	owner := &http.Cookie{Name: sessionCookie, Value: "old-session"}
	const route = "/api/v1/workspace/"
	call := func(who *http.Cookie, method, path string, body any, code int) []byte {
		t.Helper()
		r := jsonRequest(t, h, method, path, body, who)
		expect(t, r.Code, code, r.Body.String())
		return r.Body.Bytes()
	}
	creds := map[string]string{"email": "other@example.test", "password": "correct horse battery"}
	call(owner, "POST", "/api/v1/accounts", creds, 201)
	other := sessionFrom(t, jsonRequest(t, h, "POST", "/session", creds, nil))
	create := func(c *http.Cookie, kind string, body any) string {
		t.Helper()
		return responseID(t, call(c, "POST", route+kind, body, 201))
	}
	project := create(owner, "projects", map[string]string{"name": "Target"})
	section := create(owner, "sections", map[string]string{"name": "Module", "project_id": project})
	foreign := create(other, "labels", map[string]string{"name": "Private"})
	label := create(owner, "labels", map[string]string{"name": "Übung"})
	root := readTask(t, h, "t", owner)
	values := map[string]any{"title": "Updated", "project_id": project, "section_id": section, "priority": 3, "note": "Notiz", "link": "https://example.test", "label_ids": []string{foreign}, "estimate_minutes": 120, "remaining_minutes": 90, "wished_day": nil, "deadline": nil}
	edit := map[string]any{"base": root, "values": values}
	const path = route + "tasks/t"
	call(owner, "PUT", path, edit, 404)
	values["label_ids"] = []string{label}
	call(other, "PUT", path, edit, 404)
	values["link"] = "javascript:alert(1)"
	call(owner, "PUT", path, edit, 400)
	values["link"] = ""
	if _, err := db.Exec(`CREATE TRIGGER stop_label BEFORE INSERT ON task_labels BEGIN SELECT RAISE(ABORT,'rollback'); END`); err != nil {
		t.Fatal(err)
	}
	call(owner, "PUT", path, edit, 500)
	if !reflect.DeepEqual(root, readTask(t, h, "t", owner)) || readTask(t, h, "child", owner).ProjectID != root.ProjectID {
		t.Fatal("partial update")
	}
	if _, err := db.Exec("DROP TRIGGER stop_label"); err != nil {
		t.Fatal(err)
	}
	call(owner, "PUT", path, edit, 204)
	call(owner, "PUT", path, edit, 409)
	updated := readTask(t, h, "t", owner)
	child := readTask(t, h, "child", owner)
	if updated.ProjectID != project || updated.SectionID != section || child.SectionID != section || !child.Completed || updated.Title != "Updated" || updated.RemainingMinutes == nil || *updated.RemainingMinutes != 90 || !reflect.DeepEqual(updated.LabelIDs, []string{label}) {
		t.Fatal(updated, child)
	}
	values["project_id"] = ""
	values["section_id"] = ""
	values["parent_id"] = "t"
	call(owner, "PUT", route+"tasks/child", map[string]any{"base": child, "values": values}, 400)
	remove := map[string]any{"base": updated, "blocks": map[string]int{}}
	call(other, "DELETE", path, remove, 404)
	call(owner, "DELETE", path, remove, 409)
	call(owner, "DELETE", route+"tasks/child", map[string]any{"base": child, "blocks": map[string]int{}}, 204)
	block := create(owner, "blocks", map[string]any{"task_id": "t", "duration_minutes": 30, "start": taskDeadline{"2025-01-01T10:00:00Z", "UTC"}})
	call(owner, "DELETE", path, remove, 409)
	call(owner, "PATCH", route+"blocks/"+block, map[string]any{"version": 1, "confirmed": true}, 200)
	remove["blocks"] = map[string]int{block: 2}
	call(owner, "DELETE", path, remove, 409)
	call(owner, "PATCH", route+"blocks/"+block, map[string]any{"version": 2, "confirmed": false}, 200)
	call(owner, "DELETE", path, remove, 409)
	remove["blocks"] = map[string]int{block: 3}
	call(owner, "DELETE", path, remove, 204)
	call(owner, "GET", path, nil, 404)
	if got := string(call(owner, "GET", route+"blocks", nil, 200)); got != "[]\n" {
		t.Fatal(got)
	}
}
