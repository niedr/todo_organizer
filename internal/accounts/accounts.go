package accounts

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/mail"
	"net/url"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/rivo/uniseg"
	"golang.org/x/crypto/bcrypt"
)

const (
	sessionCookie    = "app_session"
	accountHeader    = "X-Workspace-Account"
	sessionAge       = 30 * 24 * time.Hour
	setupTokenMinLen = 32
	passwordMin      = 6
	passwordMax      = 72 // bcrypt's maximum input length in bytes
)

const dummyPasswordHash = "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"

type Handler struct {
	db           *sql.DB
	secureCookie bool
	setupToken   string
}

type account struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	CreatedAt string `json:"created_at"`
}

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func NewHandler(db *sql.DB, secureCookie bool, setupToken string) http.Handler {
	h := &Handler{db: db, secureCookie: secureCookie, setupToken: setupToken}
	return http.HandlerFunc(h.serveHTTP)
}

// SQLiteDSN returns an escaped file URI that applies connection-scoped pragmas
// to every modernc SQLite connection.
func SQLiteDSN(path string) (string, error) {
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	u := url.URL{Scheme: "file", Path: absolutePath}
	query := u.Query()
	query.Add("_pragma", "foreign_keys(1)")
	query.Add("_pragma", "busy_timeout(5000)")
	u.RawQuery = query.Encode()
	return u.String(), nil
}

// Migrate initializes the account and session tables. It pins the pool to one
// connection to serialize setup transactions; SQLiteDSN reapplies per-connection pragmas.
func Migrate(db *sql.DB) error {
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	for _, pragma := range []string{
		"PRAGMA foreign_keys = ON",
		"PRAGMA journal_mode = WAL",
		"PRAGMA busy_timeout = 5000",
	} {
		if _, err := db.Exec(pragma); err != nil {
			return err
		}
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, statement := range []string{
		`CREATE TABLE IF NOT EXISTS schema_migrations (
			version INTEGER PRIMARY KEY,
			applied_at INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS accounts (
			id TEXT PRIMARY KEY,
			email TEXT NOT NULL UNIQUE COLLATE NOCASE,
			password_hash TEXT NOT NULL,
			role TEXT NOT NULL CHECK (role IN ('operator', 'user')),
			created_at INTEGER NOT NULL,
			operator_slot INTEGER UNIQUE CHECK (operator_slot IS NULL OR operator_slot = 1)
		)`,
		`CREATE TABLE IF NOT EXISTS sessions (
			token_hash TEXT PRIMARY KEY,
			account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
			created_at INTEGER NOT NULL,
			expires_at INTEGER NOT NULL
		)`,
		"CREATE INDEX IF NOT EXISTS sessions_account_id_idx ON sessions(account_id)",
		"CREATE INDEX IF NOT EXISTS sessions_expiry_idx ON sessions(expires_at)",
	} {
		if _, err := tx.Exec(statement); err != nil {
			return err
		}
	}
	if err := validateOperatorSlotSchema(tx); err != nil {
		return err
	}
	if err := migrateProjects(tx); err != nil {
		return err
	}
	if err := migrateWorkspaceV3(tx); err != nil {
		return err
	}
	if err := migrateWorkspaceV4(tx); err != nil {
		return err
	}
	if err := migrateWorkspaceV5(tx); err != nil {
		return err
	}
	if err := migrateBlocks(tx); err != nil {
		return err
	}
	if _, err := tx.Exec("INSERT OR IGNORE INTO schema_migrations(version, applied_at) VALUES (1, ?)", time.Now().Unix()); err != nil {
		return err
	}
	return tx.Commit()
}

func validateOperatorSlotSchema(tx *sql.Tx) error {
	columns, err := tx.Query("PRAGMA table_info(accounts)")
	if err != nil {
		return err
	}
	foundColumn := false
	for columns.Next() {
		var cid, notNull, primaryKey int
		var name, columnType string
		var defaultValue sql.NullString
		if err := columns.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &primaryKey); err != nil {
			_ = columns.Close()
			return err
		}
		if name == "operator_slot" {
			foundColumn = true
		}
	}
	if err := columns.Err(); err != nil {
		_ = columns.Close()
		return err
	}
	if err := columns.Close(); err != nil {
		return err
	}
	if !foundColumn {
		return errors.New("unsupported database schema: accounts.operator_slot is missing; use a new database or migrate explicitly")
	}

	indexes, err := tx.Query("PRAGMA index_list(accounts)")
	if err != nil {
		return err
	}
	var uniqueIndexes []string
	for indexes.Next() {
		var sequence, unique, partial int
		var name, origin string
		if err := indexes.Scan(&sequence, &name, &unique, &origin, &partial); err != nil {
			_ = indexes.Close()
			return err
		}
		if unique == 1 && partial == 0 {
			uniqueIndexes = append(uniqueIndexes, name)
		}
	}
	if err := indexes.Err(); err != nil {
		_ = indexes.Close()
		return err
	}
	if err := indexes.Close(); err != nil {
		return err
	}

	for _, index := range uniqueIndexes {
		quotedIndex := strings.ReplaceAll(index, `"`, `""`)
		indexColumns, err := tx.Query(`PRAGMA index_info("` + quotedIndex + `")`)
		if err != nil {
			return err
		}
		var count int
		var onlyColumn string
		for indexColumns.Next() {
			var sequence, columnID int
			var name sql.NullString
			if err := indexColumns.Scan(&sequence, &columnID, &name); err != nil {
				_ = indexColumns.Close()
				return err
			}
			count++
			if count == 1 && name.Valid {
				onlyColumn = name.String
			}
		}
		if err := indexColumns.Err(); err != nil {
			_ = indexColumns.Close()
			return err
		}
		if err := indexColumns.Close(); err != nil {
			return err
		}
		if count == 1 && onlyColumn == "operator_slot" {
			return nil
		}
	}
	return errors.New("unsupported database schema: accounts.operator_slot must have a unique constraint; use a new database or migrate explicitly")
}

