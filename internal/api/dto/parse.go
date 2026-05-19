package dto

import (
	"fmt"
	"strings"
	"time"

	"SubscriptionService/internal/core/date"

	"github.com/google/uuid"
)

// ParseOptionalUUID парсит UUID из query/form (строка).
func ParseOptionalUUID(raw string) (*uuid.UUID, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid UUID %q: %w", raw, err)
	}
	return &id, nil
}

// ParseOptionalMonthYearStart парсит MM-YYYY в начало месяца (для from / start_date).
func ParseOptionalMonthYearStart(raw string) (*time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	t, err := date.ParseMonthYear(raw)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// ParseOptionalMonthYearEnd парсит MM-YYYY в конец месяца (для to / end_date).
func ParseOptionalMonthYearEnd(raw string) (*time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	t, err := date.ParseMonthYear(raw)
	if err != nil {
		return nil, err
	}
	end := date.EndOfMonth(t)
	return &end, nil
}
