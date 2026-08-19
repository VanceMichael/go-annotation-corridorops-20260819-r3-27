package intervention

import (
	"corridorops/internal/fault"
	"strings"
	"time"
)

type Status string

const (
	StatusQueued           Status = "queued"
	StatusAssigned         Status = "assigned"
	StatusStarted          Status = "started"
	StatusAwaitingEvidence Status = "awaiting_evidence"
	StatusCompleted        Status = "completed"
	StatusFailed           Status = "failed"
	StatusCanceled         Status = "canceled"
)

type Intervention struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	PlanID         string    `json:"plan_id"`
	SegmentID      string    `json:"segment_id"`
	EntryPermitID  string    `json:"entry_permit_id"`
	AssigneeID     string    `json:"assignee_id"`
	Summary        string    `json:"summary"`
	PlannedMinutes int       `json:"planned_minutes"`
	Status         Status    `json:"status"`
	Version        int64     `json:"version"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (v Intervention) Validate() error {
	if strings.TrimSpace(v.ID) == "" {
		return fault.New(fault.CodeInvalid, "intervention.validate", "ID is required")
	}
	if strings.TrimSpace(v.TenantID) == "" {
		return fault.New(fault.CodeInvalid, "intervention.validate", "tenant is required")
	}
	if strings.TrimSpace(v.PlanID) == "" {
		return fault.New(fault.CodeInvalid, "intervention.validate", "PlanID is required")
	}
	if strings.TrimSpace(v.SegmentID) == "" {
		return fault.New(fault.CodeInvalid, "intervention.validate", "SegmentID is required")
	}
	if strings.TrimSpace(v.Summary) == "" {
		return fault.New(fault.CodeInvalid, "intervention.validate", "Summary is required")
	}
	if !v.Status.Valid() {
		return fault.New(fault.CodeInvalid, "intervention.validate", "status is invalid")
	}
	if v.Version < 1 {
		return fault.New(fault.CodeInvalid, "intervention.validate", "version must be positive")
	}
	if v.CreatedAt.IsZero() || v.UpdatedAt.IsZero() {
		return fault.New(fault.CodeInvalid, "intervention.validate", "timestamps are required")
	}
	return nil
}

func (s Status) Valid() bool {
	switch s {
	case StatusQueued, StatusAssigned, StatusStarted, StatusAwaitingEvidence, StatusCompleted, StatusFailed, StatusCanceled:
		return true
	default:
		return false
	}
}

func (v Intervention) WithStatus(next Status, now time.Time) (Intervention, error) {
	if !next.Valid() {
		return Intervention{}, fault.New(fault.CodeInvalid, "intervention.transition", "target status is invalid")
	}
	if v.Status == next {
		return v, nil
	}
	v.Status = next
	v.Version++
	v.UpdatedAt = now.UTC()
	return v, v.Validate()
}

func (v Intervention) Clone() Intervention { return v }
