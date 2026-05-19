package date

import (
	"encoding/json"
	"testing"
	"time"
)

func TestParseMonthYear(t *testing.T) {
	tm, err := ParseMonthYear("07-2025")
	if err != nil {
		t.Fatal(err)
	}
	if tm.Year() != 2025 || tm.Month() != time.July || tm.Day() != 1 {
		t.Fatalf("got %v", tm)
	}
}

func TestFormatMonthYear(t *testing.T) {
	tm := time.Date(2025, 7, 15, 0, 0, 0, 0, time.UTC)
	if got := FormatMonthYear(tm); got != "07-2025" {
		t.Fatalf("got %q", got)
	}
}

func TestMonthYear_JSONRoundTrip(t *testing.T) {
	raw := `"07-2025"`
	var m MonthYear
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != raw {
		t.Fatalf("got %s", out)
	}
}

func TestEndOfMonth(t *testing.T) {
	start, _ := ParseMonthYear("02-2024")
	end := EndOfMonth(start)
	if end.Day() != 29 || end.Month() != time.February {
		t.Fatalf("got %v", end)
	}
}
