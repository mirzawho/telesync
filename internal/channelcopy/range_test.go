package channelcopy

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/mirza/telesync/internal/rpc"
)

func TestMessageIDRangeUsesInclusiveBoundsAndSnapshot(t *testing.T) {
	end := 20
	r := Range{Kind: RangeMessageIDs, StartID: 10, EndID: &end}
	if err := r.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}

	for _, tc := range []struct {
		name       string
		id         int
		snapshotID int
		want       bool
	}{
		{name: "before start", id: 9, snapshotID: 30},
		{name: "inclusive start", id: 10, snapshotID: 30, want: true},
		{name: "inclusive end", id: 20, snapshotID: 30, want: true},
		{name: "after end", id: 21, snapshotID: 30},
		{name: "later than accepted snapshot", id: 15, snapshotID: 14},
	} {
		t.Run(tc.name, func(t *testing.T) {
			message := rpc.Message{ID: tc.id}
			if got := r.Contains(message, tc.snapshotID); got != tc.want {
				t.Fatalf("Contains(message %d, snapshot %d) = %v, want %v",
					tc.id, tc.snapshotID, got, tc.want)
			}
		})
	}
}

func TestMessageIDRangeWithoutEndUsesSnapshotAsInclusiveEnd(t *testing.T) {
	r := Range{Kind: RangeMessageIDs, StartID: 10}
	if err := r.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	for _, tc := range []struct {
		id   int
		want bool
	}{
		{id: 9},
		{id: 10, want: true},
		{id: 30, want: true},
		{id: 31},
	} {
		if got := r.Contains(rpc.Message{ID: tc.id}, 30); got != tc.want {
			t.Errorf("Contains(message %d, snapshot 30) = %v, want %v",
				tc.id, got, tc.want)
		}
	}
}

func TestMessageIDRangeRejectsEndBeforeStart(t *testing.T) {
	end := 9
	r := Range{Kind: RangeMessageIDs, StartID: 10, EndID: &end}
	if err := r.Validate(); err == nil {
		t.Fatal("range whose inclusive end is before its start was accepted")
	}
}

func TestDateRangeIncludesInstantsAtBothBoundaries(t *testing.T) {
	start, err := time.Parse(time.RFC3339, "2026-11-25T10:00:00+03:30")
	if err != nil {
		t.Fatal(err)
	}
	end, err := time.Parse(time.RFC3339, "2026-11-25T10:05:00+03:30")
	if err != nil {
		t.Fatal(err)
	}
	r := Range{Kind: RangeDates, StartAt: start, EndAt: &end}
	if err := r.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}

	for _, date := range []time.Time{
		start,
		start.Add(time.Minute),
		end,
	} {
		if !r.Contains(rpc.Message{ID: 50, Date: date}, 50) {
			t.Errorf("date %s is on or inside the inclusive range and must be included", date)
		}
	}
	if r.Contains(rpc.Message{ID: 51, Date: end}, 50) {
		t.Fatal("a message newer than the accepted snapshot must be excluded")
	}
}

func TestDateRangeWithoutEndUsesSnapshotAsInclusiveEnd(t *testing.T) {
	start, err := time.Parse(time.RFC3339, "2026-11-25T10:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	r := Range{Kind: RangeDates, StartAt: start}
	if err := r.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if !r.Contains(rpc.Message{ID: 50, Date: start}, 50) {
		t.Fatal("the inclusive start date must be included")
	}
	if !r.Contains(rpc.Message{ID: 50, Date: start.Add(time.Hour)}, 50) {
		t.Fatal("a later date must be included when no explicit end is supplied")
	}
	if r.Contains(rpc.Message{ID: 51, Date: start.Add(time.Hour)}, 50) {
		t.Fatal("a message newer than the accepted snapshot must be excluded")
	}
}

func TestDateRangeJSONRequiresAnExplicitTimezoneOffset(t *testing.T) {
	var r Range
	err := json.Unmarshal([]byte(`{
		"kind": "dates",
		"start_at": "2026-11-25T10:00:00",
		"end_at": "2026-11-25T11:00:00Z"
	}`), &r)
	if err == nil {
		t.Fatal("date range without an explicit timezone offset was accepted")
	}
}

func TestRangeJSONContainsOnlyTheSelectedVariantBounds(t *testing.T) {
	endID := 20
	endAt := time.Date(2026, time.November, 25, 11, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name string
		r    Range
		want []string
	}{
		{
			name: "message ids",
			r:    Range{Kind: RangeMessageIDs, StartID: 10, EndID: &endID},
			want: []string{"end_id", "kind", "start_id"},
		},
		{
			name: "dates",
			r: Range{
				Kind:    RangeDates,
				StartAt: time.Date(2026, time.November, 25, 10, 0, 0, 0, time.UTC),
				EndAt:   &endAt,
			},
			want: []string{"end_at", "kind", "start_at"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := json.Marshal(tc.r)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(data, &fields); err != nil {
				t.Fatalf("unmarshal marshaled range: %v", err)
			}
			if len(fields) != len(tc.want) {
				t.Fatalf("marshaled fields = %s, want keys %v", data, tc.want)
			}
			for _, key := range tc.want {
				if _, ok := fields[key]; !ok {
					t.Errorf("marshaled range %s is missing %q", data, key)
				}
			}
		})
	}
}
