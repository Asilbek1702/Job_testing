package task

import (
	"context"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository interface {
	Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]taskdomain.Task, error)

	// Recurrence
	CreateRecurrence(ctx context.Context, r *taskdomain.Recurrence) (*taskdomain.Recurrence, error)
	GetRecurrenceByTaskID(ctx context.Context, taskID int64) (*taskdomain.Recurrence, error)
	UpdateRecurrence(ctx context.Context, r *taskdomain.Recurrence) (*taskdomain.Recurrence, error)
	DeleteRecurrence(ctx context.Context, taskID int64) error

	// Occurrences
	CreateOccurrences(ctx context.Context, taskID, recurrenceID int64, dates []time.Time) error
	DeleteOccurrencesByRecurrenceID(ctx context.Context, recurrenceID int64) error
	ListOccurrencesByTaskID(ctx context.Context, taskID int64) ([]time.Time, error)
}

type Usecase interface {
	Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]taskdomain.Task, error)

	// Recurrence
	SetRecurrence(ctx context.Context, taskID int64, input RecurrenceInput) (*taskdomain.Recurrence, error)
	GetRecurrence(ctx context.Context, taskID int64) (*taskdomain.Recurrence, error)
	DeleteRecurrence(ctx context.Context, taskID int64) error
	ListOccurrences(ctx context.Context, taskID int64) ([]time.Time, error)
}

type CreateInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
}

type UpdateInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
}

// RecurrenceInput is the usecase-level input for setting recurrence.
type RecurrenceInput struct {
	Type         taskdomain.RecurrenceType
	StartDate    time.Time
	EndDate      time.Time
	IntervalDays int
	MonthDays    []int
	Dates        []time.Time
}
