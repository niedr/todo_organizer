package accounts

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestDirectRegistration(t *testing.T) {
	h, _ := testServer(t)
	const path = "/api/v1/register"
	input := credentials{Email: " Family@Example.test ", Password: "äÖü#1*"}
	r := jsonRequest(t, h, "POST", path, input, nil)
	expect(t, r.Code, 403, r.Body.String())
	owner := jsonRequestWithSetupToken(t, h, "POST", "/setup", credentials{"owner@example.test", "only for the operator"}, nil, testSetupToken)
	expect(t, owner.Code, 201, owner.Body.String())
	operator := sessionFrom(t, owner)
	r = jsonRequest(t, h, "GET", path, nil, nil)
	expect(t, r.Code, 405, r.Body.String())
	for _, bad := range []any{
		credentials{"not-an-email", input.Password},
		credentials{input.Email, "short"},
		credentials{input.Email, strings.Repeat("界", 5)},
		credentials{input.Email, "abcdef🙂"},
		credentials{input.Email, strings.Repeat("ü", 37)},
		map[string]string{"email": input.Email, "password": input.Password, "role": "operator"},
	} {
		r = jsonRequest(t, h, "POST", path, bad, nil)
		expect(t, r.Code, 400, r.Body.String())
	}
	r = jsonRequest(t, h, "POST", path, input, nil)
	expect(t, r.Code, 201, r.Body.String())
	var created account
	if err := json.Unmarshal(r.Body.Bytes(), &created); err != nil || created.Email != "family@example.test" || created.Role != "user" || created.ID == "" {
		t.Fatal("registration did not create an ordinary local user")
	}
	if len(r.Result().Cookies()) != 0 || strings.Contains(r.Body.String(), "password") || strings.Contains(r.Body.String(), input.Password) {
		t.Fatal("registration returned a session or password material")
	}
	for _, email := range []string{"family@example.test", "OWNER@EXAMPLE.TEST"} {
		r = jsonRequest(t, h, "POST", path, credentials{email, "replacement password"}, operator)
		expect(t, r.Code, 409, r.Body.String())
	}
	r = jsonRequest(t, h, "POST", "/session", input, nil)
	expect(t, r.Code, 200, r.Body.String())
	member := sessionFrom(t, r)
	r = jsonRequest(t, h, "POST", "/api/v1/accounts", input, member)
	expect(t, r.Code, 403, r.Body.String())
	for _, c := range []*http.Cookie{operator, member} {
		r = jsonRequest(t, h, "GET", "/api/v1/me", nil, c)
		expect(t, r.Code, 200, r.Body.String())
		if (responseID(t, r.Body.Bytes()) == created.ID) != (c == member) {
			t.Fatal("session bound to wrong account")
		}
	}
	r = jsonRequest(t, h, "POST", "/api/v1/workspace/tasks", map[string]string{"title": "private task"}, member)
	expect(t, r.Code, 201, r.Body.String())
	r = jsonRequest(t, h, "GET", "/api/v1/workspace/tasks", nil, operator)
	expect(t, r.Code, 200, r.Body.String())
	if strings.Contains(r.Body.String(), "private task") {
		t.Fatal("operator saw member task")
	}
}

func TestPasswordCharacters(t *testing.T) {
	for _, valid := range []string{"abc123", "äöü#*9", "你好世界再见", strings.Repeat("a\u0308", 6)} {
		if err := validateNewPassword(valid); err != nil {
			t.Errorf("six characters rejected: %v", err)
		}
	}
	for _, short := range []string{"12345", strings.Repeat("a\u0308", 5), strings.Repeat("界", 5)} {
		if err := validateNewPassword(short); err == nil || err.Error() != "password too short" {
			t.Errorf("five characters: %v", err)
		}
	}
	for _, emoji := range []string{"🙂", "🇩🇪", "👍🏽", "1️⃣", "❤️", "👨‍👩‍👧‍👦", "☀️"} {
		if err := validateNewPassword("abcdef" + emoji); err == nil || err.Error() != "emoji not supported" {
			t.Errorf("emoji %s: %v", emoji, err)
		}
	}
}

func TestOldPasswordStillWorks(t *testing.T) {
	h, db := testServer(t)
	previous := credentials{"existing@example.test", strings.Repeat("😀", 3)}
	hash, err := bcrypt.GenerateFromPassword([]byte(previous.Password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("INSERT INTO accounts(id,email,password_hash,role,created_at) VALUES('existing',?,?,'user',1)", previous.Email, string(hash)); err != nil {
		t.Fatal(err)
	}
	r := jsonRequest(t, h, "POST", "/session", previous, nil)
	expect(t, r.Code, 200, r.Body.String())
}
