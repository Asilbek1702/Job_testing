package task

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

// RecurrenceType defines how a task repeats.
type RecurrenceType string

const (
	// RecurrenceDaily repeats every N days starting from StartDate.
	RecurrenceDaily RecurrenceType = "daily"

	// RecurrenceMonthly repeats on specific days of the month (1–30).
	RecurrenceMonthly RecurrenceType = "monthly"

	// RecurrenceSpecificDates repeats only on the explicitly listed dates.
	RecurrenceSpecificDates RecurrenceType = "specific_dates"

	// RecurrenceEvenDays repeats on even calendar days of the month (2,4,6,...).
	RecurrenceEvenDays RecurrenceType = "even_days"

	// RecurrenceOddDays repeats on odd calendar days of the month (1,3,5,...).
	RecurrenceOddDays RecurrenceType = "odd_days"
)

func (rt RecurrenceType) Valid() bool {
	switch rt {
	case RecurrenceDaily, RecurrenceMonthly, RecurrenceSpecificDates,
		RecurrenceEvenDays, RecurrenceOddDays:
		return true
	default:
		return false
	}
}

// Recurrence holds the periodicity settings for a task.
// Only the fields relevant to the chosen Type are required.
//
// Type=daily          → IntervalDays required (>= 1)
// Type=monthly        → MonthDays required (1–30, non-empty)
// Type=specific_dates → Dates required (non-empty, future dates)
// Type=even_days      → no extra fields needed
// Type=odd_days       → no extra fields needed
//
// StartDate is the first day from which occurrences are generated (inclusive).
// EndDate   is the last  day until which occurrences are generated (inclusive).
type Recurrence struct {
	ID        int64
	TaskID    int64
	Type      RecurrenceType
	StartDate time.Time // date-only (UTC midnight)
	EndDate   time.Time // date-only (UTC midnight)

	// daily
	IntervalDays int

	// monthly
	MonthDays []int // 1..30

	// specific_dates
	Dates []time.Time // date-only (UTC midnight)
}

// Validate checks that the recurrence settings are self-consistent.
func (r *Recurrence) Validate() error {
	if !r.Type.Valid() {
		return fmt.Errorf("%w: unknown recurrence type %q", ErrInvalidRecurrence, r.Type)
	}

	if r.StartDate.IsZero() {
		return fmt.Errorf("%w: start_date is required", ErrInvalidRecurrence)
	}

	if r.EndDate.IsZero() {
		return fmt.Errorf("%w: end_date is required", ErrInvalidRecurrence)
	}

	if !r.EndDate.After(r.StartDate) {
		return fmt.Errorf("%w: end_date must be after start_date", ErrInvalidRecurrence)
	}

	switch r.Type {
	case RecurrenceDaily:
		if r.IntervalDays < 1 {
			return fmt.Errorf("%w: interval_days must be >= 1 for daily recurrence", ErrInvalidRecurrence)
		}

	case RecurrenceMonthly:
		if len(r.MonthDays) == 0 {
			return fmt.Errorf("%w: month_days must not be empty for monthly recurrence", ErrInvalidRecurrence)
		}
		for _, d := range r.MonthDays {
			if d < 1 || d > 30 {
				return fmt.Errorf("%w: each month_day must be between 1 and 30, got %d", ErrInvalidRecurrence, d)
			}
		}

	case RecurrenceSpecificDates:
		if len(r.Dates) == 0 {
			return fmt.Errorf("%w: dates must not be empty for specific_dates recurrence", ErrInvalidRecurrence)
		}
		for _, d := range r.Dates {
			if d.Before(r.StartDate) || d.After(r.EndDate) {
				return fmt.Errorf("%w: date %s is outside [start_date, end_date] range",
					ErrInvalidRecurrence, d.Format(time.DateOnly))
			}
		}

	case RecurrenceEvenDays, RecurrenceOddDays:
		// no extra fields needed

	}

	return nil
}

// GenerateOccurrences returns all dates within [StartDate, EndDate] that
// match the recurrence rule. Each date is normalised to UTC midnight.
// The result is sorted in ascending order.
func (r *Recurrence) GenerateOccurrences() []time.Time {
	var dates []time.Time

	start := toMidnightUTC(r.StartDate)
	end := toMidnightUTC(r.EndDate)

	switch r.Type {
	case RecurrenceDaily:
		for d := start; !d.After(end); d = d.AddDate(0, 0, r.IntervalDays) {
			dates = append(dates, d)
		}

	case RecurrenceMonthly:
		monthDaySet := make(map[int]struct{}, len(r.MonthDays))
		for _, md := range r.MonthDays {
			monthDaySet[md] = struct{}{}
		}

		for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
			if _, ok := monthDaySet[d.Day()]; ok {
				dates = append(dates, d)
			}
		}

	case RecurrenceSpecificDates:
		for _, sd := range r.Dates {
			norm := toMidnightUTC(sd)
			if !norm.Before(start) && !norm.After(end) {
				dates = append(dates, norm)
			}
		}
		sort.Slice(dates, func(i, j int) bool { return dates[i].Before(dates[j]) })
		return dates // already handled

	case RecurrenceEvenDays:
		for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
			if d.Day()%2 == 0 {
				dates = append(dates, d)
			}
		}

	case RecurrenceOddDays:
		for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
			if d.Day()%2 != 0 {
				dates = append(dates, d)
			}
		}
	}

	return dates
}

// toMidnightUTC strips the time component and returns midnight UTC.
func toMidnightUTC(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

var ErrInvalidRecurrence = errors.New("invalid recurrence")
