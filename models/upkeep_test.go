package models

import (
	"testing"

	"go.laravel.com/date"
)

func TestNextAfter(t *testing.T) {
	november := int64(11)
	april, october := int64(4), int64(10)
	tests := []struct {
		name   string
		upkeep Upkeep
		done   string
		next   string
	}{
		{"months", Upkeep{Every: 3, Unit: "months"}, "2026-11-30", "2027-02-28"},
		{"weeks", Upkeep{Every: 2, Unit: "weeks"}, "2026-12-25", "2027-01-08"},
		{"on time", Upkeep{Every: 1, Unit: "years", Month: &november}, "2026-11-08", "2027-11-01"},
		{"a little early", Upkeep{Every: 1, Unit: "years", Month: &november}, "2026-10-25", "2027-11-01"},
		{"late, into the new year", Upkeep{Every: 1, Unit: "years", Month: &november}, "2027-01-10", "2027-11-01"},
		{"in season", Upkeep{Every: 1, Unit: "weeks", FromMonth: &april, ToMonth: &october}, "2026-06-01", "2026-06-08"},
		{"past the season", Upkeep{Every: 1, Unit: "weeks", FromMonth: &april, ToMonth: &october}, "2026-10-28", "2027-04-01"},
		{"before the season", Upkeep{Every: 1, Unit: "weeks", FromMonth: &april, ToMonth: &october}, "2027-01-05", "2027-04-01"},
		{"a winter season", Upkeep{Every: 1, Unit: "months", FromMonth: &october, ToMonth: &april}, "2026-12-15", "2027-01-15"},
		{"past a winter season", Upkeep{Every: 1, Unit: "months", FromMonth: &october, ToMonth: &april}, "2027-04-20", "2027-10-01"},
		{"every other year", Upkeep{Every: 2, Unit: "years", Month: &november}, "2026-11-08", "2028-11-01"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			done, err := date.Parse(test.done)
			if err != nil {
				t.Fatal(err)
			}
			if next := test.upkeep.NextAfter(done).String(); next != test.next {
				t.Errorf("done %s, next due %s; want %s", test.done, next, test.next)
			}
		})
	}
}
