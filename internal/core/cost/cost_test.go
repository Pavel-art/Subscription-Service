package cost

import (
	"testing"
	"time"
)

func TestOverlap(t *testing.T) {
	jan1 := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	mar31 := time.Date(2024, 3, 31, 0, 0, 0, 0, time.UTC)
	feb1 := time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)
	feb29 := time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC)

	t.Run("full overlap inside filter", func(t *testing.T) {
		start, end, ok := Overlap(jan1, &mar31, &feb1, &feb29)
		if !ok {
			t.Fatal("expected overlap")
		}
		if !start.Equal(feb1) || !end.Equal(feb29) {
			t.Fatalf("got %v - %v", start, end)
		}
	})

	t.Run("no overlap", func(t *testing.T) {
		apr1 := time.Date(2024, 4, 1, 0, 0, 0, 0, time.UTC)
		_, _, ok := Overlap(jan1, &mar31, &apr1, nil)
		if ok {
			t.Fatal("expected no overlap")
		}
	})

	t.Run("open ended subscription capped by filter to", func(t *testing.T) {
		dec31 := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)
		start, end, ok := Overlap(jan1, nil, nil, &dec31)
		if !ok {
			t.Fatal("expected overlap")
		}
		if !start.Equal(jan1) || !end.Equal(dec31) {
			t.Fatalf("got %v - %v", start, end)
		}
	})
}

func TestMonthsInclusive(t *testing.T) {
	tests := []struct {
		name  string
		start time.Time
		end   time.Time
		want  int64
	}{
		{
			name:  "single month",
			start: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
			end:   time.Date(2024, 1, 20, 0, 0, 0, 0, time.UTC),
			want:  1,
		},
		{
			name:  "three months",
			start: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			end:   time.Date(2024, 3, 31, 0, 0, 0, 0, time.UTC),
			want:  3,
		},
		{
			name:  "cross year",
			start: time.Date(2023, 11, 1, 0, 0, 0, 0, time.UTC),
			end:   time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC),
			want:  4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MonthsInclusive(tt.start, tt.end); got != tt.want {
				t.Errorf("MonthsInclusive() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSubscriptionTotalCost(t *testing.T) {
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2024, 3, 31, 0, 0, 0, 0, time.UTC)
	from := time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC)

	got := SubscriptionTotalCost(1000, start, &end, &from, &to)
	if got != 1000 {
		t.Errorf("got %d, want 1000 (1 month × 1000)", got)
	}

	gotFull := SubscriptionTotalCost(500, start, &end, nil, nil)
	if gotFull != 1500 {
		t.Errorf("got %d, want 1500 (3 months × 500)", gotFull)
	}
}
