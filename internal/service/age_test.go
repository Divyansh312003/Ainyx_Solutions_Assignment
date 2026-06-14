package service

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {
	tests := []struct {
		name string
		dob  time.Time
		asOf time.Time
		want int
	}{
		{
			name: "birthday already passed",
			dob:  time.Date(1990, 5, 10, 0, 0, 0, 0, time.UTC),
			asOf: time.Date(2026, 6, 13, 0, 0, 0, 0, time.UTC),
			want: 36,
		},
		{
			name: "birthday still upcoming",
			dob:  time.Date(1990, 12, 10, 0, 0, 0, 0, time.UTC),
			asOf: time.Date(2026, 6, 13, 0, 0, 0, 0, time.UTC),
			want: 35,
		},
		{
			name: "birthday today",
			dob:  time.Date(1990, 6, 13, 0, 0, 0, 0, time.UTC),
			asOf: time.Date(2026, 6, 13, 0, 0, 0, 0, time.UTC),
			want: 36,
		},
		{
			name: "leap day before normalized birthday",
			dob:  time.Date(2000, 2, 29, 0, 0, 0, 0, time.UTC),
			asOf: time.Date(2025, 2, 28, 0, 0, 0, 0, time.UTC),
			want: 24,
		},
		{
			name: "leap day on normalized birthday",
			dob:  time.Date(2000, 2, 29, 0, 0, 0, 0, time.UTC),
			asOf: time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC),
			want: 25,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CalculateAge(tt.dob, tt.asOf); got != tt.want {
				t.Fatalf("CalculateAge() = %d, want %d", got, tt.want)
			}
		})
	}
}
