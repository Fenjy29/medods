package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		INSERT INTO tasks (
			title, description, status, scheduled_for, source_task_id,
			recurrence_type, recurrence_every_n_days, recurrence_day_of_month,
			recurrence_specific_dates, recurrence_month_day_parity, recurrence_starts_on,
			created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9::jsonb, $10, $11, $12, $13)
		RETURNING id, title, description, status, scheduled_for, source_task_id,
			recurrence_type, recurrence_every_n_days, recurrence_day_of_month,
			recurrence_specific_dates, recurrence_month_day_parity, recurrence_starts_on,
			created_at, updated_at
	`

	args, err := buildMutationArgs(task)
	if err != nil {
		return nil, err
	}

	row := r.pool.QueryRow(ctx, query, args...)
	created, err := scanTask(row)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (r *Repository) CreateOccurrence(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		INSERT INTO tasks (
			title, description, status, scheduled_for, source_task_id,
			recurrence_type, recurrence_every_n_days, recurrence_day_of_month,
			recurrence_specific_dates, recurrence_month_day_parity, recurrence_starts_on,
			created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, NULL, NULL, NULL, '[]'::jsonb, NULL, NULL, $6, $7)
		ON CONFLICT (source_task_id, scheduled_for)
		DO UPDATE SET updated_at = tasks.updated_at
		RETURNING id, title, description, status, scheduled_for, source_task_id,
			recurrence_type, recurrence_every_n_days, recurrence_day_of_month,
			recurrence_specific_dates, recurrence_month_day_parity, recurrence_starts_on,
			created_at, updated_at
	`

	var scheduledFor any
	if task.ScheduledFor != nil {
		scheduledFor = task.ScheduledFor.Time
	}

	row := r.pool.QueryRow(ctx, query,
		task.Title,
		task.Description,
		task.Status,
		scheduledFor,
		task.SourceTaskID,
		task.CreatedAt,
		task.UpdatedAt,
	)
	created, err := scanTask(row)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, scheduled_for, source_task_id,
			recurrence_type, recurrence_every_n_days, recurrence_day_of_month,
			recurrence_specific_dates, recurrence_month_day_parity, recurrence_starts_on,
			created_at, updated_at
		FROM tasks
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)
	found, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return found, nil
}

func (r *Repository) GetOccurrenceBySourceAndDate(ctx context.Context, sourceTaskID int64, scheduledFor taskdomain.Date) (*taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, scheduled_for, source_task_id,
			recurrence_type, recurrence_every_n_days, recurrence_day_of_month,
			recurrence_specific_dates, recurrence_month_day_parity, recurrence_starts_on,
			created_at, updated_at
		FROM tasks
		WHERE source_task_id = $1 AND scheduled_for = $2
	`

	row := r.pool.QueryRow(ctx, query, sourceTaskID, scheduledFor.Time)
	found, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return found, nil
}

func (r *Repository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		UPDATE tasks
		SET title = $1,
			description = $2,
			status = $3,
			recurrence_type = $4,
			recurrence_every_n_days = $5,
			recurrence_day_of_month = $6,
			recurrence_specific_dates = $7::jsonb,
			recurrence_month_day_parity = $8,
			recurrence_starts_on = $9,
			updated_at = $10
		WHERE id = $11
		RETURNING id, title, description, status, scheduled_for, source_task_id,
			recurrence_type, recurrence_every_n_days, recurrence_day_of_month,
			recurrence_specific_dates, recurrence_month_day_parity, recurrence_starts_on,
			created_at, updated_at
	`

	args, err := buildMutationArgs(task)
	if err != nil {
		return nil, err
	}

	row := r.pool.QueryRow(ctx, query,
		task.Title,
		task.Description,
		task.Status,
		args[5],
		args[6],
		args[7],
		args[8],
		args[9],
		args[10],
		task.UpdatedAt,
		task.ID,
	)
	updated, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return updated, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM tasks WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return taskdomain.ErrNotFound
	}

	return nil
}

