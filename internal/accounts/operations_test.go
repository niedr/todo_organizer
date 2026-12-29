package accounts

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestLocalOperator(t *testing.T) {
	_, db := testServer(t)
	h := NewHandler(db, false, "")
	ctx := context.Background()
	email, password := "owner@example.test", strings.Repeat("a", 6)
	if SetupLocalOperator(ctx, db, email, password[:5]) == nil {
		t.Fatal("accepted a short password")
	}
	input := credentials{Email: email, Password: password}
	resp := jsonRequest(t, h, "POST", "/setup", input, nil)
	expect(t, resp.Code, 403, resp.Body.String())
	if err := SetupLocalOperator(ctx, db, email+"\n", password); err != nil {
		t.Fatal(err)
	}
	if err := SetupLocalOperator(ctx, db, "other@example.test", password); !errors.Is(err, errSetupComplete) {
		t.Fatalf("repeated setup: %v", err)
	}
	var sessions int
	if err := db.QueryRow("SELECT COUNT(*) FROM sessions").Scan(&sessions); err != nil || sessions != 0 {
		t.Fatalf("sessions after local setup: %d, error %v", sessions, err)
	}
	resp = jsonRequest(t, h, "POST", "/session", input, nil)
	expect(t, resp.Code, 200, resp.Body.String())
}

func TestHealthRequiresDatabase(t *testing.T) {
	h, db := testServer(t)
	check := func(status int) {
		t.Helper()
		resp := jsonRequest(t, h, "GET", "/healthz", nil, nil)
		if resp.Code != status || resp.Body.Len() != 0 || len(resp.Result().Cookies()) != 0 {
			t.Fatalf("unexpected health response: %d, %d bytes", resp.Code, resp.Body.Len())
		}
	}
	check(204)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	check(503)
}
