package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type taskMutationDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
}

type taskDTO struct {
	ID          int64             `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	return taskDTO{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}
}

// ── Recurrence ────────────────────────────────────────────────────────────────

// recurrenceRequestDTO is used for both SET (POST/PUT) operations.
// The caller must supply all fields required by the chosen type.
//
//	type=daily          → interval_days (int >= 1)
//	type=monthly        → month_days ([]int, values 1–30)
//	type=specific_dates → dates ([]string "YYYY-MM-DD")
//	type=even_days      → (no extra fields)
//	type=odd_days       → (no extra fields)
type recurrenceRequestDTO struct {
	Type         taskdomain.RecurrenceType `json:"type"`
	StartDate    string                    `json:"start_date"`    // "YYYY-MM-DD"
	EndDate      string                    `json:"end_date"`      // "YYYY-MM-DD"
	IntervalDays int                       `json:"interval_days"` // daily only
	MonthDays    []int                     `json:"month_days"`    // monthly only
	Dates        []string                  `json:"dates"`         // specific_dates only
}

type recurrenceResponseDTO struct {
	ID           int64                     `json:"id"`
	TaskID       int64                     `json:"task_id"`
	Type         taskdomain.RecurrenceType `json:"type"`
	StartDate    string                    `json:"start_date"`
	EndDate      string                    `json:"end_date"`
	IntervalDays int                       `json:"interval_days,omitempty"`
	MonthDays    []int                     `json:"month_days,omitempty"`
	Dates        []string                  `json:"dates,omitempty"`
}

func newRecurrenceDTO(r *taskdomain.Recurrence) recurrenceResponseDTO {
	dto := recurrenceResponseDTO{
		ID:           r.ID,
		TaskID:       r.TaskID,
		Type:         r.Type,
		StartDate:    r.StartDate.UTC().Format(time.DateOnly),
		EndDate:      r.EndDate.UTC().Format(time.DateOnly),
		IntervalDays: r.IntervalDays,
		MonthDays:    r.MonthDays,
	}

	for _, d := range r.Dates {
		dto.Dates = append(dto.Dates, d.UTC().Format(time.DateOnly))
	}

	return dto
}

type occurrencesResponseDTO struct {
	TaskID      int64    `json:"task_id"`
	Total       int      `json:"total"`
	Occurrences []string `json:"occurrences"` // "YYYY-MM-DD"
}