func (r *Repository) List(ctx context.Context) ([]taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, scheduled_for, source_task_id,
			recurrence_type, recurrence_every_n_days, recurrence_day_of_month,
			recurrence_specific_dates, recurrence_month_day_parity, recurrence_starts_on,
			created_at, updated_at
		FROM tasks
		WHERE source_task_id IS NULL
		ORDER BY id DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]taskdomain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, *task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (r *Repository) ListForDate(ctx context.Context, date taskdomain.Date) ([]taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, scheduled_for, source_task_id,
			recurrence_type, recurrence_every_n_days, recurrence_day_of_month,
			recurrence_specific_dates, recurrence_month_day_parity, recurrence_starts_on,
			created_at, updated_at
		FROM tasks
		WHERE
			(source_task_id IS NULL AND recurrence_type IS NULL)
			OR scheduled_for = $1
		ORDER BY id DESC
	`

	rows, err := r.pool.Query(ctx, query, date.Time)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]taskdomain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, *task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (r *Repository) ListRecurringTemplates(ctx context.Context) ([]taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, scheduled_for, source_task_id,
			recurrence_type, recurrence_every_n_days, recurrence_day_of_month,
			recurrence_specific_dates, recurrence_month_day_parity, recurrence_starts_on,
			created_at, updated_at
		FROM tasks
		WHERE source_task_id IS NULL AND recurrence_type IS NOT NULL
		ORDER BY id DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]taskdomain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, *task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task               taskdomain.Task
		status             string
		scheduledFor       *time.Time
		sourceTaskID       *int64
		recurrenceType     *string
		recurrenceEveryN   *int32
		recurrenceDay      *int32
		recurrenceDatesRaw []byte
		recurrenceParity   *string
		recurrenceStartsOn *time.Time
	)

	if err := scanner.Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&status,
		&scheduledFor,
		&sourceTaskID,
		&recurrenceType,
		&recurrenceEveryN,
		&recurrenceDay,
		&recurrenceDatesRaw,
		&recurrenceParity,
		&recurrenceStartsOn,
		&task.CreatedAt,
		&task.UpdatedAt,
	); err != nil {
		return nil, err
	}

	task.Status = taskdomain.Status(status)
	task.SourceTaskID = sourceTaskID

	if scheduledFor != nil {
		date := taskdomain.NewDate(*scheduledFor)
		task.ScheduledFor = &date
	}

	recurrence, err := parseRecurrence(recurrenceType, recurrenceEveryN, recurrenceDay, recurrenceDatesRaw, recurrenceParity, recurrenceStartsOn)
	if err != nil {
		return nil, err
	}
	task.Recurrence = recurrence

	return &task, nil
}

func buildMutationArgs(task *taskdomain.Task) ([]any, error) {
	var scheduledFor any
	if task.ScheduledFor != nil {
		scheduledFor = task.ScheduledFor.Time
	}

	var recurrenceType any
	var recurrenceEveryNDays any
	var recurrenceDayOfMonth any
	recurrenceSpecificDates := "[]"
	var recurrenceMonthDayParity any
	var recurrenceStartsOn any

	if task.Recurrence != nil {
		recurrenceType = string(task.Recurrence.Type)
		if task.Recurrence.EveryNDays > 0 {
			recurrenceEveryNDays = task.Recurrence.EveryNDays
		}
		if task.Recurrence.DayOfMonth > 0 {
			recurrenceDayOfMonth = task.Recurrence.DayOfMonth
		}
		if len(task.Recurrence.SpecificDates) > 0 {
			formatted := make([]string, 0, len(task.Recurrence.SpecificDates))
			for _, item := range task.Recurrence.SpecificDates {
				formatted = append(formatted, item.String())
			}
			payload, err := json.Marshal(formatted)
			if err != nil {
				return nil, err
			}
			recurrenceSpecificDates = string(payload)
		}
		if task.Recurrence.MonthDayParity != "" {
			recurrenceMonthDayParity = string(task.Recurrence.MonthDayParity)
		}
		if task.Recurrence.StartsOn != nil {
			recurrenceStartsOn = task.Recurrence.StartsOn.Time
		}
	}

	return []any{
		task.Title,
		task.Description,
		task.Status,
		scheduledFor,
		task.SourceTaskID,
		recurrenceType,
		recurrenceEveryNDays,
		recurrenceDayOfMonth,
		recurrenceSpecificDates,
		recurrenceMonthDayParity,
		recurrenceStartsOn,
		task.CreatedAt,
		task.UpdatedAt,
	}, nil
}

func parseRecurrence(
	recurrenceType *string,
	recurrenceEveryN *int32,
	recurrenceDay *int32,
	recurrenceDatesRaw []byte,
	recurrenceParity *string,
	recurrenceStartsOn *time.Time,
) (*taskdomain.Recurrence, error) {
	if recurrenceType == nil || *recurrenceType == "" {
		return nil, nil
	}

	recurrence := &taskdomain.Recurrence{
		Type: taskdomain.RecurrenceType(*recurrenceType),
	}

	if recurrenceEveryN != nil {
		recurrence.EveryNDays = int(*recurrenceEveryN)
	}
	if recurrenceDay != nil {
		recurrence.DayOfMonth = int(*recurrenceDay)
	}
	if recurrenceParity != nil {
		recurrence.MonthDayParity = taskdomain.MonthDayParity(*recurrenceParity)
	}
	if recurrenceStartsOn != nil {
		date := taskdomain.NewDate(*recurrenceStartsOn)
		recurrence.StartsOn = &date
	}
	if len(recurrenceDatesRaw) > 0 {
		var rawDates []string
		if err := json.Unmarshal(recurrenceDatesRaw, &rawDates); err != nil {
			return nil, fmt.Errorf("decode recurrence_specific_dates: %w", err)
		}
		recurrence.SpecificDates = make([]taskdomain.Date, 0, len(rawDates))
		for _, item := range rawDates {
			parsed, err := taskdomain.ParseDate(item)
			if err != nil {
				return nil, fmt.Errorf("decode recurrence_specific_dates: %w", err)
			}
			recurrence.SpecificDates = append(recurrence.SpecificDates, parsed)
		}
	}

	return recurrence, nil
}
