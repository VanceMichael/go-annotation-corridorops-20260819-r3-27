package vehicle

import (
	"corridorops/internal/fault"
	"strings"
	"time"
)

type Status string

const (
	StatusAvailable   Status = "available"
	StatusReserved    Status = "reserved"
	StatusUnderway    Status = "deployed"
	StatusMaintenance Status = "maintenance"
)

type Vehicle struct {
	ID                  string    `json:"id"`
	TenantID            string    `json:"tenant_id"`
	Name                string    `json:"name"`
	Depot               string    `json:"depot"`
	PersonnelCapacity   int       `json:"personnel_capacity"`
	EquipmentCapacityKG int       `json:"equipment_capacity_kg"`
	InspectionDue       time.Time `json:"inspection_due"`
	Status              Status    `json:"status"`
	Version             int64     `json:"version"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

func (v Vehicle) Validate() error {
	if strings.TrimSpace(v.ID) == "" {
		return fault.New(fault.CodeInvalid, "vehicle.validate", "ID is required")
	}
	if strings.TrimSpace(v.TenantID) == "" {
		return fault.New(fault.CodeInvalid, "vehicle.validate", "tenant is required")
	}
	if strings.TrimSpace(v.Name) == "" {
		return fault.New(fault.CodeInvalid, "vehicle.validate", "Name is required")
	}
	if strings.TrimSpace(v.Depot) == "" {
		return fault.New(fault.CodeInvalid, "vehicle.validate", "Depot is required")
	}
	if !v.Status.Valid() {
		return fault.New(fault.CodeInvalid, "vehicle.validate", "status is invalid")
	}
	if v.Version < 1 {
		return fault.New(fault.CodeInvalid, "vehicle.validate", "version must be positive")
	}
	if v.CreatedAt.IsZero() || v.UpdatedAt.IsZero() {
		return fault.New(fault.CodeInvalid, "vehicle.validate", "timestamps are required")
	}
	return nil
}

func (s Status) Valid() bool {
	switch s {
	case StatusAvailable, StatusReserved, StatusUnderway, StatusMaintenance:
		return true
	default:
		return false
	}
}

func (v Vehicle) WithStatus(next Status, now time.Time) (Vehicle, error) {
	if !next.Valid() {
		return Vehicle{}, fault.New(fault.CodeInvalid, "vehicle.transition", "target status is invalid")
	}
	if v.Status == next {
		return v, nil
	}
	v.Status = next
	v.Version++
	v.UpdatedAt = now.UTC()
	return v, v.Validate()
}

func (v Vehicle) Clone() Vehicle { return v }
