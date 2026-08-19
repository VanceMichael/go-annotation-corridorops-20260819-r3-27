package intervention

import (
	"testing"
	"time"
)

func validIntervention(now time.Time) Intervention {
	return Intervention{
		ID:       "intervention-1",
		TenantID: "tenant-a",
		PlanID:   "plan-1", SegmentID: "segment-1", EntryPermitID: "entrypermit-1", AssigneeID: "technician-1", Summary: "Inspect cable-joint temperature", PlannedMinutes: 180,
		Status:    StatusQueued,
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func TestInterventionValidationAcceptsCompleteValue(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	value := validIntervention(now)
	if err := value.Validate(); err != nil {
		t.Fatalf("complete value should validate: %v", err)
	}
}

func TestInterventionValidationRequiresIdentityTenantStatusAndTimestamps(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		name   string
		mutate func(*Intervention)
	}{
		{name: "missing id", mutate: func(value *Intervention) { value.ID = "" }},
		{name: "missing tenant", mutate: func(value *Intervention) { value.TenantID = "" }},
		{name: "invalid status", mutate: func(value *Intervention) { value.Status = Status("unknown") }},
		{name: "invalid version", mutate: func(value *Intervention) { value.Version = 0 }},
		{name: "missing created timestamp", mutate: func(value *Intervention) { value.CreatedAt = time.Time{} }},
		{name: "missing updated timestamp", mutate: func(value *Intervention) { value.UpdatedAt = time.Time{} }},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			value := validIntervention(now)
			item.mutate(&value)
			if err := value.Validate(); err == nil {
				t.Fatal("invalid value unexpectedly passed validation")
			}
		})
	}
}

func TestInterventionTransitionUpdatesVersionAndTimestamp(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	value := validIntervention(now)
	nextAt := now.Add(15 * time.Minute)
	transitioned, err := value.WithStatus(StatusAssigned, nextAt)
	if err != nil {
		t.Fatalf("transition: %v", err)
	}
	if transitioned.Status != StatusAssigned {
		t.Fatalf("unexpected status: %s", transitioned.Status)
	}
	if transitioned.Version != value.Version+1 {
		t.Fatalf("version did not increment: %d", transitioned.Version)
	}
	if !transitioned.UpdatedAt.Equal(nextAt) {
		t.Fatalf("updated timestamp mismatch: %s", transitioned.UpdatedAt)
	}
	if value.Status != StatusQueued || value.Version != 1 {
		t.Fatalf("transition mutated original value: %+v", value)
	}
}

func TestInterventionTransitionRejectsUnknownStatus(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	value := validIntervention(now)
	if _, err := value.WithStatus(Status("unknown"), now.Add(time.Minute)); err == nil {
		t.Fatal("unknown target status should be rejected")
	}
}
