package task

import (
	"context"
	"fmt"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
	}
	now := s.now()
	model.CreatedAt = now
	model.UpdatedAt = now

	created, err := s.repo.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		ID:          id,
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		UpdatedAt:   s.now(),
	}

	updated, err := s.repo.Update(ctx, model)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]taskdomain.Task, error) {
	return s.repo.List(ctx)
}

// SetRecurrence creates or replaces the recurrence settings for a task
// and (re-)generates all occurrence dates within [StartDate, EndDate].
func (s *Service) SetRecurrence(ctx context.Context, taskID int64, input RecurrenceInput) (*taskdomain.Recurrence, error) {
	if taskID <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	// make sure the task exists
	if _, err := s.repo.GetByID(ctx, taskID); err != nil {
		return nil, err
	}

	rec := &taskdomain.Recurrence{
		TaskID:       taskID,
		Type:         input.Type,
		StartDate:    input.StartDate,
		EndDate:      input.EndDate,
		IntervalDays: input.IntervalDays,
		MonthDays:    input.MonthDays,
		Dates:        input.Dates,
	}

	if err := rec.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}

	// delete existing recurrence (and its occurrences via cascade)
	_ = s.repo.DeleteRecurrence(ctx, taskID)

	created, err := s.repo.CreateRecurrence(ctx, rec)
	if err != nil {
		return nil, err
	}

	dates := created.GenerateOccurrences()
	if err := s.repo.CreateOccurrences(ctx, taskID, created.ID, dates); err != nil {
		return nil, err
	}

	return created, nil
}

func (s *Service) GetRecurrence(ctx context.Context, taskID int64) (*taskdomain.Recurrence, error) {
	if taskID <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	return s.repo.GetRecurrenceByTaskID(ctx, taskID)
}

func (s *Service) DeleteRecurrence(ctx context.Context, taskID int64) error {
	if taskID <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	// make sure the task exists first
	if _, err := s.repo.GetByID(ctx, taskID); err != nil {
		return err
	}
	return s.repo.DeleteRecurrence(ctx, taskID)
}

func (s *Service) ListOccurrences(ctx context.Context, taskID int64) ([]time.Time, error) {
	if taskID <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	if _, err := s.repo.GetByID(ctx, taskID); err != nil {
		return nil, err
	}
	return s.repo.ListOccurrencesByTaskID(ctx, taskID)
}

func validateCreateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}

	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	return input, nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	return input, nil
}
