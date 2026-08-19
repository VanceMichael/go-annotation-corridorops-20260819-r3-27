package corridor

import (
	"corridorops/internal/fault"
	"strings"
	"time"
)

type Status string

const (
	StatusDraft     Status = "draft"
	StatusActive    Status = "active"
	StatusSuspended Status = "suspended"
)

type Corridor struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenant_id"`
	Name         string    `json:"name"`
	Timezone     string    `json:"timezone"`
	District     string    `json:"district"`
	LengthMeters int       `json:"length_meters"`
	Status       Status    `json:"status"`
	Version      int64     `json:"version"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (v Corridor) Validate() error {
	if strings.TrimSpace(v.ID) == "" {
		return fault.New(fault.CodeInvalid, "corridor.validate", "ID is required")
	}
	if strings.TrimSpace(v.TenantID) == "" {
		return fault.New(fault.CodeInvalid, "corridor.validate", "tenant is required")
	}
	if strings.TrimSpace(v.Name) == "" {
		return fault.New(fault.CodeInvalid, "corridor.validate", "Name is required")
	}
	if strings.TrimSpace(v.Timezone) == "" {
		return fault.New(fault.CodeInvalid, "corridor.validate", "Timezone is required")
	}
	if strings.TrimSpace(v.District) == "" {
		return fault.New(fault.CodeInvalid, "corridor.validate", "District is required")
	}
	if !v.Status.Valid() {
		return fault.New(fault.CodeInvalid, "corridor.validate", "status is invalid")
	}
	if v.Version < 1 {
		return fault.New(fault.CodeInvalid, "corridor.validate", "version must be positive")
	}
	if v.CreatedAt.IsZero() || v.UpdatedAt.IsZero() {
		return fault.New(fault.CodeInvalid, "corridor.validate", "timestamps are required")
	}
	return nil
}

func (s Status) Valid() bool {
	switch s {
	case StatusDraft, StatusActive, StatusSuspended:
		return true
	default:
		return false
	}
}

func (v Corridor) WithStatus(next Status, now time.Time) (Corridor, error) {
	if !next.Valid() {
		return Corridor{}, fault.New(fault.CodeInvalid, "corridor.transition", "target status is invalid")
	}
	if v.Status == next {
		return v, nil
	}
	v.Status = next
	v.Version++
	v.UpdatedAt = now.UTC()
	return v, v.Validate()
}

func (v Corridor) Clone() Corridor { return v }
