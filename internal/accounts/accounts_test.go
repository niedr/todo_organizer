package accounts

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

const testSetupToken = "test-only-bootstrap-token-0123456789"

func openTestDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	dsn, err := SQLiteDSN(path)
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func testServer(t *testing.T) (http.Handler, *sql.DB) {
	t.Helper()
	db := openTestDB(t, filepath.Join(t.TempDir(), "test.sqlite"))
	if err := Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return NewHandler(db, true, testSetupToken), db
}

func TestSQLiteDSNAppliesConnectionPragmas(t *testing.T) {
	db := openTestDB(t, filepath.Join(t.TempDir(), "pragmas ? #.sqlite"))
	if err := Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	// Force database/sql to open a new physical connection for every query.
	db.SetMaxIdleConns(0)
	for i := 0; i < 3; i++ {
		var foreignKeys, busyTimeout int
		if err := db.QueryRow("PRAGMA foreign_keys").Scan(&foreignKeys); err != nil {
			t.Fatalf("foreign_keys query %d: %v", i, err)
		}
		if err := db.QueryRow("PRAGMA busy_timeout").Scan(&busyTimeout); err != nil {
			t.Fatalf("busy_timeout query %d: %v", i, err)
		}
		if foreignKeys != 1 || busyTimeout != 5000 {
			t.Fatalf("connection pragmas = foreign_keys:%d busy_timeout:%d; want 1 and 5000", foreignKeys, busyTimeout)
		}
	}
}

func jsonRequest(t *testing.T, handler http.Handler, method, path string, body any, cookie *http.Cookie) *httptest.ResponseRecorder {
	return jsonRequestWithSetupToken(t, handler, method, path, body, cookie, "")
}

func jsonRequestWithSetupToken(t *testing.T, handler http.Handler, method, path string, body any, cookie *http.Cookie, setupToken string) *httptest.ResponseRecorder {
	t.Helper()
	var payload []byte
	if body != nil {
		var err error
		payload, err = json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(payload))
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if setupToken != "" {
		req.Header.Set("X-Setup-Token", setupToken)
	}
	if cookie != nil {
		req.AddCookie(cookie)
		if strings.HasPrefix(path, "/api/v1/workspace/") || (path == "/session" && method == http.MethodDelete) {
			identityRequest := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
			identityRequest.AddCookie(cookie)
			identityResponse := httptest.NewRecorder()
			handler.ServeHTTP(identityResponse, identityRequest)
			if identityResponse.Code == http.StatusOK {
				var identity struct {
					ID string `json:"id"`
				}
				if err := json.Unmarshal(identityResponse.Body.Bytes(), &identity); err != nil {
					t.Fatal(err)
				}
				req.Header.Set(accountHeader, identity.ID)
			}
		}
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, req)
	return response
}

func sessionFrom(t *testing.T, response *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == sessionCookie {
			return cookie
		}
	}
	t.Fatal("session cookie not set")
	return nil
}

func TestSetupRequiresValidBootstrapToken(t *testing.T) {
	handler, db := testServer(t)
	credentials := map[string]string{"email": "owner@example.test", "password": "correct horse battery"}
	unconfiguredHandler := NewHandler(db, true, "")
	weakTokenHandler := NewHandler(db, true, "too-short")
	cases := []struct {
		name         string
		handler      http.Handler
		requestToken string
	}{
		{name: "missing token", handler: handler},
		{name: "invalid token of expected length", handler: handler, requestToken: strings.Repeat("x", len(testSetupToken))},
		{name: "short request token", handler: handler, requestToken: "short"},
		{name: "server token is not configured", handler: unconfiguredHandler, requestToken: testSetupToken},
		{name: "server token is too short", handler: weakTokenHandler, requestToken: "too-short"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			response := jsonRequestWithSetupToken(t, tc.handler, http.MethodPost, "/setup", credentials, nil, tc.requestToken)
			if response.Code != http.StatusForbidden {
				t.Fatalf("unauthorized setup status = %d, want 403; body=%s", response.Code, response.Body)
			}
		})
	}

	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM accounts").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("unauthorized setup created %d accounts", count)
	}
}

