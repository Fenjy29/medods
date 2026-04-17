package task

import (
	"context"
	"testing"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

func TestListCreatesOccurrenceForMatchingDate(t *testing.T) {
	date := mustDate(t, "2026-04-18")
	now := time.Date(2026, 4, 17, 9, 0, 0, 0, time.UTC)
	templateID := int64(10)

	repo := &inMemoryRepo{
		listForDateResult: []taskdomain.Task{},
		templates: []taskdomain.Task{
			{
				ID:     templateID,
				Title:  "Call patients",
				Status: taskdomain.StatusNew,
				Recurrence: &taskdomain.Recurrence{
					Type:       taskdomain.RecurrenceDaily,
					EveryNDays: 1,
					StartsOn:   ptrDate(date),
				},
			},
		},
	}

	service := NewService(repo)
	service.now = func() time.Time { return now }

	tasks, err := service.List(context.Background(), ListInput{OnDate: &date})
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}

	if len(repo.createdOccurrences) != 1 {
		t.Fatalf("expected 1 occurrence to be created, got %d", len(repo.createdOccurrences))
	}

	occurrence := repo.createdOccurrences[0]
	if occurrence.SourceTaskID == nil || *occurrence.SourceTaskID != templateID {
		t.Fatalf("unexpected source task id: %+v", occurrence.SourceTaskID)
	}
	if occurrence.ScheduledFor == nil || occurrence.ScheduledFor.String() != "2026-04-18" {
		t.Fatalf("unexpected scheduled date: %+v", occurrence.ScheduledFor)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected list to return created occurrence, got %d items", len(tasks))
	}
}

func TestValidateCreateInputRejectsRecurringDoneTask(t *testing.T) {
	_, err := validateCreateInput(CreateInput{
		Title:  "Inventory",
		Status: taskdomain.StatusDone,
		Recurrence: &taskdomain.Recurrence{
			Type:       taskdomain.RecurrenceDaily,
			EveryNDays: 2,
		},
	}, time.Date(2026, 4, 17, 0, 0, 0, 0, time.UTC))
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}
}

func TestNormalizeSpecificDatesDeduplicatesAndSorts(t *testing.T) {
	result := taskdomain.NormalizeSpecificDates([]taskdomain.Date{
		mustDate(t, "2026-04-21"),
		mustDate(t, "2026-04-19"),
		mustDate(t, "2026-04-21"),
	})

	if len(result) != 2 {
		t.Fatalf("expected 2 dates, got %d", len(result))
	}
	if result[0].String() != "2026-04-19" || result[1].String() != "2026-04-21" {
		t.Fatalf("unexpected order: %v, %v", result[0], result[1])
	}
}

type inMemoryRepo struct {
	items              []taskdomain.Task
	templates          []taskdomain.Task
	listForDateResult  []taskdomain.Task
	createdOccurrences []taskdomain.Task
}

func (r *inMemoryRepo) Create(_ context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	task.ID = int64(len(r.items) + len(r.templates) + 1)
	created := *task
	r.items = append(r.items, created)
	return &created, nil
}

func (r *inMemoryRepo) CreateOccurrence(_ context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	task.ID = int64(len(r.createdOccurrences) + 100)
	created := *task
	r.createdOccurrences = append(r.createdOccurrences, created)
	r.listForDateResult = append(r.listForDateResult, created)
	return &created, nil
}

func (r *inMemoryRepo) GetByID(_ context.Context, id int64) (*taskdomain.Task, error) {
	for i := range r.items {
		if r.items[i].ID == id {
			return &r.items[i], nil
		}
	}
	for i := range r.templates {
		if r.templates[i].ID == id {
			return &r.templates[i], nil
		}
	}
	for i := range r.createdOccurrences {
		if r.createdOccurrences[i].ID == id {
			return &r.createdOccurrences[i], nil
		}
	}
	return nil, taskdomain.ErrNotFound
}

func (r *inMemoryRepo) GetOccurrenceBySourceAndDate(_ context.Context, sourceTaskID int64, scheduledFor taskdomain.Date) (*taskdomain.Task, error) {
	for i := range r.createdOccurrences {
		item := &r.createdOccurrences[i]
		if item.SourceTaskID != nil && *item.SourceTaskID == sourceTaskID && item.ScheduledFor != nil && item.ScheduledFor.String() == scheduledFor.String() {
			return item, nil
		}
	}
	return nil, taskdomain.ErrNotFound
}

func (r *inMemoryRepo) Update(_ context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	return task, nil
}

func (r *inMemoryRepo) Delete(_ context.Context, _ int64) error {
	return nil
}

func (r *inMemoryRepo) List(_ context.Context) ([]taskdomain.Task, error) {
	return append([]taskdomain.Task(nil), r.items...), nil
}

func (r *inMemoryRepo) ListForDate(_ context.Context, _ taskdomain.Date) ([]taskdomain.Task, error) {
	return append([]taskdomain.Task(nil), r.listForDateResult...), nil
}

func (r *inMemoryRepo) ListRecurringTemplates(_ context.Context) ([]taskdomain.Task, error) {
	return append([]taskdomain.Task(nil), r.templates...), nil
}

func mustDate(t *testing.T, raw string) taskdomain.Date {
	t.Helper()

	date, err := taskdomain.ParseDate(raw)
	if err != nil {
		t.Fatalf("ParseDate(%q) failed: %v", raw, err)
	}

	return date
}

func ptrDate(value taskdomain.Date) *taskdomain.Date {
	return &value
}

var _ Repository = (*inMemoryRepo)(nil)
