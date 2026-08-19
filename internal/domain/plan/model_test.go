package plan

import (
	"testing"
	"time"
)

func validPlan(now time.Time) Plan {
	return Plan{
		ID:         "plan-1",
		TenantID:   "tenant-a",
		CorridorID: "corridor-1", Name: "Cable-joint inspection", WindowID: "window-1", Priority: 2, BudgetCents: 500000,
		Status:    StatusDraft,
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func TestPlanValidationAcceptsCompleteValue(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	value := validPlan(now)
	if err := value.Validate(); err != nil {
		t.Fatalf("complete value should validate: %v", err)
	}
}

func TestPlanValidationRequiresIdentityTenantStatusAndTimestamps(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		name   string
		mutate func(*Plan)
	}{
		{name: "missing id", mutate: func(value *Plan) { value.ID = "" }},
		{name: "missing tenant", mutate: func(value *Plan) { value.TenantID = "" }},
		{name: "invalid status", mutate: func(value *Plan) { value.Status = Status("unknown") }},
		{name: "invalid version", mutate: func(value *Plan) { value.Version = 0 }},
		{name: "missing created timestamp", mutate: func(value *Plan) { value.CreatedAt = time.Time{} }},
		{name: "missing updated timestamp", mutate: func(value *Plan) { value.UpdatedAt = time.Time{} }},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			value := validPlan(now)
			item.mutate(&value)
			if err := value.Validate(); err == nil {
				t.Fatal("invalid value unexpectedly passed validation")
			}
		})
	}
}

func TestPlanTransitionUpdatesVersionAndTimestamp(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	value := validPlan(now)
	nextAt := now.Add(15 * time.Minute)
	transitioned, err := value.WithStatus(StatusPlanned, nextAt)
	if err != nil {
		t.Fatalf("transition: %v", err)
	}
	if transitioned.Status != StatusPlanned {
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

func TestPlanTransitionRejectsUnknownStatus(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	value := validPlan(now)
	if _, err := value.WithStatus(Status("unknown"), now.Add(time.Minute)); err == nil {
		t.Fatal("unknown target status should be rejected")
	}
}
