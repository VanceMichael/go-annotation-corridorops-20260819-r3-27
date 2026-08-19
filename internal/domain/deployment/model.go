package deployment

import (
	"corridorops/internal/fault"
	"strings"
	"time"
)

type Status string

const (
	StatusProposed Status = "proposed"
	StatusReserved Status = "reserved"
	StatusDeparted Status = "entered"
	StatusArrived  Status = "arrived"
	StatusReleased Status = "released"
)

type Deployment struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenant_id"`
	PlanID          string    `json:"plan_id"`
	VehicleID       string    `json:"vehicle_id"`
	EntryPermitID   string    `json:"entry_permit_id"`
	TechnicianCount int       `json:"technician_count"`
	CargoKG         int       `json:"cargo_kg"`
	EntryAt         time.Time `json:"entry_at"`
	Status          Status    `json:"status"`
	Version         int64     `json:"version"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (v Deployment) Validate() error {
	if strings.TrimSpace(v.ID) == "" {
		return fault.New(fault.CodeInvalid, "deployment.validate", "ID is required")
	}
	if strings.TrimSpace(v.TenantID) == "" {
		return fault.New(fault.CodeInvalid, "deployment.validate", "tenant is required")
	}
	if strings.TrimSpace(v.PlanID) == "" {
		return fault.New(fault.CodeInvalid, "deployment.validate", "PlanID is required")
	}
	if strings.TrimSpace(v.VehicleID) == "" {
		return fault.New(fault.CodeInvalid, "deployment.validate", "VehicleID is required")
	}
	if strings.TrimSpace(v.EntryPermitID) == "" {
		return fault.New(fault.CodeInvalid, "deployment.validate", "EntryPermitID is required")
	}
	if !v.Status.Valid() {
		return fault.New(fault.CodeInvalid, "deployment.validate", "status is invalid")
	}
	if v.Version < 1 {
		return fault.New(fault.CodeInvalid, "deployment.validate", "version must be positive")
	}
	if v.CreatedAt.IsZero() || v.UpdatedAt.IsZero() {
		return fault.New(fault.CodeInvalid, "deployment.validate", "timestamps are required")
	}
	return nil
}

func (s Status) Valid() bool {
	switch s {
	case StatusProposed, StatusReserved, StatusDeparted, StatusArrived, StatusReleased:
		return true
	default:
		return false
	}
}

func (v Deployment) WithStatus(next Status, now time.Time) (Deployment, error) {
	if !next.Valid() {
		return Deployment{}, fault.New(fault.CodeInvalid, "deployment.transition", "target status is invalid")
	}
	if v.Status == next {
		return v, nil
	}
	v.Status = next
	v.Version++
	v.UpdatedAt = now.UTC()
	return v, v.Validate()
}

func (v Deployment) Clone() Deployment { return v }
