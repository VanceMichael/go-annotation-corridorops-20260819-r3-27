package certification

import (
	"corridorops/internal/fault"
	"strings"
	"time"
)

type Status string

const (
	StatusValid     Status = "valid"
	StatusSuspended Status = "suspended"
	StatusExpired   Status = "expired"
)

type Certification struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	MemberID   string    `json:"member_id"`
	Kind       string    `json:"kind"`
	ValidFrom  time.Time `json:"valid_from"`
	ValidUntil time.Time `json:"valid_until"`
	Status     Status    `json:"status"`
	Version    int64     `json:"version"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (v Certification) Validate() error {
	if strings.TrimSpace(v.ID) == "" {
		return fault.New(fault.CodeInvalid, "certification.validate", "ID is required")
	}
	if strings.TrimSpace(v.TenantID) == "" {
		return fault.New(fault.CodeInvalid, "certification.validate", "tenant is required")
	}
	if strings.TrimSpace(v.MemberID) == "" {
		return fault.New(fault.CodeInvalid, "certification.validate", "MemberID is required")
	}
	if strings.TrimSpace(v.Kind) == "" {
		return fault.New(fault.CodeInvalid, "certification.validate", "Kind is required")
	}
	if !v.Status.Valid() {
		return fault.New(fault.CodeInvalid, "certification.validate", "status is invalid")
	}
	if v.Version < 1 {
		return fault.New(fault.CodeInvalid, "certification.validate", "version must be positive")
	}
	if v.CreatedAt.IsZero() || v.UpdatedAt.IsZero() {
		return fault.New(fault.CodeInvalid, "certification.validate", "timestamps are required")
	}
	return nil
}

func (s Status) Valid() bool {
	switch s {
	case StatusValid, StatusSuspended, StatusExpired:
		return true
	default:
		return false
	}
}

func (v Certification) WithStatus(next Status, now time.Time) (Certification, error) {
	if !next.Valid() {
		return Certification{}, fault.New(fault.CodeInvalid, "certification.transition", "target status is invalid")
	}
	if v.Status == next {
		return v, nil
	}
	v.Status = next
	v.Version++
	v.UpdatedAt = now.UTC()
	return v, v.Validate()
}

func (v Certification) Clone() Certification { return v }
