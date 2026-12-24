package data

import (
	"reflect"
	"testing"
	"time"
)

func TestLastDaysEndToday(t *testing.T) {
	now := time.Date(2026, 12, 25, 1, 0, 0, 0, time.UTC)
	for phrase, want := range map[string]any{
		"last 7 days":  []any{"2026-12-19", "2026-12-25"},
		"Last 30 days": []any{"2026-11-26", "2026-12-25"},
		"this month":   "this month",
		"last month":   "last month",
	} {
		if got := withToday(phrase, now); !reflect.DeepEqual(got, want) {
			t.Errorf("%s = %v, want %v", phrase, got, want)
		}
	}
}

func TestDateRangePhraseInList(t *testing.T) {
	m := New(Settings{}, nil, nil)
	q, err := m.toCube(queryIn{Measures: []string{"transactions.omzet"},
		TimeDimensions: []timeIn{{Dimension: "transactions.waktu", DateRange: []any{"this month"}}},
		Filters:        []filterIn{{Member: "transactions.waktu", Operator: "inDateRange", Values: []string{"last 7 days"}}}})
	if err != nil || q.TimeDimensions[0].DateRange != "this month" || len(q.Filters[0].Values) != 2 {
		t.Errorf("query = %+v, %v", q, err)
	}
}
