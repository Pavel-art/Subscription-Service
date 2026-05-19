package models

import (
	"encoding/json"
	"time"

	"SubscriptionService/internal/core/date"

	"github.com/google/uuid"
)

type subscriptionAPI struct {
	Id          uuid.UUID `json:"id"`
	ServiceName string    `json:"service_name"`
	Price       int64     `json:"price"`
	UserId      uuid.UUID `json:"user_id"`
	StartDate   string    `json:"start_date"`
	EndDate     *string   `json:"end_date,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// MarshalJSON сериализует даты подписки в формате MM-YYYY.
func (s Subscription) MarshalJSON() ([]byte, error) {
	out := subscriptionAPI{
		Id:          s.Id,
		ServiceName: s.ServiceName,
		Price:       s.Price,
		UserId:      s.UserId,
		StartDate:   date.FormatMonthYear(s.StartDate),
		CreatedAt:   s.CreatedAt,
		UpdatedAt:   s.UpdatedAt,
	}
	if s.EndDate != nil && !s.EndDate.IsZero() {
		formatted := date.FormatMonthYear(*s.EndDate)
		out.EndDate = &formatted
	}
	return json.Marshal(out)
}
