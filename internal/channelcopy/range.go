package channelcopy

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/mirza/telesync/internal/rpc"
)

const (
	RangeMessageIDs = "message_ids"
	RangeDates      = "dates"
)

// Range is an inclusive selection of messages. An omitted end is bounded by
// the operation's persisted snapshot maximum message ID.
type Range struct {
	Kind    string     `json:"kind"`
	StartID int        `json:"start_id,omitempty"`
	EndID   *int       `json:"end_id,omitempty"`
	StartAt time.Time  `json:"start_at,omitempty"`
	EndAt   *time.Time `json:"end_at,omitempty"`
}

// MarshalJSON emits only the fields belonging to the selected range variant.
// time.Time is a struct, so encoding/json's omitempty does not omit a zero
// StartAt from message-ID ranges.
func (r Range) MarshalJSON() ([]byte, error) {
	switch r.Kind {
	case RangeMessageIDs:
		return json.Marshal(struct {
			Kind    string `json:"kind"`
			StartID int    `json:"start_id"`
			EndID   *int   `json:"end_id,omitempty"`
		}{Kind: r.Kind, StartID: r.StartID, EndID: r.EndID})
	case RangeDates:
		return json.Marshal(struct {
			Kind    string     `json:"kind"`
			StartAt time.Time  `json:"start_at"`
			EndAt   *time.Time `json:"end_at,omitempty"`
		}{Kind: r.Kind, StartAt: r.StartAt, EndAt: r.EndAt})
	default:
		return nil, fmt.Errorf("kind must be %s or %s", RangeMessageIDs, RangeDates)
	}
}

// UnmarshalJSON insists that date bounds include an explicit UTC offset. The
// standard time.Time decoder accepts RFC3339 offsets, but keeping the raw value
// here makes that wire requirement explicit and stable.
func (r *Range) UnmarshalJSON(data []byte) error {
	type wireRange struct {
		Kind    string          `json:"kind"`
		StartID int             `json:"start_id"`
		EndID   *int            `json:"end_id"`
		StartAt json.RawMessage `json:"start_at"`
		EndAt   json.RawMessage `json:"end_at"`
	}
	var wire wireRange
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&wire); err != nil {
		return err
	}
	parsed := Range{Kind: wire.Kind, StartID: wire.StartID, EndID: wire.EndID}
	if len(wire.StartAt) > 0 && string(wire.StartAt) != "null" {
		var raw string
		if err := json.Unmarshal(wire.StartAt, &raw); err != nil {
			return fmt.Errorf("start_at must be an RFC3339 timestamp with an explicit UTC offset")
		}
		t, err := parseOffsetTimestamp(raw)
		if err != nil {
			return fmt.Errorf("start_at must be an RFC3339 timestamp with an explicit UTC offset")
		}
		parsed.StartAt = t
	}
	if len(wire.EndAt) > 0 && string(wire.EndAt) != "null" {
		var raw string
		if err := json.Unmarshal(wire.EndAt, &raw); err != nil {
			return fmt.Errorf("end_at must be an RFC3339 timestamp with an explicit UTC offset")
		}
		t, err := parseOffsetTimestamp(raw)
		if err != nil {
			return fmt.Errorf("end_at must be an RFC3339 timestamp with an explicit UTC offset")
		}
		parsed.EndAt = &t
	}
	*r = parsed
	return nil
}

func parseOffsetTimestamp(raw string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}, err
	}
	return t, nil
}

// Validate checks the discriminator and inclusive bounds.
func (r Range) Validate() error {
	switch r.Kind {
	case RangeMessageIDs:
		if r.StartID <= 0 {
			return errors.New("start_id must be a positive message id")
		}
		if r.EndID != nil && (*r.EndID <= 0 || *r.EndID < r.StartID) {
			return errors.New("end_id must be greater than or equal to start_id")
		}
		if !r.StartAt.IsZero() || r.EndAt != nil {
			return errors.New("message_ids ranges must not include date bounds")
		}
	case RangeDates:
		if r.StartAt.IsZero() {
			return errors.New("start_at is required")
		}
		if r.EndAt != nil && r.EndAt.Before(r.StartAt) {
			return errors.New("end_at must be greater than or equal to start_at")
		}
		if r.StartID != 0 || r.EndID != nil {
			return errors.New("date ranges must not include message id bounds")
		}
	default:
		return errors.New("kind must be message_ids or dates")
	}
	return nil
}

// Contains reports whether a message belongs to this range and to the
// acceptance-time high-water snapshot.
func (r Range) Contains(message rpc.Message, snapshotMaxMessageID int) bool {
	if message.ID <= 0 || message.ID > snapshotMaxMessageID {
		return false
	}
	switch r.Kind {
	case RangeMessageIDs:
		if message.ID < r.StartID {
			return false
		}
		return r.EndID == nil || message.ID <= *r.EndID
	case RangeDates:
		if message.Date.Before(r.StartAt) {
			return false
		}
		return r.EndAt == nil || !message.Date.After(*r.EndAt)
	default:
		return false
	}
}
