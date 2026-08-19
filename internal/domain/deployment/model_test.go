package deployment

import (
	"testing"
	"time"
)

func validDeployment(now time.Time) Deployment {
	return Deployment{
		ID:       "deployment-1",
		TenantID: "tenant-a",
		PlanID:   "plan-1", VehicleID: "vehicle-1", EntryPermitID: "entrypermit-1", TechnicianCount: 8, CargoKG: 3000, EntryAt: now.Add(time.Hour),
		Status:    StatusProposed,
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func TestDeploymentValidationAcceptsCompleteValue(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	value := validDeployment(now)
	if err := value.Validate(); err != nil {
		t.Fatalf("complete value should validate: %v", err)
	}
}

func TestDeploymentValidationRequiresIdentityTenantStatusAndTimestamps(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		name   string
		mutate func(*Deployment)
	}{
		{name: "missing id", mutate: func(value *Deployment) { value.ID = "" }},
		{name: "missing tenant", mutate: func(value *Deployment) { value.TenantID = "" }},
		{name: "invalid status", mutate: func(value *Deployment) { value.Status = Status("unknown") }},
		{name: "invalid version", mutate: func(value *Deployment) { value.Version = 0 }},
		{name: "missing created timestamp", mutate: func(value *Deployment) { value.CreatedAt = time.Time{} }},
		{name: "missing updated timestamp", mutate: func(value *Deployment) { value.UpdatedAt = time.Time{} }},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			value := validDeployment(now)
			item.mutate(&value)
			if err := value.Validate(); err == nil {
				t.Fatal("invalid value unexpectedly passed validation")
			}
		})
	}
}

func TestDeploymentTransitionUpdatesVersionAndTimestamp(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	value := validDeployment(now)
	nextAt := now.Add(15 * time.Minute)
	transitioned, err := value.WithStatus(StatusReserved, nextAt)
	if err != nil {
		t.Fatalf("transition: %v", err)
	}
	if transitioned.Status != StatusReserved {
		t.Fatalf("unexpected status: %s", transitioned.Status)
	}
	if transitioned.Version != value.Version+1 {
		t.Fatalf("version did not increment: %d", transitioned.Version)
	}
	if !transitioned.UpdatedAt.Equal(nextAt) {
		t.Fatalf("updated timestamp mismatch: %s", transitioned.UpdatedAt)
	}
	if value.Status != StatusProposed || value.Version != 1 {
		t.Fatalf("transition mutated original value: %+v", value)
	}
}

func TestDeploymentTransitionRejectsUnknownStatus(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	value := validDeployment(now)
	if _, err := value.WithStatus(Status("unknown"), now.Add(time.Minute)); err == nil {
		t.Fatal("unknown target status should be rejected")
	}
}
