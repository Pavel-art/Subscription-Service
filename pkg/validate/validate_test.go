package validate

import (
	"encoding/json"
	"testing"
	"time"

	"SubscriptionService/internal/api/dto"
	"SubscriptionService/internal/core/date"
)

func TestStruct_CreateValid(t *testing.T) {
	var req dto.CreateSubscriptionRequest
	if err := json.Unmarshal([]byte(`{
		"service_name": "Yandex Plus",
		"price": 400,
		"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
		"start_date": "07-2025",
		"end_date": "12-2025"
	}`), &req); err != nil {
		t.Fatal(err)
	}
	if err := Struct(req); err != nil {
		t.Fatal(err)
	}
}

func TestStruct_CreateEndBeforeStart(t *testing.T) {
	var req dto.CreateSubscriptionRequest
	_ = json.Unmarshal([]byte(`{
		"service_name": "Test",
		"price": 100,
		"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
		"start_date": "07-2025",
		"end_date": "01-2025"
	}`), &req)
	if err := Struct(req); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestStruct_DateRangePair(t *testing.T) {
	err := Struct(dto.CostCalculationQueryRequest{
		From: "06-2025",
		To:   "01-2025",
	})
	if err == nil {
		t.Fatal("expected validation error")
	}
}

func TestStruct_CreateSpecExample(t *testing.T) {
	raw := `{
		"service_name": "Yandex Plus",
		"price": 400,
		"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
		"start_date": "07-2025"
	}`
	var req dto.CreateSubscriptionRequest
	if err := json.Unmarshal([]byte(raw), &req); err != nil {
		t.Fatal(err)
	}
	if req.StartDate.Time().Month() != 7 || req.StartDate.Time().Year() != 2025 {
		t.Fatalf("start_date parse failed: %v", req.StartDate.Time())
	}
	if err := Struct(req); err != nil {
		t.Fatal(err)
	}
}

func TestMonthYearFormat(t *testing.T) {
	m := date.NewMonthYearFromTime(reqStartJuly2025())
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `"07-2025"` {
		t.Fatalf("got %s", b)
	}
}

func reqStartJuly2025() time.Time {
	t, _ := date.ParseMonthYear("07-2025")
	return t
}
