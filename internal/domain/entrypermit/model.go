package entrypermit

import (
	"corridorops/internal/fault"
	"strings"
	"time"
)

type Status string

const (
	StatusDraft     Status = "draft"
	StatusSubmitted Status = "submitted"
	StatusApproved  Status = "approved"
	StatusActivated Status = "activated"
	StatusClosed    Status = "closed"
	StatusRejected  Status = "rejected"
)

type EntryPermit struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	PlanID      string    `json:"plan_id"`
	VehicleID   string    `json:"vehicle_id"`
	WindowID    string    `json:"window_id"`
	RequestedBy string    `json:"requested_by"`
	ExpiresAt   time.Time `json:"expires_at"`
	Status      Status    `json:"status"`
	Version     int64     `json:"version"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (v EntryPermit) Validate() error {
	if strings.TrimSpace(v.ID) == "" {
		return fault.New(fault.CodeInvalid, "entrypermit.validate", "ID is required")
	}
	if strings.TrimSpace(v.TenantID) == "" {
		return fault.New(fault.CodeInvalid, "entrypermit.validate", "tenant is required")
	}
	if strings.TrimSpace(v.PlanID) == "" {
		return fault.New(fault.CodeInvalid, "entrypermit.validate", "PlanID is required")
	}
	if strings.TrimSpace(v.VehicleID) == "" {
		return fault.New(fault.CodeInvalid, "entrypermit.validate", "VehicleID is required")
	}
	if strings.TrimSpace(v.WindowID) == "" {
		return fault.New(fault.CodeInvalid, "entrypermit.validate", "WindowID is required")
	}
	if strings.TrimSpace(v.RequestedBy) == "" {
		return fault.New(fault.CodeInvalid, "entrypermit.validate", "RequestedBy is required")
	}
	if !v.Status.Valid() {
		return fault.New(fault.CodeInvalid, "entrypermit.validate", "status is invalid")
	}
	if v.Version < 1 {
		return fault.New(fault.CodeInvalid, "entrypermit.validate", "version must be positive")
	}
	if v.CreatedAt.IsZero() || v.UpdatedAt.IsZero() {
		return fault.New(fault.CodeInvalid, "entrypermit.validate", "timestamps are required")
	}
	return nil
}

func (s Status) Valid() bool {
	switch s {
	case StatusDraft, StatusSubmitted, StatusApproved, StatusActivated, StatusClosed, StatusRejected:
		return true
	default:
		return false
	}
}

func (v EntryPermit) WithStatus(next Status, now time.Time) (EntryPermit, error) {
	if !next.Valid() {
		return EntryPermit{}, fault.New(fault.CodeInvalid, "entrypermit.transition", "target status is invalid")
	}
	if v.Status == next {
		return v, nil
	}
	v.Status = next
	v.Version++
	v.UpdatedAt = now.UTC()
	return v, v.Validate()
}

func (v EntryPermit) Clone() EntryPermit { return v }
