package segment

import (
	"corridorops/internal/fault"
	"strings"
	"time"
)

type Status string

const (
	StatusCommissioning Status = "commissioning"
	StatusAvailable     Status = "available"
	StatusRestricted    Status = "restricted"
	StatusOffline       Status = "offline"
)

type Segment struct {
	ID            string    `json:"id"`
	TenantID      string    `json:"tenant_id"`
	CorridorID    string    `json:"corridor_id"`
	Code          string    `json:"code"`
	RiskScore     int       `json:"risk_score"`
	LastServiceAt time.Time `json:"last_service_at"`
	Status        Status    `json:"status"`
	Version       int64     `json:"version"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (v Segment) Validate() error {
	if strings.TrimSpace(v.ID) == "" {
		return fault.New(fault.CodeInvalid, "segment.validate", "ID is required")
	}
	if strings.TrimSpace(v.TenantID) == "" {
		return fault.New(fault.CodeInvalid, "segment.validate", "tenant is required")
	}
	if strings.TrimSpace(v.CorridorID) == "" {
		return fault.New(fault.CodeInvalid, "segment.validate", "CorridorID is required")
	}
	if strings.TrimSpace(v.Code) == "" {
		return fault.New(fault.CodeInvalid, "segment.validate", "Code is required")
	}
	if !v.Status.Valid() {
		return fault.New(fault.CodeInvalid, "segment.validate", "status is invalid")
	}
	if v.Version < 1 {
		return fault.New(fault.CodeInvalid, "segment.validate", "version must be positive")
	}
	if v.CreatedAt.IsZero() || v.UpdatedAt.IsZero() {
		return fault.New(fault.CodeInvalid, "segment.validate", "timestamps are required")
	}
	return nil
}

func (s Status) Valid() bool {
	switch s {
	case StatusCommissioning, StatusAvailable, StatusRestricted, StatusOffline:
		return true
	default:
		return false
	}
}

func (v Segment) WithStatus(next Status, now time.Time) (Segment, error) {
	if !next.Valid() {
		return Segment{}, fault.New(fault.CodeInvalid, "segment.transition", "target status is invalid")
	}
	if v.Status == next {
		return v, nil
	}
	v.Status = next
	v.Version++
	v.UpdatedAt = now.UTC()
	return v, v.Validate()
}

func (v Segment) Clone() Segment { return v }
