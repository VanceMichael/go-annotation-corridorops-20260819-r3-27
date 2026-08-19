package segment

import (
	"testing"
	"time"
)

func validSegment(now time.Time) Segment {
	return Segment{
		ID:         "segment-1",
		TenantID:   "tenant-a",
		CorridorID: "corridor-1", Code: "NS-A01", RiskScore: 8000, LastServiceAt: now.AddDate(0, -2, 0),
		Status:    StatusCommissioning,
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func TestSegmentValidationAcceptsCompleteValue(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	value := validSegment(now)
	if err := value.Validate(); err != nil {
		t.Fatalf("complete value should validate: %v", err)
	}
}

func TestSegmentValidationRequiresIdentityTenantStatusAndTimestamps(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		name   string
		mutate func(*Segment)
	}{
		{name: "missing id", mutate: func(value *Segment) { value.ID = "" }},
		{name: "missing tenant", mutate: func(value *Segment) { value.TenantID = "" }},
		{name: "invalid status", mutate: func(value *Segment) { value.Status = Status("unknown") }},
		{name: "invalid version", mutate: func(value *Segment) { value.Version = 0 }},
		{name: "missing created timestamp", mutate: func(value *Segment) { value.CreatedAt = time.Time{} }},
		{name: "missing updated timestamp", mutate: func(value *Segment) { value.UpdatedAt = time.Time{} }},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			value := validSegment(now)
			item.mutate(&value)
			if err := value.Validate(); err == nil {
				t.Fatal("invalid value unexpectedly passed validation")
			}
		})
	}
}

func TestSegmentTransitionUpdatesVersionAndTimestamp(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	value := validSegment(now)
	nextAt := now.Add(15 * time.Minute)
	transitioned, err := value.WithStatus(StatusAvailable, nextAt)
	if err != nil {
		t.Fatalf("transition: %v", err)
	}
	if transitioned.Status != StatusAvailable {
		t.Fatalf("unexpected status: %s", transitioned.Status)
	}
	if transitioned.Version != value.Version+1 {
		t.Fatalf("version did not increment: %d", transitioned.Version)
	}
	if !transitioned.UpdatedAt.Equal(nextAt) {
		t.Fatalf("updated timestamp mismatch: %s", transitioned.UpdatedAt)
	}
	if value.Status != StatusCommissioning || value.Version != 1 {
		t.Fatalf("transition mutated original value: %+v", value)
	}
}

func TestSegmentTransitionRejectsUnknownStatus(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	value := validSegment(now)
	if _, err := value.WithStatus(Status("unknown"), now.Add(time.Minute)); err == nil {
		t.Fatal("unknown target status should be rejected")
	}
}