func (h *Handler) serveHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/setup" && r.Method == http.MethodPost {
		h.setup(w, r)
		return
	}
	if r.URL.Path == "/session" {
		switch r.Method {
		case http.MethodPost:
			h.login(w, r)
		case http.MethodDelete:
			h.logout(w, r)
		default:
			methodNotAllowed(w)
		}
		return
	}

	if strings.HasPrefix(r.URL.Path, "/fonts/") && r.Method == http.MethodGet {
		serveFont(w, r)
		return
	}
	if r.URL.Path == "/" && r.Method == http.MethodGet {
		serveWorkspace(w)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/v1/workspace/") {
		h.authenticated(w, r, h.workspace)
		return
	}
	switch r.URL.Path {
	case "/healthz":
		if r.Method != http.MethodGet {
			methodNotAllowed(w)
			return
		}
		var ok int
		if err := h.db.QueryRowContext(r.Context(), "SELECT 1 FROM accounts LIMIT 1").Scan(&ok); err != nil && !errors.Is(err, sql.ErrNoRows) {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusNoContent)
	case "/api/v1/me":
		if r.Method != http.MethodGet {
			methodNotAllowed(w)
			return
		}
		h.authenticated(w, r, func(w http.ResponseWriter, r *http.Request, a account) {
			writeJSON(w, http.StatusOK, a)
		})
	case "/api/v1/register":
		if r.Method != http.MethodPost {
			methodNotAllowed(w)
			return
		}
		h.register(w, r)
	case "/api/v1/accounts":
		if r.Method != http.MethodPost {
			methodNotAllowed(w)
			return
		}
		h.authenticated(w, r, h.createAccount)
	default:
		http.NotFound(w, r)
	}
}

