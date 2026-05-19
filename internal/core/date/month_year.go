package date

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// LayoutMonthYear — формат «месяц-год» из ТЗ: MM-YYYY (например 07-2025).
const LayoutMonthYear = "01-2006"

// ParseMonthYear парсит строку MM-YYYY в первый день месяца (UTC).
func ParseMonthYear(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, fmt.Errorf("empty month-year")
	}
	t, err := time.ParseInLocation(LayoutMonthYear, s, time.UTC)
	if err != nil {
		return time.Time{}, fmt.Errorf("expected MM-YYYY (e.g. 07-2025): %w", err)
	}
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC), nil
}

// FormatMonthYear форматирует дату как MM-YYYY.
func FormatMonthYear(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return fmt.Sprintf("%02d-%d", int(t.Month()), t.Year())
}

// EndOfMonth возвращает последний момент календарного месяца для даты t.
func EndOfMonth(t time.Time) time.Time {
	y, m, _ := t.Date()
	// День 0 следующего месяца = последний день текущего
	lastDay := time.Date(y, m+1, 0, 0, 0, 0, 0, time.UTC)
	return time.Date(lastDay.Year(), lastDay.Month(), lastDay.Day(), 23, 59, 59, 0, time.UTC)
}

// MonthYear — дата «месяц и год» для JSON API (MM-YYYY).
type MonthYear struct {
	time time.Time
}

// NewMonthYearFromTime создаёт MonthYear из time.Time (нормализует к первому дню месяца).
func NewMonthYearFromTime(t time.Time) MonthYear {
	if t.IsZero() {
		return MonthYear{}
	}
	return MonthYear{time: time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)}
}

// Time возвращает первый день месяца (для start_date и хранения в БД).
func (m MonthYear) Time() time.Time {
	return m.time
}

// IsZero reports whether the month-year is unset.
func (m MonthYear) IsZero() bool {
	return m.time.IsZero()
}

// UnmarshalJSON реализует формат "07-2025".
func (m *MonthYear) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	t, err := ParseMonthYear(s)
	if err != nil {
		return err
	}
	m.time = t
	return nil
}

// MarshalJSON сериализует в MM-YYYY.
func (m MonthYear) MarshalJSON() ([]byte, error) {
	if m.time.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(FormatMonthYear(m.time))
}

// EndTime возвращает конец месяца (для end_date при сохранении в БД).
func (m MonthYear) EndTime() time.Time {
	return EndOfMonth(m.time)
}
