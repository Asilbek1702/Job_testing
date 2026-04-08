package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
	taskusecase "example.com/taskservice/internal/usecase/task"
)

// SetRecurrence handles PUT /tasks/{id}/recurrence
// Creates or fully replaces the recurrence settings for a task.
func (h *TaskHandler) SetRecurrence(w http.ResponseWriter, r *http.Request) {
	taskID, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	var req recurrenceRequestDTO
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	input, err := parseRecurrenceInput(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	rec, err := h.usecase.SetRecurrence(r.Context(), taskID, input)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, newRecurrenceDTO(rec))
}

// GetRecurrence handles GET /tasks/{id}/recurrence
func (h *TaskHandler) GetRecurrence(w http.ResponseWriter, r *http.Request) {
	taskID, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	rec, err := h.usecase.GetRecurrence(r.Context(), taskID)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, newRecurrenceDTO(rec))
}

// DeleteRecurrence handles DELETE /tasks/{id}/recurrence
func (h *TaskHandler) DeleteRecurrence(w http.ResponseWriter, r *http.Request) {
	taskID, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	if err := h.usecase.DeleteRecurrence(r.Context(), taskID); err != nil {
		writeUsecaseError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ListOccurrences handles GET /tasks/{id}/occurrences
func (h *TaskHandler) ListOccurrences(w http.ResponseWriter, r *http.Request) {
	taskID, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	dates, err := h.usecase.ListOccurrences(r.Context(), taskID)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}

	strs := make([]string, len(dates))
	for i, d := range dates {
		strs[i] = d.Format(time.DateOnly)
	}

	writeJSON(w, http.StatusOK, occurrencesResponseDTO{
		TaskID:      taskID,
		Total:       len(strs),
		Occurrences: strs,
	})
}

// ── helpers ───────────────────────────────────────────────────────────────────

func parseRecurrenceInput(req recurrenceRequestDTO) (taskusecase.RecurrenceInput, error) {
	startDate, err := parseDate(req.StartDate)
	if err != nil {
		return taskusecase.RecurrenceInput{}, fmt.Errorf("invalid start_date: %w", err)
	}

	endDate, err := parseDate(req.EndDate)
	if err != nil {
		return taskusecase.RecurrenceInput{}, fmt.Errorf("invalid end_date: %w", err)
	}

	var specificDates []time.Time
	for _, ds := range req.Dates {
		d, err := parseDate(ds)
		if err != nil {
			return taskusecase.RecurrenceInput{}, fmt.Errorf("invalid date %q in dates: %w", ds, err)
		}
		specificDates = append(specificDates, d)
	}

	return taskusecase.RecurrenceInput{
		Type:         req.Type,
		StartDate:    startDate,
		EndDate:      endDate,
		IntervalDays: req.IntervalDays,
		MonthDays:    req.MonthDays,
		Dates:        specificDates,
	}, nil
}

func parseDate(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, errors.New("date string is empty")
	}
	return time.Parse(time.DateOnly, s)
}

// ensure writeUsecaseError handles ErrInvalidRecurrence
func init() {
	_ = taskdomain.ErrInvalidRecurrence // just to keep the import used
}