func TestSetupCreatesOperatorOnlyOnceConcurrently(t *testing.T) {
	handler, db := testServer(t)
	const requestCount = 8
	start := make(chan struct{})
	statuses := make(chan int, requestCount)
	var wg sync.WaitGroup
	for i := 0; i < requestCount; i++ {
		email := fmt.Sprintf("owner-%d@example.test", i)
		wg.Add(1)
		go func(email string) {
			defer wg.Done()
			<-start
			response := jsonRequestWithSetupToken(t, handler, http.MethodPost, "/setup", map[string]string{
				"email": email, "password": "correct horse battery",
			}, nil, testSetupToken)
			statuses <- response.Code
		}(email)
	}
	close(start)
	wg.Wait()
	close(statuses)

	successes, conflicts := 0, 0
	for status := range statuses {
		switch status {
		case http.StatusCreated:
			successes++
		case http.StatusConflict:
			conflicts++
		default:
			t.Errorf("concurrent setup status = %d, want 201 or 409", status)
		}
	}
	if successes != 1 || conflicts != requestCount-1 {
		t.Fatalf("concurrent setup results: successes=%d conflicts=%d, want 1 and %d", successes, conflicts, requestCount-1)
	}
	var operatorCount, accountCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM accounts WHERE role='operator'").Scan(&operatorCount); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM accounts").Scan(&accountCount); err != nil {
		t.Fatal(err)
	}
	if operatorCount != 1 || accountCount != 1 {
		t.Fatalf("concurrent setup created operator=%d accounts=%d, want 1 and 1", operatorCount, accountCount)
	}
}

