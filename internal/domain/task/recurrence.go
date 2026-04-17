package task

import (
	"encoding/json"
	"fmt"
	"slices"
	"time"
)

const dateLayout = "2006-01-02"

type Date struct {
	time.Time
}

func ParseDate(raw string) (Date, error) {
	parsed, err := time.Parse(dateLayout, raw)
	if err != nil {
		return Date{}, fmt.Errorf("invalid date %q: expected YYYY-MM-DD", raw)
	}

	return NewDate(parsed), nil
}

func NewDate(value time.Time) Date {
	return Date{
		Time: time.Date(value.UTC().Year(), value.UTC().Month(), value.UTC().Day(), 0, 0, 0, 0, time.UTC),
	}
}

func (d Date) String() string {
	return d.Time.Format(dateLayout)
}

func (d Date) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.String())
}

func (d *Date) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	parsed, err := ParseDate(raw)
	if err != nil {
		return err
	}

	*d = parsed
	return nil
}

type RecurrenceType string

const (
	RecurrenceNone          RecurrenceType = "none"
	RecurrenceDaily         RecurrenceType = "daily"
	RecurrenceMonthly       RecurrenceType = "monthly"
	RecurrenceSpecificDates RecurrenceType = "specific_dates"
	RecurrenceMonthParity   RecurrenceType = "month_day_parity"
)

func (t RecurrenceType) Valid() bool {
	switch t {
	case RecurrenceNone, RecurrenceDaily, RecurrenceMonthly, RecurrenceSpecificDates, RecurrenceMonthParity:
		return true
	default:
		return false
	}
}

type MonthDayParity string

const (
	MonthDayParityOdd  MonthDayParity = "odd"
	MonthDayParityEven MonthDayParity = "even"
)

func (p MonthDayParity) Valid() bool {
	switch p {
	case MonthDayParityOdd, MonthDayParityEven:
		return true
	default:
		return false
	}
}

type Recurrence struct {
	Type           RecurrenceType `json:"type"`
	EveryNDays     int            `json:"every_n_days,omitempty"`
	DayOfMonth     int            `json:"day_of_month,omitempty"`
	SpecificDates  []Date         `json:"specific_dates,omitempty"`
	MonthDayParity MonthDayParity `json:"month_day_parity,omitempty"`
	StartsOn       *Date          `json:"starts_on,omitempty"`
}

func (r Recurrence) Matches(date Date) bool {
	switch r.Type {
	case RecurrenceDaily:
		if r.StartsOn == nil || date.Time.Before(r.StartsOn.Time) || r.EveryNDays <= 0 {
			return false
		}

		diffDays := int(date.Time.Sub(r.StartsOn.Time).Hours() / 24)
		return diffDays%r.EveryNDays == 0
	case RecurrenceMonthly:
		if r.StartsOn == nil || date.Time.Before(r.StartsOn.Time) {
			return false
		}

		return date.Time.Day() == r.DayOfMonth
	case RecurrenceSpecificDates:
		for _, item := range r.SpecificDates {
			if item.Time.Equal(date.Time) {
				return true
			}
		}

		return false
	case RecurrenceMonthParity:
		if r.StartsOn == nil || date.Time.Before(r.StartsOn.Time) {
			return false
		}

		day := date.Time.Day()
		if r.MonthDayParity == MonthDayParityEven {
			return day%2 == 0
		}

		return day%2 == 1
	default:
		return false
	}
}

func NormalizeSpecificDates(items []Date) []Date {
	if len(items) == 0 {
		return nil
	}

	unique := make(map[string]Date, len(items))
	for _, item := range items {
		normalized := NewDate(item.Time)
		unique[normalized.String()] = normalized
	}

	result := make([]Date, 0, len(unique))
	for _, item := range unique {
		result = append(result, item)
	}

	slices.SortFunc(result, func(a, b Date) int {
		switch {
		case a.Time.Before(b.Time):
			return -1
		case a.Time.After(b.Time):
			return 1
		default:
			return 0
		}
	})

	return result
}
