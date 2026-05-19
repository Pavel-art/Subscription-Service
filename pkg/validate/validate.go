package validate

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"SubscriptionService/internal/api/dto"
	"SubscriptionService/internal/core/date"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

var v *validator.Validate

func init() {
	v = validator.New()
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "" || name == "-" {
			name = strings.SplitN(fld.Tag.Get("form"), ",", 2)[0]
		}
		if name == "" || name == "-" {
			name = fld.Name
		}
		return name
	})
	_ = v.RegisterValidation("uuid_not_nil", validateUUIDNotNil)
	_ = v.RegisterValidation("month_year", validateMonthYear)

	v.RegisterStructValidation(validateCreateSubscription, dto.CreateSubscriptionRequest{})
	v.RegisterStructValidation(validateUpdateSubscription, dto.UpdateSubscriptionRequest{})
	v.RegisterStructValidation(validateCostQuery, dto.CostCalculationQueryRequest{})
}

// Struct валидирует структуру с тегами validate.
func Struct(s any) error {
	if err := v.Struct(s); err != nil {
		var verrs validator.ValidationErrors
		if errors.As(err, &verrs) {
			return formatValidationErrors(verrs)
		}
		return err
	}
	return nil
}

func formatValidationErrors(errs validator.ValidationErrors) error {
	msgs := make([]string, 0, len(errs))
	for _, e := range errs {
		msgs = append(msgs, fmt.Sprintf("%s: %s", e.Field(), validationMessage(e)))
	}
	return fmt.Errorf("%s", strings.Join(msgs, "; "))
}

func validationMessage(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return "is required"
	case "min":
		return fmt.Sprintf("must be at least %s", e.Param())
	case "max":
		return fmt.Sprintf("must be at most %s", e.Param())
	case "uuid":
		return "must be a valid UUID"
	case "uuid_not_nil":
		return "must be a non-empty UUID"
	case "month_year":
		return "must be in MM-YYYY format (e.g. 07-2025)"
	case "end_after_start":
		return "must be after start_date"
	case "date_range":
		return "from must not be after to"
	default:
		return "is invalid"
	}
}

func validateUUIDNotNil(fl validator.FieldLevel) bool {
	id, ok := fl.Field().Interface().(uuid.UUID)
	if !ok {
		return false
	}
	return id != uuid.Nil
}

func validateMonthYear(fl validator.FieldLevel) bool {
	s, ok := fl.Field().Interface().(string)
	if !ok || strings.TrimSpace(s) == "" {
		return true
	}
	_, err := date.ParseMonthYear(s)
	return err == nil
}

func validateCreateSubscription(sl validator.StructLevel) {
	s := sl.Current().Interface().(dto.CreateSubscriptionRequest)
	if s.EndDate == nil || s.EndDate.IsZero() {
		return
	}
	if s.EndDate.Time().Before(s.StartDate.Time()) {
		sl.ReportError(reflect.ValueOf(s.EndDate), "end_date", "EndDate", "end_after_start", "")
	}
}

func validateUpdateSubscription(sl validator.StructLevel) {
	s := sl.Current().Interface().(dto.UpdateSubscriptionRequest)
	start := s.StartDate
	end := s.EndDate
	if start == nil || start.IsZero() || end == nil || end.IsZero() {
		return
	}
	if end.Time().Before(start.Time()) {
		sl.ReportError(reflect.ValueOf(end), "end_date", "EndDate", "end_after_start", "")
	}
}

func validateCostQuery(sl validator.StructLevel) {
	s := sl.Current().Interface().(dto.CostCalculationQueryRequest)
	if strings.TrimSpace(s.From) == "" || strings.TrimSpace(s.To) == "" {
		return
	}
	from, err1 := date.ParseMonthYear(s.From)
	to, err2 := date.ParseMonthYear(s.To)
	if err1 != nil || err2 != nil {
		return
	}
	if from.After(to) {
		sl.ReportError(reflect.ValueOf(s.From), "from", "From", "date_range", "")
	}
}