func TestDatabaseEnforcesSingleOperatorSlot(t *testing.T) {
	_, db := testServer(t)
	if _, err := db.Exec(`INSERT INTO accounts
		(id, email, password_hash, role, created_at, operator_slot)
		VALUES ('operator-a', 'a@example.test', 'test-hash', 'operator', 1, 1)`); err != nil {
		t.Fatalf("insert first operator: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO accounts
		(id, email, password_hash, role, created_at, operator_slot)
		VALUES ('operator-b', 'b@example.test', 'test-hash', 'operator', 1, 1)`); err == nil {
		t.Fatal("database accepted a second operator slot")
	} else if !isUniqueConstraint(err) || !strings.Contains(strings.ToLower(err.Error()), "operator_slot") {
		t.Fatalf("second operator failed for an unexpected reason: %v", err)
	}
}

func TestMigrateRejectsUnsupportedOperatorSchemas(t *testing.T) {
	cases := []struct {
		name               string
		operatorSlotColumn string
		wantError          string
	}{
		{name: "missing operator_slot", wantError: "accounts.operator_slot is missing"},
		{name: "operator_slot is not unique", operatorSlotColumn: ", operator_slot INTEGER", wantError: "operator_slot must have a unique constraint"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db := openTestDB(t, filepath.Join(t.TempDir(), "legacy.sqlite"))
			statement := `CREATE TABLE accounts (
				id TEXT PRIMARY KEY,
				email TEXT NOT NULL UNIQUE COLLATE NOCASE,
				password_hash TEXT NOT NULL,
				role TEXT NOT NULL CHECK (role IN ('operator', 'user')),
				created_at INTEGER NOT NULL` + tc.operatorSlotColumn + `)`
			if _, err := db.Exec(statement); err != nil {
				t.Fatal(err)
			}
			if err := Migrate(db); err == nil || !strings.Contains(err.Error(), tc.wantError) {
				t.Fatalf("Migrate error = %v, want message containing %q", err, tc.wantError)
			}
			var migrationTableCount int
			if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='schema_migrations'").Scan(&migrationTableCount); err != nil {
				t.Fatal(err)
			}
			if migrationTableCount != 0 {
				t.Fatal("unsupported schema migration was partially committed")
			}
		})
	}
}

func TestMigrateRejectsPartialOperatorIndex(t *testing.T) {
	db := openTestDB(t, filepath.Join(t.TempDir(), "partial.sqlite"))
	for _, statement := range []string{
		`CREATE TABLE accounts (id TEXT PRIMARY KEY, email TEXT NOT NULL UNIQUE, password_hash TEXT NOT NULL, role TEXT NOT NULL, created_at INTEGER NOT NULL, operator_slot INTEGER)`,
		`CREATE UNIQUE INDEX operator_partial ON accounts(operator_slot) WHERE role = 'user'`,
	} {
		if _, err := db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	if err := Migrate(db); err == nil || !strings.Contains(err.Error(), "operator_slot must have a unique constraint") {
		t.Fatalf("partial index: got %v, want rejection", err)
	}
}

func TestSetupLoginAndSessionProtection(t *testing.T) {
	handler, db := testServer(t)
	credentials := map[string]string{"email": " Owner@Example.test ", "password": "correct horse battery"}

	unauthorized := jsonRequest(t, handler, http.MethodGet, "/api/v1/me", nil, nil)
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated /me status = %d, want 401", unauthorized.Code)
	}

	setup := jsonRequestWithSetupToken(t, handler, http.MethodPost, "/setup", credentials, nil, testSetupToken)
	if setup.Code != http.StatusCreated {
		t.Fatalf("setup status = %d, body=%s", setup.Code, setup.Body)
	}
	cookie := sessionFrom(t, setup)
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteStrictMode {
		t.Fatalf("unsafe session cookie attributes: %+v", cookie)
	}
	if strings.Contains(setup.Body.String(), "password") || strings.Contains(setup.Body.String(), "password_hash") {
		t.Fatalf("setup response disclosed password data: %s", setup.Body)
	}
	var storedPassword, storedToken string
	if err := db.QueryRow("SELECT password_hash FROM accounts WHERE email='owner@example.test'").Scan(&storedPassword); err != nil {
		t.Fatal(err)
	}
	if storedPassword == credentials["password"] || !strings.HasPrefix(storedPassword, "$2") {
		t.Fatalf("password was not stored as a bcrypt hash: %q", storedPassword)
	}
	if err := db.QueryRow("SELECT token_hash FROM sessions").Scan(&storedToken); err != nil {
		t.Fatal(err)
	}
	if storedToken == cookie.Value {
		t.Fatal("raw session token was stored in the database")
	}
	if storedToken != hashToken(cookie.Value) {
		t.Fatal("database did not store the SHA-256 hash of the session token")
	}

	me := jsonRequest(t, handler, http.MethodGet, "/api/v1/me", nil, cookie)
	if me.Code != http.StatusOK || !strings.Contains(me.Body.String(), `"email":"owner@example.test"`) || !strings.Contains(me.Body.String(), `"role":"operator"`) {
		t.Fatalf("authenticated /me = %d %s", me.Code, me.Body)
	}

	secondSetup := jsonRequestWithSetupToken(t, handler, http.MethodPost, "/setup", map[string]string{
		"email": "attacker@example.test", "password": "another secure pass",
	}, nil, testSetupToken)
	if secondSetup.Code != http.StatusConflict {
		t.Fatalf("second setup status = %d, want 409", secondSetup.Code)
	}

	badPassword := jsonRequest(t, handler, http.MethodPost, "/session", map[string]string{
		"email": "owner@example.test", "password": "incorrect password",
	}, nil)
	if badPassword.Code != http.StatusUnauthorized {
		t.Fatalf("bad password status = %d, want 401", badPassword.Code)
	}
	unknownUser := jsonRequest(t, handler, http.MethodPost, "/session", map[string]string{
		"email": "missing@example.test", "password": credentials["password"],
	}, nil)
	if unknownUser.Code != badPassword.Code || unknownUser.Body.String() != badPassword.Body.String() {
		t.Fatalf("unknown account response differs from wrong password: %d %s vs %d %s", unknownUser.Code, unknownUser.Body, badPassword.Code, badPassword.Body)
	}

	login := jsonRequest(t, handler, http.MethodPost, "/session", map[string]string{
		"email": "OWNER@example.test", "password": "correct horse battery",
	}, nil)
	if login.Code != http.StatusOK {
		t.Fatalf("valid login status = %d, body=%s", login.Code, login.Body)
	}
	logout := jsonRequest(t, handler, http.MethodDelete, "/session", nil, sessionFrom(t, login))
	if logout.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d, want 204", logout.Code)
	}
	loggedOut := jsonRequest(t, handler, http.MethodGet, "/api/v1/me", nil, sessionFrom(t, login))
	if loggedOut.Code != http.StatusUnauthorized {
		t.Fatalf("revoked session status = %d, want 401", loggedOut.Code)
	}
}

func TestSetupSessionFailureCanRecoverWithLogin(t *testing.T) {
	handler, db := testServer(t)
	if _, err := db.Exec(`CREATE TRIGGER prevent_session_creation
		BEFORE INSERT ON sessions
		BEGIN SELECT RAISE(ABORT, 'simulated session creation failure'); END`); err != nil {
		t.Fatal(err)
	}
	credentials := map[string]string{"email": "operator@example.test", "password": "operator secret pass"}
	setup := jsonRequestWithSetupToken(t, handler, http.MethodPost, "/setup", credentials, nil, testSetupToken)
	if setup.Code != http.StatusInternalServerError {
		t.Fatalf("setup with session failure = %d, want 500", setup.Code)
	}
	if setup.Header().Get("Set-Cookie") != "" {
		t.Fatalf("failed session creation set a cookie: %s", setup.Header().Get("Set-Cookie"))
	}
	if _, err := db.Exec("DROP TRIGGER prevent_session_creation"); err != nil {
		t.Fatal(err)
	}
	login := jsonRequest(t, handler, http.MethodPost, "/session", credentials, nil)
	if login.Code != http.StatusOK {
		t.Fatalf("recovery login = %d %s, want 200", login.Code, login.Body)
	}
}

func TestLoginRejectsPasswordsOverBcryptLimit(t *testing.T) {
	handler, _ := testServer(t)
	password72Bytes := strings.Repeat("p", passwordMax)
	setup := jsonRequestWithSetupToken(t, handler, http.MethodPost, "/setup", map[string]string{
		"email": "operator@example.test", "password": password72Bytes,
	}, nil, testSetupToken)
	if setup.Code != http.StatusCreated {
		t.Fatalf("setup with 72-byte password = %d %s", setup.Code, setup.Body)
	}

	valid := jsonRequest(t, handler, http.MethodPost, "/session", map[string]string{
		"email": "operator@example.test", "password": password72Bytes,
	}, nil)
	if valid.Code != http.StatusOK {
		t.Fatalf("login with 72-byte password = %d %s, want 200", valid.Code, valid.Body)
	}
	overlong := jsonRequest(t, handler, http.MethodPost, "/session", map[string]string{
		"email": "operator@example.test", "password": password72Bytes + "x",
	}, nil)
	if overlong.Code != http.StatusUnauthorized || !strings.Contains(overlong.Body.String(), "invalid email or password") {
		t.Fatalf("login with 73-byte password = %d %s, want generic 401", overlong.Code, overlong.Body)
	}
}

func TestExpiredSessionIsRejectedWithoutClearingNewerCookie(t *testing.T) {
	handler, db := testServer(t)
	setup := jsonRequestWithSetupToken(t, handler, http.MethodPost, "/setup", map[string]string{
		"email": "operator@example.test", "password": "operator secret pass",
	}, nil, testSetupToken)
	if setup.Code != http.StatusCreated {
		t.Fatalf("setup = %d %s", setup.Code, setup.Body)
	}
	cookie := sessionFrom(t, setup)
	if _, err := db.Exec("UPDATE sessions SET expires_at = ? WHERE token_hash = ?", time.Now().Add(-time.Minute).Unix(), hashToken(cookie.Value)); err != nil {
		t.Fatal(err)
	}

	response := jsonRequest(t, handler, http.MethodGet, "/api/v1/me", nil, cookie)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("expired session status = %d, want 401", response.Code)
	}
	if response.Header().Get("Set-Cookie") != "" {
		t.Fatal("late expired-session response must not clear a newer cookie")
	}
	var sessionCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM sessions WHERE token_hash = ?", hashToken(cookie.Value)).Scan(&sessionCount); err != nil {
		t.Fatal(err)
	}
	if sessionCount != 0 {
		t.Fatalf("expired session remains stored: count=%d", sessionCount)
	}
}

func TestLogoutReportsDatabaseRevocationFailure(t *testing.T) {
	handler, db := testServer(t)
	setup := jsonRequestWithSetupToken(t, handler, http.MethodPost, "/setup", map[string]string{
		"email": "operator@example.test", "password": "operator secret pass",
	}, nil, testSetupToken)
	if setup.Code != http.StatusCreated {
		t.Fatalf("setup = %d %s", setup.Code, setup.Body)
	}
	cookie := sessionFrom(t, setup)

	_, err := db.Exec(`CREATE TRIGGER prevent_session_revocation
		BEFORE DELETE ON sessions
		BEGIN SELECT RAISE(ABORT, 'simulated revocation failure'); END`)
	if err != nil {
		t.Fatalf("create failure trigger: %v", err)
	}

	failedLogout := jsonRequest(t, handler, http.MethodDelete, "/session", nil, cookie)
	if failedLogout.Code != http.StatusInternalServerError {
		t.Fatalf("failed logout status = %d, want 500; body=%s", failedLogout.Code, failedLogout.Body)
	}
	if strings.Contains(failedLogout.Body.String(), "simulated revocation failure") {
		t.Fatalf("logout disclosed database error: %s", failedLogout.Body)
	}
	if failedLogout.Header().Get("Set-Cookie") != "" {
		t.Fatalf("failed logout cleared the cookie despite failed revocation: %s", failedLogout.Header().Get("Set-Cookie"))
	}

	stillAuthenticated := jsonRequest(t, handler, http.MethodGet, "/api/v1/me", nil, cookie)
	if stillAuthenticated.Code != http.StatusOK {
		t.Fatalf("session after failed revocation = %d, want 200", stillAuthenticated.Code)
	}
	if _, err := db.Exec("DROP TRIGGER prevent_session_revocation"); err != nil {
		t.Fatalf("drop failure trigger: %v", err)
	}

	retriedLogout := jsonRequest(t, handler, http.MethodDelete, "/session", nil, cookie)
	if retriedLogout.Code != http.StatusNoContent {
		t.Fatalf("retry logout status = %d, want 204; body=%s", retriedLogout.Code, retriedLogout.Body)
	}
	afterLogout := jsonRequest(t, handler, http.MethodGet, "/api/v1/me", nil, cookie)
	if afterLogout.Code != http.StatusUnauthorized {
		t.Fatalf("successfully revoked session status = %d, want 401", afterLogout.Code)
	}
}

func TestOperatorCreatesSeparateAccounts(t *testing.T) {
	handler, db := testServer(t)
	setup := jsonRequestWithSetupToken(t, handler, http.MethodPost, "/setup", map[string]string{
		"email": "operator@example.test", "password": "operator secret pass",
	}, nil, testSetupToken)
	if setup.Code != http.StatusCreated {
		t.Fatalf("setup = %d %s", setup.Code, setup.Body)
	}
	operatorCookie := sessionFrom(t, setup)

	create := jsonRequest(t, handler, http.MethodPost, "/api/v1/accounts", map[string]string{
		"email": "person@example.test", "password": "personal secret pass",
	}, operatorCookie)
	if create.Code != http.StatusCreated {
		t.Fatalf("create account = %d %s", create.Code, create.Body)
	}

	personLogin := jsonRequest(t, handler, http.MethodPost, "/session", map[string]string{
		"email": "person@example.test", "password": "personal secret pass",
	}, nil)
	if personLogin.Code != http.StatusOK {
		t.Fatalf("person login = %d %s", personLogin.Code, personLogin.Body)
	}
	personCookie := sessionFrom(t, personLogin)
	personMe := jsonRequest(t, handler, http.MethodGet, "/api/v1/me", nil, personCookie)
	operatorMe := jsonRequest(t, handler, http.MethodGet, "/api/v1/me", nil, operatorCookie)
	if personMe.Code != http.StatusOK || operatorMe.Code != http.StatusOK || personMe.Body.String() == operatorMe.Body.String() {
		t.Fatalf("sessions did not resolve to separate accounts: person=%s operator=%s", personMe.Body, operatorMe.Body)
	}
	if personCookie.Value == operatorCookie.Value {
		t.Fatal("accounts received identical session tokens")
	}

	denied := jsonRequest(t, handler, http.MethodPost, "/api/v1/accounts", map[string]string{
		"email": "third@example.test", "password": "third secret password",
	}, sessionFrom(t, personLogin))
	if denied.Code != http.StatusForbidden {
		t.Fatalf("non-operator account creation status = %d, want 403", denied.Code)
	}

	var operatorCount, userCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM accounts WHERE role='operator'").Scan(&operatorCount); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM accounts WHERE role='user'").Scan(&userCount); err != nil {
		t.Fatal(err)
	}
	if operatorCount != 1 || userCount != 1 {
		t.Fatalf("stored account roles: operator=%d user=%d", operatorCount, userCount)
	}
}

func TestMigrationIsIdempotent(t *testing.T) {
	_, db := testServer(t)
	if err := Migrate(db); err != nil {
		t.Fatalf("second migration: %v", err)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version=1").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("migration version 1 recorded %d times, want once", count)
	}
}

func TestSetupRejectsOversizedJSON(t *testing.T) {
	handler, db := testServer(t)
	response := jsonRequestWithSetupToken(t, handler, http.MethodPost, "/setup", map[string]string{
		"email": "operator@example.test", "password": strings.Repeat("x", 17*1024),
	}, nil, testSetupToken)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("oversized JSON status = %d, want 400", response.Code)
	}
	var accountCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM accounts").Scan(&accountCount); err != nil {
		t.Fatal(err)
	}
	if accountCount != 0 {
		t.Fatalf("oversized request created %d accounts", accountCount)
	}
}

func TestInvalidSetupInputDoesNotCreateAccount(t *testing.T) {
	handler, db := testServer(t)
	response := jsonRequestWithSetupToken(t, handler, http.MethodPost, "/setup", map[string]string{
		"email": "not-an-email", "password": "short",
	}, nil, testSetupToken)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("invalid setup status = %d, want 400", response.Code)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM accounts").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("invalid setup created %d accounts", count)
	}
}
