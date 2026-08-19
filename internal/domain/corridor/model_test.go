package corridor

import (
	"testing"
	"time"
)

func validCorridor(now time.Time) Corridor {
	return Corridor{
		ID:       "corridor-1",
		TenantID: "tenant-a",
		Name:     "North Utility Corridor", Timezone: "Asia/Shanghai", District: "north", LengthMeters: 300,
		Status:    StatusDraft,
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func TestCorridorValidationAcceptsCompleteValue(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	value := validCorridor(now)
	if err := value.Validate(); err != nil {
		t.Fatalf("complete value should validate: %v", err)
	}
}

func TestCorridorValidationRequiresIdentityTenantStatusAndTimestamps(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		name   string
		mutate func(*Corridor)
	}{
		{name: "missing id", mutate: func(value *Corridor) { value.ID = "" }},
		{name: "missing tenant", mutate: func(value *Corridor) { value.TenantID = "" }},
		{name: "invalid status", mutate: func(value *Corridor) { value.Status = Status("unknown") }},
		{name: "invalid version", mutate: func(value *Corridor) { value.Version = 0 }},
		{name: "missing created timestamp", mutate: func(value *Corridor) { value.CreatedAt = time.Time{} }},
		{name: "missing updated timestamp", mutate: func(value *Corridor) { value.UpdatedAt = time.Time{} }},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			value := validCorridor(now)
			item.mutate(&value)
			if err := value.Validate(); err == nil {
				t.Fatal("invalid value unexpectedly passed validation")
			}
		})
	}
}

func TestCorridorTransitionUpdatesVersionAndTimestamp(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	value := validCorridor(now)
	nextAt := now.Add(15 * time.Minute)
	transitioned, err := value.WithStatus(StatusActive, nextAt)
	if err != nil {
		t.Fatalf("transition: %v", err)
	}
	if transitioned.Status != StatusActive {
		t.Fatalf("unexpected status: %s", transitioned.Status)
	}
	if transitioned.Version != value.Version+1 {
		t.Fatalf("version did not increment: %d", transitioned.Version)
	}
	if !transitioned.UpdatedAt.Equal(nextAt) {
		t.Fatalf("updated timestamp mismatch: %s", transitioned.UpdatedAt)
	}
	if value.Status != StatusDraft || value.Version != 1 {
		t.Fatalf("transition mutated original value: %+v", value)
	}
}

func TestCorridorTransitionRejectsUnknownStatus(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	value := validCorridor(now)
	if _, err := value.WithStatus(Status("unknown"), now.Add(time.Minute)); err == nil {
		t.Fatal("unknown target status should be rejected")
	}
}
