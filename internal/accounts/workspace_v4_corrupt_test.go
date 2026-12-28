package accounts

import (
	"net/http"
	"testing"
)

func TestTaskPatchRejectsForeignCorruptedState(t *testing.T) {
	db := populatedV3(t)
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	// Deliberately corrupt only an isolated fixture to exercise the fail-closed
	// UPSERT result check. This is not a full integrity-check/repair contract.
	for _, q := range []string{`PRAGMA foreign_keys=OFF`, `INSERT INTO task_states(task_id,account_id,completed) VALUES('t','foreign',0)`, `PRAGMA foreign_keys=ON`} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	h := NewHandler(db, true, testSetupToken)
	c := &http.Cookie{Name: sessionCookie, Value: "old-session"}
	r := jsonRequest(t, h, "PATCH", "/api/v1/workspace/tasks/t", map[string]any{"title": "Do not save", "completed": true}, c)
	expect(t, r.Code, 500, r.Body.String())
	var title string
	if err := db.QueryRow(`SELECT title FROM tasks WHERE id='t'`).Scan(&title); err != nil || title != "GNSS Ex2" {
		t.Fatalf("partial patch: %q %v", title, err)
	}
}
