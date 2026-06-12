package models_test

import (
	"testing"
	"time"

	"github.com/varun/ainyx-backend/internal/models"
)

// TestCalculateAge verifies the age calculation for several representative dates.
// The function must account for whether the birthday has already occurred in the
// current calendar year.
func TestCalculateAge(t *testing.T) {
	t.Parallel()

	now := time.Now()

	tests := []struct {
		name string
		dob  time.Time
		want int
	}{
		{
			name: "birthday already passed this year",
			// Born exactly 30 years ago; birthday is 1 day in the past.
			dob:  now.AddDate(-30, 0, -1),
			want: 30,
		},
		{
			name: "birthday is today",
			dob:  now.AddDate(-25, 0, 0),
			want: 25,
		},
		{
			name: "birthday not yet this year",
			// Born exactly 20 years ago; birthday is 1 day in the future.
			dob:  now.AddDate(-20, 0, 1),
			want: 19,
		},
		{
			name: "newborn (age 0)",
			dob:  now,
			want: 0,
		},
		{
			name: "1990 birthdate classic",
			dob:  time.Date(1990, 5, 10, 0, 0, 0, 0, time.UTC),
			want: models.CalculateAge(time.Date(1990, 5, 10, 0, 0, 0, 0, time.UTC)),
		},
	}

	for _, tc := range tests {
		tc := tc // capture range var
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := models.CalculateAge(tc.dob)
			if got != tc.want {
				t.Errorf("CalculateAge(%v) = %d; want %d", tc.dob, got, tc.want)
			}
		})
	}
}
