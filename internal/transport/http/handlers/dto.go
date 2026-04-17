package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type taskMutationDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	Recurrence  *recurrenceDTO    `json:"recurrence,omitempty"`
}

type taskDTO struct {
	ID           int64             `json:"id"`
	Title        string            `json:"title"`
	Description  string            `json:"description"`
	Status       taskdomain.Status `json:"status"`
	ScheduledFor *string           `json:"scheduled_for,omitempty"`
	SourceTaskID *int64            `json:"source_task_id,omitempty"`
	Recurrence   *recurrenceDTO    `json:"recurrence,omitempty"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

type recurrenceDTO struct {
	Type           taskdomain.RecurrenceType `json:"type"`
	EveryNDays     int                       `json:"every_n_days,omitempty"`
	DayOfMonth     int                       `json:"day_of_month,omitempty"`
	SpecificDates  []string                  `json:"specific_dates,omitempty"`
	MonthDayParity taskdomain.MonthDayParity `json:"month_day_parity,omitempty"`
	StartsOn       *string                   `json:"starts_on,omitempty"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	var scheduledFor *string
	if task.ScheduledFor != nil {
		value := task.ScheduledFor.String()
		scheduledFor = &value
	}

	return taskDTO{
		ID:           task.ID,
		Title:        task.Title,
		Description:  task.Description,
		Status:       task.Status,
		ScheduledFor: scheduledFor,
		SourceTaskID: task.SourceTaskID,
		Recurrence:   newRecurrenceDTO(task.Recurrence),
		CreatedAt:    task.CreatedAt,
		UpdatedAt:    task.UpdatedAt,
	}
}

func (dto *recurrenceDTO) toDomain() (*taskdomain.Recurrence, error) {
	if dto == nil {
		return nil, nil
	}

	recurrence := &taskdomain.Recurrence{
		Type:           dto.Type,
		EveryNDays:     dto.EveryNDays,
		DayOfMonth:     dto.DayOfMonth,
		MonthDayParity: dto.MonthDayParity,
	}

	if dto.StartsOn != nil {
		parsed, err := taskdomain.ParseDate(*dto.StartsOn)
		if err != nil {
			return nil, err
		}
		recurrence.StartsOn = &parsed
	}

	if len(dto.SpecificDates) > 0 {
		recurrence.SpecificDates = make([]taskdomain.Date, 0, len(dto.SpecificDates))
		for _, item := range dto.SpecificDates {
			parsed, err := taskdomain.ParseDate(item)
			if err != nil {
				return nil, err
			}
			recurrence.SpecificDates = append(recurrence.SpecificDates, parsed)
		}
	}

	return recurrence, nil
}

func newRecurrenceDTO(recurrence *taskdomain.Recurrence) *recurrenceDTO {
	if recurrence == nil {
		return nil
	}

	dto := &recurrenceDTO{
		Type:           recurrence.Type,
		EveryNDays:     recurrence.EveryNDays,
		DayOfMonth:     recurrence.DayOfMonth,
		MonthDayParity: recurrence.MonthDayParity,
	}

	if recurrence.StartsOn != nil {
		value := recurrence.StartsOn.String()
		dto.StartsOn = &value
	}

	if len(recurrence.SpecificDates) > 0 {
		dto.SpecificDates = make([]string, 0, len(recurrence.SpecificDates))
		for _, item := range recurrence.SpecificDates {
			dto.SpecificDates = append(dto.SpecificDates, item.String())
		}
	}

	return dto
}
