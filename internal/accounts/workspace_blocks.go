package accounts

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"
)

const blocksDDL = `CREATE TABLE work_blocks (
 id TEXT NOT NULL PRIMARY KEY, account_id TEXT NOT NULL, task_id TEXT NOT NULL,
 start_at INTEGER NOT NULL, duration_minutes INTEGER NOT NULL CHECK(duration_minutes BETWEEN 1 AND 2147483647),
 zone TEXT NOT NULL, version INTEGER NOT NULL DEFAULT 1 CHECK(version>0),
 cancelled INTEGER NOT NULL DEFAULT 0 CHECK(cancelled IN (0,1)),
 FOREIGN KEY(task_id,account_id) REFERENCES tasks(id,account_id) ON DELETE CASCADE
)`

func migrateBlocks(tx *sql.Tx) error {
	var applied int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM main.schema_migrations WHERE version=6`).Scan(&applied); err != nil {
		return err
	}
	if applied != 0 {
		var upgraded bool
		if err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=7)").Scan(&upgraded); err != nil {
			return err
		}
		expected := blocksDDL
		if upgraded {
			expected = strings.Replace(blocksDDL, ",\n FOREIGN", ", "+confirmationColumn+",\n FOREIGN", 1)
		}
		var ddl string
		if err := tx.QueryRow(`SELECT sql FROM main.sqlite_master WHERE type='table' AND name='work_blocks'`).Scan(&ddl); err != nil || normalizedWorkspaceDDL(ddl) != normalizedWorkspaceDDL(expected) {
			return errors.New("unsupported database schema: unexpected work_blocks table")
		}
		if upgraded {
			return nil
		}
		return migrateConfirmation(tx)
	}
	if _, err := tx.Exec(blocksDDL); err != nil {
		return err
	}
	if err := exactlyOne(tx.Exec(`INSERT INTO main.schema_migrations(version,applied_at) VALUES(6,?)`, time.Now().Unix())); err != nil {
		return err
	}
	return migrateConfirmation(tx)
}

const confirmationColumn = "confirmed_at INTEGER CHECK(confirmed_at IS NULL OR cancelled=0)"

func migrateConfirmation(tx *sql.Tx) error {
	if _, err := tx.Exec("ALTER TABLE work_blocks ADD COLUMN " + confirmationColumn); err != nil {
		return err
	}
	return exactlyOne(tx.Exec(`INSERT INTO main.schema_migrations(version,applied_at) VALUES(7,?)`, time.Now().Unix()))
}

type workBlock struct {
	ID          string `json:"id"`
	TaskID      string `json:"task_id"`
	Start       int64  `json:"start_at"` // Unix seconds
	Minutes     int32  `json:"duration_minutes"`
	Zone        string `json:"zone"`
	Version     int64  `json:"version"`
	ConfirmedAt *int64 `json:"confirmed_at"`
	Cancelled   bool   `json:"cancelled"`
}

const blockFields = "id,task_id,start_at,duration_minutes,zone,version,cancelled,confirmed_at"

func (b *workBlock) scan(row interface{ Scan(...any) error }) error {
	return row.Scan(&b.ID, &b.TaskID, &b.Start, &b.Minutes, &b.Zone, &b.Version, &b.Cancelled, &b.ConfirmedAt)
}

func blockStart(start taskDeadline) (int64, bool) {
	if start.Zone == "" || !start.valid() {
		return 0, false
	}
	t, err := time.Parse(time.RFC3339, start.Value)
	return t.Unix(), err == nil
}

func (h *Handler) blocks(w http.ResponseWriter, r *http.Request, a account, id string) {
	ctx := r.Context()
	switch {
	case id == "" && r.Method == http.MethodGet:
		rows, err := h.db.QueryContext(ctx, `SELECT `+blockFields+` FROM work_blocks WHERE account_id=? ORDER BY start_at,id`, a.ID)
		if err != nil {
			writeError(w, 500, "internal error")
			return
		}
		defer rows.Close()
		result := []workBlock{}
		for rows.Next() {
			var b workBlock
			if err := b.scan(rows); err != nil {
				writeError(w, 500, "internal error")
				return
			}
			result = append(result, b)
		}
		if rows.Err() != nil {
			writeError(w, 500, "internal error")
			return
		}
		writeJSON(w, 200, result)
	case id == "" && r.Method == http.MethodPost:
		var in struct {
			TaskID  string       `json:"task_id"`
			Start   taskDeadline `json:"start"`
			Minutes int32        `json:"duration_minutes"`
		}
		if !decodeJSON(w, r, &in) {
			return
		}
		start, ok := blockStart(in.Start)
		if !ok || in.Minutes <= 0 || in.TaskID == "" {
			writeError(w, 400, "invalid reservation")
			return
		}
		key, err := randomID()
		if err != nil {
			writeError(w, 500, "internal error")
			return
		}
		var b workBlock
		err = b.scan(h.db.QueryRowContext(ctx, `INSERT INTO work_blocks(id,account_id,task_id,start_at,duration_minutes,zone)
			SELECT ?,t.account_id,t.id,?,?,? FROM tasks t LEFT JOIN task_states s ON s.task_id=t.id AND s.account_id=t.account_id
			WHERE t.account_id=? AND t.id=? AND COALESCE(s.completed,0)=0 RETURNING `+blockFields, key, start, in.Minutes, in.Start.Zone, a.ID, in.TaskID))
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, 404, "open task not found")
			return
		}
		if err != nil {
			writeError(w, 500, "internal error")
			return
		}
		writeJSON(w, 201, b)
	case id != "" && r.Method == http.MethodPatch:
		var in struct {
			Version   int64         `json:"version"`
			Start     *taskDeadline `json:"start"`
			Minutes   *int32        `json:"duration_minutes"`
			Confirmed *bool         `json:"confirmed"`
			Cancel    bool          `json:"cancel"`
		}
		if !decodeJSON(w, r, &in) {
			return
		}
		actions := 0
		for _, active := range []bool{in.Start != nil, in.Cancel, in.Confirmed != nil, in.Minutes != nil} {
			if active {
				actions++
			}
		}
		if in.Version < 1 || actions != 1 || (in.Minutes != nil && *in.Minutes <= 0) {
			writeError(w, 400, "expected version and one block action")
			return
		}
		var start, zone any
		if in.Start != nil {
			value, ok := blockStart(*in.Start)
			if !ok {
				writeError(w, 400, "invalid block start")
				return
			}
			start, zone = value, in.Start.Zone
		}
		var b workBlock
		var err error
		if in.Confirmed != nil {
			var stamp any
			if *in.Confirmed {
				stamp = time.Now().Unix()
			}
			err = b.scan(h.db.QueryRowContext(ctx, `UPDATE work_blocks SET confirmed_at=?,version=version+1,
                cancelled=(? IS NULL AND start_at>=? AND EXISTS (
                  SELECT 1 FROM task_states s WHERE s.task_id=work_blocks.task_id AND s.account_id=work_blocks.account_id AND s.completed=1))
                WHERE id=? AND account_id=? AND version=? AND cancelled=0 AND (confirmed_at IS NULL)=?
                RETURNING `+blockFields, stamp, stamp, time.Now().Unix(), id, a.ID, in.Version, *in.Confirmed))
		} else {
			err = b.scan(h.db.QueryRowContext(ctx, `UPDATE work_blocks SET start_at=COALESCE(?,start_at),zone=COALESCE(?,zone),duration_minutes=COALESCE(?,duration_minutes),cancelled=?,version=version+1
			WHERE id=? AND account_id=? AND version=? AND cancelled=0 AND confirmed_at IS NULL
			AND NOT EXISTS (SELECT 1 FROM task_states s WHERE s.task_id=work_blocks.task_id AND s.account_id=work_blocks.account_id AND s.completed=1)
			RETURNING `+blockFields, start, zone, in.Minutes, in.Cancel, id, a.ID, in.Version))
		}
		if errors.Is(err, sql.ErrNoRows) {
			var exists bool
			if err := h.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM work_blocks WHERE id=? AND account_id=?)`, id, a.ID).Scan(&exists); err != nil {
				writeError(w, 500, "internal error")
				return
			}
			if !exists {
				writeError(w, 404, "block not found")
				return
			}
			writeError(w, 409, "block changed or task closed")
			return
		}
		if err != nil {
			writeError(w, 500, "internal error")
			return
		}
		writeJSON(w, 200, b)
	default:
		methodNotAllowed(w)
	}
}
