package accounts

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"
)

// Optional planning data: old tasks do not need a backfill. Minutes fit a
// signed 32-bit integer on all supported architectures (including the Pi).
const taskPlansDDL = `CREATE TABLE task_plans (
 task_id TEXT NOT NULL PRIMARY KEY,
 account_id TEXT NOT NULL,
 estimate_minutes INTEGER CHECK(estimate_minutes IS NULL OR (typeof(estimate_minutes)='integer' AND estimate_minutes BETWEEN 0 AND 2147483647)),
 remaining_minutes INTEGER CHECK(remaining_minutes IS NULL OR (typeof(remaining_minutes)='integer' AND remaining_minutes BETWEEN 0 AND 2147483647)),
 wished_day TEXT, deadline_value TEXT, deadline_zone TEXT,
 CHECK(deadline_zone IS NULL OR deadline_value IS NOT NULL),
 FOREIGN KEY(task_id,account_id) REFERENCES tasks(id,account_id) ON DELETE CASCADE
)`

func migrateWorkspaceV5(tx *sql.Tx) error {
	var applied int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM main.schema_migrations WHERE version=5`).Scan(&applied); err != nil {
		return err
	}
	if applied != 0 {
		var ddl string
		err := tx.QueryRow(`SELECT sql FROM main.sqlite_master WHERE type='table' AND name='task_plans'`).Scan(&ddl)
		if err != nil || normalizedWorkspaceDDL(ddl) != normalizedWorkspaceDDL(taskPlansDDL) {
			return errors.New("unsupported database schema: unexpected workspace table task_plans")
		}
		return nil
	}
	var collisions int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM main.sqlite_master WHERE lower(name)='task_plans'`).Scan(&collisions); err != nil {
		return err
	}
	if collisions != 0 {
		return errors.New("unsupported database schema: migration 5 object already exists")
	}
	if _, err := tx.Exec(taskPlansDDL); err != nil {
		return err
	}
	res, err := tx.Exec(`INSERT INTO main.schema_migrations(version,applied_at) VALUES(5,?)`, time.Now().Unix())
	return exactlyOne(res, err)
}

// Absent fields are untouched by PATCH; explicit JSON null clears a field.
type planField[T any] struct {
	present bool
	value   *T
}

func (f *planField[T]) UnmarshalJSON(data []byte) error {
	f.present = true
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode(&f.value)
}

type taskDeadline struct {
	Value string `json:"value"`
	Zone  string `json:"zone,omitempty"`
}
type planInput struct {
	Estimate  planField[int32]        `json:"estimate_minutes"`
	Remaining planField[int32]        `json:"remaining_minutes"`
	Wish      planField[string]       `json:"wished_day"`
	Due       planField[taskDeadline] `json:"deadline"`
}
type taskPlan struct {
	EstimateMinutes  *int32        `json:"estimate_minutes"`
	RemainingMinutes *int32        `json:"remaining_minutes"`
	WishedDay        *string       `json:"wished_day"`
	Deadline         *taskDeadline `json:"deadline"`
}

func (p planInput) values() taskPlan {
	return taskPlan{p.Estimate.value, p.Remaining.value, p.Wish.value, p.Due.value}
}
func (p planInput) present() bool {
	return p.Estimate.present || p.Remaining.present || p.Wish.present || p.Due.present
}
func validDay(v string) bool {
	t, err := time.Parse(time.DateOnly, v)
	return err == nil && t.Year() > 0 && t.Format(time.DateOnly) == v
}

var zoneName = regexp.MustCompile(`^[A-Za-z0-9_+-]+(/[A-Za-z0-9_+-]+)*$`)

func (d taskDeadline) valid() bool {
	if validDay(d.Value) {
		return d.Zone == ""
	}
	// Never interpret an ambiguous local time using the server's timezone. An
	// instant is valid only if its wall clock AND offset agree with the named zone.
	if len(d.Zone) > 255 || !zoneName.MatchString(d.Zone) || d.Zone == "Local" || d.Zone == "localtime" || d.Zone == "posixrules" || strings.HasPrefix(d.Zone, "posix/") || strings.HasPrefix(d.Zone, "right/") {
		return false
	}
	t, err := time.Parse(time.RFC3339, d.Value)
	if err != nil || t.Year() == 0 {
		return false
	}
	loc, err := time.LoadLocation(d.Zone)
	if err != nil {
		return false
	}
	local := t.In(loc)
	return local.Format(time.RFC3339) == d.Value || local.Format("2006-01-02T15:04:05-07:00") == d.Value
}
func (p planInput) valid() bool {
	return (p.Estimate.value == nil || *p.Estimate.value >= 0) &&
		(p.Remaining.value == nil || *p.Remaining.value >= 0) &&
		(p.Wish.value == nil || validDay(*p.Wish.value)) &&
		(p.Due.value == nil || p.Due.value.valid())
}

func exactlyOne(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return errors.New("expected one changed row")
	}
	return nil
}
func (p planInput) save(ctx context.Context, tx *sql.Tx, id, owner string) error {
	if !p.present() {
		return nil
	}
	var value, zone *string
	if d := p.Due.value; d != nil {
		value = &d.Value
		if d.Zone != "" {
			zone = &d.Zone
		}
	}
	return exactlyOne(tx.ExecContext(ctx, `INSERT INTO task_plans(task_id,account_id,estimate_minutes,remaining_minutes,wished_day,deadline_value,deadline_zone) VALUES(?,?,?,?,?,?,?) ON CONFLICT(task_id) DO UPDATE SET
 estimate_minutes=CASE WHEN ? THEN excluded.estimate_minutes ELSE task_plans.estimate_minutes END,
 remaining_minutes=CASE WHEN ? THEN excluded.remaining_minutes ELSE task_plans.remaining_minutes END,
 wished_day=CASE WHEN ? THEN excluded.wished_day ELSE task_plans.wished_day END,
 deadline_value=CASE WHEN ? THEN excluded.deadline_value ELSE task_plans.deadline_value END,
 deadline_zone=CASE WHEN ? THEN excluded.deadline_zone ELSE task_plans.deadline_zone END
 WHERE task_plans.account_id=excluded.account_id`, id, owner, p.Estimate.value, p.Remaining.value, p.Wish.value, value, zone, p.Estimate.present, p.Remaining.present, p.Wish.present, p.Due.present, p.Due.present))
}

const taskSelect = `SELECT t.id,COALESCE(t.project_id,''),COALESCE(t.section_id,''),t.title,t.note,t.link,t.priority,COALESCE(st.parent_id,''),COALESCE(st.completed,0),p.estimate_minutes,p.remaining_minutes,p.wished_day,p.deadline_value,p.deadline_zone FROM tasks t LEFT JOIN task_states st ON st.task_id=t.id AND st.account_id=t.account_id LEFT JOIN task_plans p ON p.task_id=t.id AND p.account_id=t.account_id`

func (v *task) scan(row interface{ Scan(...any) error }) error {
	var value, zone *string
	if err := row.Scan(&v.ID, &v.ProjectID, &v.SectionID, &v.Title, &v.Note, &v.Link, &v.Priority, &v.ParentID, &v.Completed, &v.EstimateMinutes, &v.RemainingMinutes, &v.WishedDay, &value, &zone); err != nil {
		return err
	}
	if value != nil {
		v.Deadline = &taskDeadline{Value: *value}
		if zone != nil {
			v.Deadline.Zone = *zone
		}
	}
	return nil
}
