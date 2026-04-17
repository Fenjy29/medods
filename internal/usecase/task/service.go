package task

import (
	"context"
	"errors"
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
	now := s.now()
	normalized, err := validateCreateInput(input, now)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		Recurrence:  cloneRecurrence(normalized.Recurrence),
	}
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

	normalized, err := validateUpdateInput(input, s.now())
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		ID:          id,
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		Recurrence:  cloneRecurrence(normalized.Recurrence),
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

func (s *Service) List(ctx context.Context, input ListInput) ([]taskdomain.Task, error) {
	if input.OnDate == nil {
		return s.repo.List(ctx)
	}

	templates, err := s.repo.ListRecurringTemplates(ctx)
	if err != nil {
		return nil, err
	}

	for i := range templates {
		if err := s.ensureOccurrenceForDate(ctx, &templates[i], *input.OnDate); err != nil {
			return nil, err
		}
	}

	return s.repo.ListForDate(ctx, *input.OnDate)
}

func validateCreateInput(input CreateInput, now time.Time) (CreateInput, error) {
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

	normalizedRecurrence, err := normalizeRecurrence(input.Recurrence, now)
	if err != nil {
		return CreateInput{}, err
	}

	if normalizedRecurrence != nil && input.Status != taskdomain.StatusNew {
		return CreateInput{}, fmt.Errorf("%w: recurring task template must have status new", ErrInvalidInput)
	}

	input.Recurrence = normalizedRecurrence
	return input, nil
}

func validateUpdateInput(input UpdateInput, now time.Time) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	normalizedRecurrence, err := normalizeRecurrence(input.Recurrence, now)
	if err != nil {
		return UpdateInput{}, err
	}

	if normalizedRecurrence != nil && input.Status != taskdomain.StatusNew {
		return UpdateInput{}, fmt.Errorf("%w: recurring task template must have status new", ErrInvalidInput)
	}

	input.Recurrence = normalizedRecurrence
	return input, nil
}

func normalizeRecurrence(input *taskdomain.Recurrence, now time.Time) (*taskdomain.Recurrence, error) {
	if input == nil || input.Type == "" || input.Type == taskdomain.RecurrenceNone {
		return nil, nil
	}

	if !input.Type.Valid() {
		return nil, fmt.Errorf("%w: invalid recurrence type", ErrInvalidInput)
	}

	normalized := &taskdomain.Recurrence{Type: input.Type}

	switch input.Type {
	case taskdomain.RecurrenceDaily:
		if input.EveryNDays <= 0 {
			return nil, fmt.Errorf("%w: every_n_days must be greater than zero", ErrInvalidInput)
		}
		normalized.EveryNDays = input.EveryNDays
		normalized.StartsOn = normalizeStartDate(input.StartsOn, now)
	case taskdomain.RecurrenceMonthly:
		if input.DayOfMonth < 1 || input.DayOfMonth > 30 {
			return nil, fmt.Errorf("%w: day_of_month must be between 1 and 30", ErrInvalidInput)
		}
		normalized.DayOfMonth = input.DayOfMonth
		normalized.StartsOn = normalizeStartDate(input.StartsOn, now)
	case taskdomain.RecurrenceSpecificDates:
		normalized.SpecificDates = taskdomain.NormalizeSpecificDates(input.SpecificDates)
		if len(normalized.SpecificDates) == 0 {
			return nil, fmt.Errorf("%w: specific_dates must not be empty", ErrInvalidInput)
		}
	case taskdomain.RecurrenceMonthParity:
		if !input.MonthDayParity.Valid() {
			return nil, fmt.Errorf("%w: month_day_parity must be odd or even", ErrInvalidInput)
		}
		normalized.MonthDayParity = input.MonthDayParity
		normalized.StartsOn = normalizeStartDate(input.StartsOn, now)
	default:
		return nil, fmt.Errorf("%w: unsupported recurrence type", ErrInvalidInput)
	}

	return normalized, nil
}

func normalizeStartDate(value *taskdomain.Date, now time.Time) *taskdomain.Date {
	if value != nil {
		date := taskdomain.NewDate(value.Time)
		return &date
	}

	date := taskdomain.NewDate(now)
	return &date
}

func cloneRecurrence(input *taskdomain.Recurrence) *taskdomain.Recurrence {
	if input == nil {
		return nil
	}

	cloned := *input
	if input.StartsOn != nil {
		start := *input.StartsOn
		cloned.StartsOn = &start
	}
	if len(input.SpecificDates) > 0 {
		cloned.SpecificDates = append([]taskdomain.Date(nil), input.SpecificDates...)
	}

	return &cloned
}

func (s *Service) ensureOccurrenceForDate(ctx context.Context, template *taskdomain.Task, date taskdomain.Date) error {
	if !template.IsRecurringTemplate() || !template.Recurrence.Matches(date) {
		return nil
	}

	_, err := s.repo.GetOccurrenceBySourceAndDate(ctx, template.ID, date)
	if err == nil {
		return nil
	}
	if err != nil && !errors.Is(err, taskdomain.ErrNotFound) {
		return err
	}

	now := s.now()
	_, err = s.repo.CreateOccurrence(ctx, &taskdomain.Task{
		Title:        template.Title,
		Description:  template.Description,
		Status:       taskdomain.StatusNew,
		ScheduledFor: &date,
		SourceTaskID: &template.ID,
		CreatedAt:    now,
		UpdatedAt:    now,
	})
	return err
}
