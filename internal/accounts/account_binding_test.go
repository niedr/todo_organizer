package accounts

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestWorkspaceAndLogoutBindExpectedAccount(t *testing.T) {
	h, db := testServer(t)
	a := jsonRequestWithSetupToken(t, h, "POST", "/setup", map[string]string{"email": "a@example.test", "password": "correct horse battery"}, nil, testSetupToken)
	expect(t, a.Code, 201, a.Body.String())
	aCookie := sessionFrom(t, a)
	aID := responseID(t, a.Body.Bytes())
	r := jsonRequest(t, h, "POST", "/api/v1/accounts", map[string]string{"email": "b@example.test", "password": "correct horse battery"}, aCookie)
	expect(t, r.Code, 201, r.Body.String())
	b := jsonRequest(t, h, "POST", "/session", map[string]string{"email": "b@example.test", "password": "correct horse battery"}, nil)
	expect(t, b.Code, 200, b.Body.String())
	bCookie := sessionFrom(t, b)
	bID := responseID(t, b.Body.Bytes())
	if b.Header().Get(accountHeader) != bID {
		t.Fatal("login response account header does not match account body")
	}
	raw := func(method, path, expected string, c *http.Cookie, body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if expected != "" {
			req.Header.Set(accountHeader, expected)
		}
		if c != nil {
			req.AddCookie(c)
		}
		out := httptest.NewRecorder()
		h.ServeHTTP(out, req)
		return out
	}
	for _, kind := range []string{"projects", "sections", "tasks", "labels"} {
		out := raw("GET", "/api/v1/workspace/"+kind, "", aCookie, "")
		expect(t, out.Code, 400, out.Body.String())
		out = raw("GET", "/api/v1/workspace/"+kind, aID, bCookie, "")
		expect(t, out.Code, 409, out.Body.String())
		out = raw("GET", "/api/v1/workspace/"+kind, bID, bCookie, "")
		expect(t, out.Code, 200, out.Body.String())
	}
	out := raw("POST", "/api/v1/workspace/tasks", aID, bCookie, `{"title":"alter Entwurf"}`)
	expect(t, out.Code, 409, out.Body.String())
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM tasks`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("task written: %d %v", count, err)
	}
	out = raw("DELETE", "/session", "", bCookie, "")
	expect(t, out.Code, 400, out.Body.String())
	out = raw("DELETE", "/session", aID, bCookie, "")
	expect(t, out.Code, 409, out.Body.String())
	if out.Header().Get("Set-Cookie") != "" {
		t.Fatal("conflict modified cookie")
	}
	out = raw("GET", "/api/v1/me", "", bCookie, "")
	expect(t, out.Code, 200, out.Body.String())
	var identity struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(out.Body.Bytes(), &identity); err != nil || identity.ID != bID {
		t.Fatalf("B session lost: %+v %v", identity, err)
	}
	out = raw("DELETE", "/session", aID, aCookie, "")
	expect(t, out.Code, 204, out.Body.String())
	if out.Header().Get("Set-Cookie") != "" {
		t.Fatal("logout modified shared cookie")
	}
	out = raw("DELETE", "/session", aID, aCookie, "")
	expect(t, out.Code, 204, out.Body.String())
	if out.Header().Get("Set-Cookie") != "" {
		t.Fatal("retry modified shared cookie")
	}
	out = raw("GET", "/api/v1/me", "", aCookie, "")
	expect(t, out.Code, 401, out.Body.String())
	if out.Header().Get("Set-Cookie") != "" {
		t.Fatal("late 401 modified shared cookie")
	}
	// No /me call between expiration and logout: an expired B token is not an active B session.
	if _, err := db.Exec(`UPDATE sessions SET expires_at=? WHERE token_hash=?`, time.Now().Add(-time.Minute).Unix(), hashToken(bCookie.Value)); err != nil {
		t.Fatal(err)
	}
	out = raw("DELETE", "/session", aID, bCookie, "")
	expect(t, out.Code, 204, out.Body.String())
	if out.Header().Get("Set-Cookie") != "" {
		t.Fatal("expired-token logout modified shared cookie")
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM sessions WHERE token_hash=?`, hashToken(bCookie.Value)).Scan(&count); err != nil || count != 0 {
		t.Fatalf("expired session remains: %d %v", count, err)
	}
}
func TestSessionDatabaseErrorsAreNotAuthenticationFailures(t *testing.T) {
	h, db := testServer(t)
	r := jsonRequestWithSetupToken(t, h, "POST", "/setup", map[string]string{"email": "a@example.test", "password": "correct horse battery"}, nil, testSetupToken)
	expect(t, r.Code, 201, r.Body.String())
	cookie := sessionFrom(t, r)
	id := responseID(t, r.Body.Bytes())
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	req.AddCookie(cookie)
	out := httptest.NewRecorder()
	h.ServeHTTP(out, req)
	expect(t, out.Code, 500, out.Body.String())
	if out.Header().Get("Set-Cookie") != "" {
		t.Fatal("database error modified cookie")
	}
	req = httptest.NewRequest(http.MethodDelete, "/session", nil)
	req.AddCookie(cookie)
	req.Header.Set(accountHeader, id)
	out = httptest.NewRecorder()
	h.ServeHTTP(out, req)
	expect(t, out.Code, 500, out.Body.String())
	if out.Header().Get("Set-Cookie") != "" {
		t.Fatal("logout error modified cookie")
	}
}
