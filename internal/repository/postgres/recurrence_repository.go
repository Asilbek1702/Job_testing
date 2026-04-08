package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	taskdomain "example.com/taskservice/internal/domain/task"
)

// CreateRecurrence inserts a new recurrence row and returns it with its ID.
func (r *Repository) CreateRecurrence(ctx context.Context, rec *taskdomain.Recurrence) (*taskdomain.Recurrence, error) {
	const query = `
		INSERT INTO task_recurrences
			(task_id, type, start_date, end_date, interval_days, month_days, dates)
		VALUES
			($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, task_id, type, start_date, end_date, interval_days, month_days, dates
	`

	row := r.pool.QueryRow(ctx, query,
		rec.TaskID,
		string(rec.Type),
		rec.StartDate,
		rec.EndDate,
		rec.IntervalDays,
		safeIntSlice(rec.MonthDays),
		safeTimeSlice(rec.Dates),
	)

	return scanRecurrence(row)
}

// GetRecurrenceByTaskID returns the recurrence settings for a task.
func (r *Repository) GetRecurrenceByTaskID(ctx context.Context, taskID int64) (*taskdomain.Recurrence, error) {
	const query = `
		SELECT id, task_id, type, start_date, end_date, interval_days, month_days, dates
		FROM task_recurrences
		WHERE task_id = $1
	`

	row := r.pool.QueryRow(ctx, query, taskID)
	rec, err := scanRecurrence(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}
		return nil, err
	}

	return rec, nil
}

// UpdateRecurrence replaces the recurrence settings for a task.
func (r *Repository) UpdateRecurrence(ctx context.Context, rec *taskdomain.Recurrence) (*taskdomain.Recurrence, error) {
	const query = `
		UPDATE task_recurrences
		SET type = $1,
		    start_date = $2,
		    end_date = $3,
		    interval_days = $4,
		    month_days = $5,
		    dates = $6,
		    updated_at = NOW()
		WHERE task_id = $7
		RETURNING id, task_id, type, start_date, end_date, interval_days, month_days, dates
	`

	row := r.pool.QueryRow(ctx, query,
		string(rec.Type),
		rec.StartDate,
		rec.EndDate,
		rec.IntervalDays,
		safeIntSlice(rec.MonthDays),
		safeTimeSlice(rec.Dates),
		rec.TaskID,
	)

	updated, err := scanRecurrence(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}
		return nil, err
	}

	return updated, nil
}

// DeleteRecurrence removes the recurrence (and its occurrences via CASCADE).
func (r *Repository) DeleteRecurrence(ctx context.Context, taskID int64) error {
	const query = `DELETE FROM task_recurrences WHERE task_id = $1`
	_, err := r.pool.Exec(ctx, query, taskID)
	return err
}

// CreateOccurrences bulk-inserts pre-computed occurrence dates.
func (r *Repository) CreateOccurrences(ctx context.Context, taskID, recurrenceID int64, dates []time.Time) error {
	if len(dates) == 0 {
		return nil
	}

	rows := make([][]any, len(dates))
	for i, d := range dates {
		rows[i] = []any{taskID, recurrenceID, d}
	}

	_, err := r.pool.CopyFrom(
		ctx,
		pgx.Identifier{"task_occurrences"},
		[]string{"task_id", "recurrence_id", "scheduled_date"},
		pgx.CopyFromRows(rows),
	)
	return err
}

// DeleteOccurrencesByRecurrenceID removes all occurrences for a recurrence.
func (r *Repository) DeleteOccurrencesByRecurrenceID(ctx context.Context, recurrenceID int64) error {
	const query = `DELETE FROM task_occurrences WHERE recurrence_id = $1`
	_, err := r.pool.Exec(ctx, query, recurrenceID)
	return err
}

// ListOccurrencesByTaskID returns all scheduled dates for a task in ascending order.
func (r *Repository) ListOccurrencesByTaskID(ctx context.Context, taskID int64) ([]time.Time, error) {
	const query = `
		SELECT scheduled_date
		FROM task_occurrences
		WHERE task_id = $1
		ORDER BY scheduled_date ASC
	`

	rows, err := r.pool.Query(ctx, query, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dates []time.Time
	for rows.Next() {
		var d time.Time
		if err := rows.Scan(&d); err != nil {
			return nil, err
		}
		dates = append(dates, d.UTC())
	}

	return dates, rows.Err()
}

// ── helpers ───────────────────────────────────────────────────────────────────

type recurrenceScanner interface {
	Scan(dest ...any) error
}

func scanRecurrence(s recurrenceScanner) (*taskdomain.Recurrence, error) {
	var (
		rec       taskdomain.Recurrence
		recType   string
		monthDays []int32
		rawDates  []time.Time
	)

	err := s.Scan(
		&rec.ID,
		&rec.TaskID,
		&recType,
		&rec.StartDate,
		&rec.EndDate,
		&rec.IntervalDays,
		&monthDays,
		&rawDates,
	)
	if err != nil {
		return nil, err
	}

	rec.Type = taskdomain.RecurrenceType(recType)

	rec.MonthDays = make([]int, len(monthDays))
	for i, d := range monthDays {
		rec.MonthDays[i] = int(d)
	}

	rec.Dates = rawDates

	return &rec, nil
}

// safeIntSlice returns an empty slice instead of nil so PostgreSQL
// receives '{}' instead of NULL for NOT NULL array columns.
func safeIntSlice(s []int) []int {
	if s == nil {
		return []int{}
	}
	return s
}

// safeTimeSlice normalises dates and returns empty slice instead of nil.
func safeTimeSlice(ts []time.Time) []time.Time {
	if ts == nil {
		return []time.Time{}
	}
	out := make([]time.Time, len(ts))
	for i, t := range ts {
		t = t.UTC()
		out[i] = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	}
	return out
}
