package dto

import (
	"SubscriptionService/internal/core/date"

	"github.com/google/uuid"
)

type CreateSubscriptionRequest struct {
	ServiceName string          `json:"service_name" binding:"required" validate:"required,min=2,max=100"`
	Price       int64           `json:"price" binding:"required" validate:"required,min=1"`
	UserID      uuid.UUID       `json:"user_id" binding:"required" validate:"required,uuid_not_nil"`
	StartDate   date.MonthYear  `json:"start_date" binding:"required" validate:"required"`
	EndDate     *date.MonthYear `json:"end_date,omitempty" validate:"omitempty"`
}

type UpdateSubscriptionRequest struct {
	ServiceName *string         `json:"service_name,omitempty" validate:"omitempty,min=2,max=100"`
	Price       *int64          `json:"price,omitempty" validate:"omitempty,min=1"`
	StartDate   *date.MonthYear `json:"start_date,omitempty"`
	EndDate     *date.MonthYear `json:"end_date,omitempty"`
}

type ListSubscriptionsQuery struct {
	Page        int64  `form:"page" validate:"omitempty,min=1"`
	PageSize    int64  `form:"page_size" validate:"omitempty,min=1,max=100"`
	UserID      string `form:"user_id" validate:"omitempty,uuid"`
	ServiceName string `form:"service_name" validate:"omitempty,min=2,max=100"`
}

type CostCalculationQueryRequest struct {
	UserID         string `form:"user_id" validate:"omitempty,uuid"`
	SubscriptionID string `form:"subscription_id" validate:"omitempty,uuid"`
	ServiceName    string `form:"service_name" validate:"omitempty,min=2,max=100"`
	From           string `form:"from" validate:"omitempty,month_year"`
	To             string `form:"to" validate:"omitempty,month_year"`
}