func (h *Handler) setup(w http.ResponseWriter, r *http.Request) {
	providedToken := r.Header.Get("X-Setup-Token")
	if len(h.setupToken) < setupTokenMinLen || subtle.ConstantTimeCompare([]byte(providedToken), []byte(h.setupToken)) != 1 {
		writeError(w, http.StatusForbidden, "setup authorization required")
		return
	}

	var input credentials
	if !decodeJSON(w, r, &input) {
		return
	}
	if err := validateCredentials(input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx := r.Context()
	id, err := insertOperator(ctx, h.db, input)
	if errors.Is(err, errSetupComplete) {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	created, err := h.accountByID(ctx, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !h.issueSession(w, r, id) {
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

var errSetupComplete = errors.New("initial setup is already complete")

// SetupLocalOperator requires local database access and never issues a session.
// HTTP setup separately verifies the bootstrap token before using the same insert.
func SetupLocalOperator(ctx context.Context, db *sql.DB, email, password string) error {
	input := credentials{Email: email, Password: password}
	if err := validateCredentials(input); err != nil {
		return err
	}
	_, err := insertOperator(ctx, db, input)
	return err
}

func insertOperator(ctx context.Context, db *sql.DB, input credentials) (string, error) {
	id, err := randomID()
	if err != nil {
		return "", err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	var count int
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM accounts WHERE role = 'operator'").Scan(&count); err != nil {
		return "", err
	}
	if count != 0 {
		return "", errSetupComplete
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO accounts
		(id, email, password_hash, role, created_at, operator_slot)
		VALUES (?, ?, ?, 'operator', ?, 1)`, id, normalizeEmail(input.Email), string(hash), time.Now().Unix())
	if isUniqueConstraint(err) {
		return "", errSetupComplete
	}
	if err != nil {
		return "", err
	}
	return id, tx.Commit()
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var input credentials
	if !decodeJSON(w, r, &input) {
		return
	}
	if len([]byte(input.Password)) > passwordMax {
		writeError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	var a account
	var passwordHash string
	var createdAt int64
	err := h.db.QueryRowContext(r.Context(), `SELECT id, email, role, password_hash, created_at
		FROM accounts WHERE email = ? COLLATE NOCASE`, normalizeEmail(input.Email)).
		Scan(&a.ID, &a.Email, &a.Role, &passwordHash, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		// Keep unknown-email attempts close to the cost of a real password check.
		_ = bcrypt.CompareHashAndPassword([]byte(dummyPasswordHash), []byte(input.Password))
		writeError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(input.Password)) != nil {
		writeError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	a.CreatedAt = time.Unix(createdAt, 0).UTC().Format(time.RFC3339)
	if !h.issueSession(w, r, a.ID) {
		return
	}
	// The ID is also available if the client receives headers but loses the body.
	w.Header().Set(accountHeader, a.ID)
	writeJSON(w, http.StatusOK, a)
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	expected := r.Header.Get(accountHeader)
	if expected == "" {
		writeError(w, http.StatusBadRequest, "workspace account header required")
		return
	}
	cookie, err := r.Cookie(sessionCookie)
	if err != nil || cookie.Value == "" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	defer tx.Rollback()
	tokenHash := hashToken(cookie.Value)
	var actual string
	var expiresAt int64
	err = tx.QueryRowContext(r.Context(), "SELECT account_id, expires_at FROM sessions WHERE token_hash = ?", tokenHash).Scan(&actual, &expiresAt)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if err == nil && expiresAt > time.Now().Unix() && actual != expected {
		writeError(w, http.StatusConflict, "workspace account changed")
		return
	}
	if err == nil {
		// Only the exact request token is removed; an expired token may be
		// cleaned up regardless of its former account.
		if _, err := tx.ExecContext(r.Context(), "DELETE FROM sessions WHERE token_hash = ?", tokenHash); err != nil {
			writeError(w, http.StatusInternalServerError, "internal error")
			return
		}
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	// Never clear a shared browser cookie here: a later login in another tab may
	// have replaced it while this response was in flight. The token is revoked.
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) createAccount(w http.ResponseWriter, r *http.Request, operator account) {
	if operator.Role != "operator" {
		writeError(w, http.StatusForbidden, "operator account required")
		return
	}
	h.createUser(w, r)
}

// Public registration never performs first-time setup or changes a browser session.
func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var initialized bool
	if err := h.db.QueryRowContext(r.Context(), "SELECT EXISTS(SELECT 1 FROM accounts WHERE role='operator' AND operator_slot=1)").Scan(&initialized); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !initialized {
		writeError(w, http.StatusForbidden, "initial setup required")
		return
	}
	h.createUser(w, r)
}

func (h *Handler) createUser(w http.ResponseWriter, r *http.Request) {
	var input credentials
	if !decodeJSON(w, r, &input) {
		return
	}
	if err := validateCredentials(input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	id, err := randomID()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	now := time.Now().Unix()
	_, err = h.db.ExecContext(r.Context(), `INSERT INTO accounts
		(id, email, password_hash, role, created_at) VALUES (?, ?, ?, 'user', ?)`,
		id, normalizeEmail(input.Email), string(hash), now)
	if err != nil {
		if isUniqueConstraint(err) {
			writeError(w, http.StatusConflict, "email is already in use")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	a := account{ID: id, Email: normalizeEmail(input.Email), Role: "user", CreatedAt: time.Unix(now, 0).UTC().Format(time.RFC3339)}
	writeJSON(w, http.StatusCreated, a)
}

func (h *Handler) authenticated(w http.ResponseWriter, r *http.Request, next func(http.ResponseWriter, *http.Request, account)) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil || cookie.Value == "" {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var a account
	var createdAt int64
	var expiresAt int64
	err = h.db.QueryRowContext(r.Context(), `SELECT a.id, a.email, a.role, a.created_at, s.expires_at
		FROM sessions s JOIN accounts a ON a.id = s.account_id
		WHERE s.token_hash = ?`, hashToken(cookie.Value)).
		Scan(&a.ID, &a.Email, &a.Role, &createdAt, &expiresAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusUnauthorized, "authentication required")
		} else {
			writeError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	if expiresAt <= time.Now().Unix() {
		if _, err := h.db.ExecContext(r.Context(), "DELETE FROM sessions WHERE token_hash = ?", hashToken(cookie.Value)); err != nil {
			writeError(w, http.StatusInternalServerError, "internal error")
			return
		}
		// A late 401 must not clear a newer session cookie in another tab.
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	a.CreatedAt = time.Unix(createdAt, 0).UTC().Format(time.RFC3339)
	next(w, r, a)
}

func (h *Handler) issueSession(w http.ResponseWriter, r *http.Request, accountID string) bool {
	var token [32]byte
	if _, err := rand.Read(token[:]); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return false
	}
	plain := hex.EncodeToString(token[:])
	created := time.Now()
	_, err := h.db.ExecContext(r.Context(), `INSERT INTO sessions
		(token_hash, account_id, created_at, expires_at) VALUES (?, ?, ?, ?)`,
		hashToken(plain), accountID, created.Unix(), created.Add(sessionAge).Unix())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return false
	}
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: plain, Path: "/", HttpOnly: true,
		Secure: h.secureCookie, SameSite: http.SameSiteStrictMode,
		Expires: created.Add(sessionAge), MaxAge: int(sessionAge.Seconds()),
	})
	return true
}

func (h *Handler) accountByID(ctx context.Context, id string) (account, error) {
	var a account
	var createdAt int64
	err := h.db.QueryRowContext(ctx, "SELECT id, email, role, created_at FROM accounts WHERE id = ?", id).
		Scan(&a.ID, &a.Email, &a.Role, &createdAt)
	if err == nil {
		a.CreatedAt = time.Unix(createdAt, 0).UTC().Format(time.RFC3339)
	}
	return a, err
}

func validateCredentials(input credentials) error {
	email := normalizeEmail(input.Email)
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email || !strings.Contains(email, "@") {
		return errors.New("a valid email address is required")
	}
	return validateNewPassword(input.Password)
}

//go:generate node generate-emoji.cjs

// Apply the policy only when setting a password. Existing hashes remain usable.
func validateNewPassword(password string) error {
	if len(password) > passwordMax {
		return errors.New("password too long")
	}
	for _, r := range password {
		if unicode.Is(passwordEmoji, r) {
			return errors.New("emoji not supported")
		}
	}
	if uniseg.GraphemeClusterCount(password) < passwordMin {
		return errors.New("password too short")
	}
	return nil
}

func normalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

func randomID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(value[:]), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	return decodeLimitedJSON(w, r, dst, 16*1024)
}

func decodeLimitedJSON(w http.ResponseWriter, r *http.Request, dst any, limit int64) bool {
	mediaType, _, mediaErr := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mediaErr != nil || mediaType != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "content type must be application/json")
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return false
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeError(w, http.StatusBadRequest, "request must contain one JSON object")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func methodNotAllowed(w http.ResponseWriter) {
	writeError(w, http.StatusMethodNotAllowed, "method not allowed")
}

func isUniqueConstraint(err error) bool {
	if err == nil {
		return false
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "unique constraint") || strings.Contains(message, "constraint failed")
}
