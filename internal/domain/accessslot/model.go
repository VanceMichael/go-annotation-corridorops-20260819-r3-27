package accessslot

import (
	"corridorops/internal/fault"
	"strings"
	"time"
)

type Status string

const (
	StatusOpen     Status = "open"
	StatusHeld     Status = "held"
	StatusBooked   Status = "booked"
	StatusReleased Status = "released"
)

type AccessSlot struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	CorridorID string    `json:"corridor_id"`
	SegmentID  string    `json:"segment_id"`
	WindowID   string    `json:"window_id"`
	StartsAt   time.Time `json:"starts_at"`
	EndsAt     time.Time `json:"ends_at"`
	Capacity   int       `json:"capacity"`
	Used       int       `json:"used"`
	Status     Status    `json:"status"`
	Version    int64     `json:"version"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (v AccessSlot) Validate() error {
	if strings.TrimSpace(v.ID) == "" {
		return fault.New(fault.CodeInvalid, "accessslot.validate", "ID is required")
	}
	if strings.TrimSpace(v.TenantID) == "" {
		return fault.New(fault.CodeInvalid, "accessslot.validate", "tenant is required")
	}
	if strings.TrimSpace(v.CorridorID) == "" {
		return fault.New(fault.CodeInvalid, "accessslot.validate", "CorridorID is required")
	}
	if strings.TrimSpace(v.SegmentID) == "" {
		return fault.New(fault.CodeInvalid, "accessslot.validate", "SegmentID is required")
	}
	if strings.TrimSpace(v.WindowID) == "" {
		return fault.New(fault.CodeInvalid, "accessslot.validate", "WindowID is required")
	}
	if !v.Status.Valid() {
		return fault.New(fault.CodeInvalid, "accessslot.validate", "status is invalid")
	}
	if v.Version < 1 {
		return fault.New(fault.CodeInvalid, "accessslot.validate", "version must be positive")
	}
	if v.CreatedAt.IsZero() || v.UpdatedAt.IsZero() {
		return fault.New(fault.CodeInvalid, "accessslot.validate", "timestamps are required")
	}
	return nil
}

func (s Status) Valid() bool {
	switch s {
	case StatusOpen, StatusHeld, StatusBooked, StatusReleased:
		return true
	default:
		return false
	}
}

func (v AccessSlot) WithStatus(next Status, now time.Time) (AccessSlot, error) {
	if !next.Valid() {
		return AccessSlot{}, fault.New(fault.CodeInvalid, "accessslot.transition", "target status is invalid")
	}
	if v.Status == next {
		return v, nil
	}
	v.Status = next
	v.Version++
	v.UpdatedAt = now.UTC()
	return v, v.Validate()
}

func (v AccessSlot) Clone() AccessSlot { return v }
