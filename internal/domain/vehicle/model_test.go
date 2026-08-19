package vehicle

import (
	"testing"
	"time"
)

func validVehicle(now time.Time) Vehicle {
	return Vehicle{
		ID:       "vehicle-1",
		TenantID: "tenant-a",
		Name:     "Inspection Van 7", Depot: "East Depot", PersonnelCapacity: 18, EquipmentCapacityKG: 12000, InspectionDue: now.AddDate(1, 0, 0),
		Status:    StatusAvailable,
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func TestVehicleValidationAcceptsCompleteValue(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	value := validVehicle(now)
	if err := value.Validate(); err != nil {
		t.Fatalf("complete value should validate: %v", err)
	}
}

func TestVehicleValidationRequiresIdentityTenantStatusAndTimestamps(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		name   string
		mutate func(*Vehicle)
	}{
		{name: "missing id", mutate: func(value *Vehicle) { value.ID = "" }},
		{name: "missing tenant", mutate: func(value *Vehicle) { value.TenantID = "" }},
		{name: "invalid status", mutate: func(value *Vehicle) { value.Status = Status("unknown") }},
		{name: "invalid version", mutate: func(value *Vehicle) { value.Version = 0 }},
		{name: "missing created timestamp", mutate: func(value *Vehicle) { value.CreatedAt = time.Time{} }},
		{name: "missing updated timestamp", mutate: func(value *Vehicle) { value.UpdatedAt = time.Time{} }},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			value := validVehicle(now)
			item.mutate(&value)
			if err := value.Validate(); err == nil {
				t.Fatal("invalid value unexpectedly passed validation")
			}
		})
	}
}

func TestVehicleTransitionUpdatesVersionAndTimestamp(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	value := validVehicle(now)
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
	if value.Status != StatusAvailable || value.Version != 1 {
		t.Fatalf("transition mutated original value: %+v", value)
	}
}

func TestVehicleTransitionRejectsUnknownStatus(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	value := validVehicle(now)
	if _, err := value.WithStatus(Status("unknown"), now.Add(time.Minute)); err == nil {
		t.Fatal("unknown target status should be rejected")
	}
}
