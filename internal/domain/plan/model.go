package plan

import (
	"corridorops/internal/fault"
	"strings"
	"time"
)

type Status string

const (
	StatusDraft      Status = "draft"
	StatusPlanned    Status = "planned"
	StatusApproved   Status = "approved"
	StatusInProgress Status = "in_progress"
	StatusCompleted  Status = "completed"
	StatusCanceled   Status = "canceled"
)

type Plan struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	CorridorID  string    `json:"corridor_id"`
	Name        string    `json:"name"`
	WindowID    string    `json:"window_id"`
	Priority    int       `json:"priority"`
	BudgetCents int64     `json:"budget_cents"`
	Status      Status    `json:"status"`
	Version     int64     `json:"version"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (v Plan) Validate() error {
	if strings.TrimSpace(v.ID) == "" {
		return fault.New(fault.CodeInvalid, "plan.validate", "ID is required")
	}
	if strings.TrimSpace(v.TenantID) == "" {
		return fault.New(fault.CodeInvalid, "plan.validate", "tenant is required")
	}
	if strings.TrimSpace(v.CorridorID) == "" {
		return fault.New(fault.CodeInvalid, "plan.validate", "CorridorID is required")
	}
	if strings.TrimSpace(v.Name) == "" {
		return fault.New(fault.CodeInvalid, "plan.validate", "Name is required")
	}
	if !v.Status.Valid() {
		return fault.New(fault.CodeInvalid, "plan.validate", "status is invalid")
	}
	if v.Version < 1 {
		return fault.New(fault.CodeInvalid, "plan.validate", "version must be positive")
	}
	if v.CreatedAt.IsZero() || v.UpdatedAt.IsZero() {
		return fault.New(fault.CodeInvalid, "plan.validate", "timestamps are required")
	}
	return nil
}

func (s Status) Valid() bool {
	switch s {
	case StatusDraft, StatusPlanned, StatusApproved, StatusInProgress, StatusCompleted, StatusCanceled:
		return true
	default:
		return false
	}
}

func (v Plan) WithStatus(next Status, now time.Time) (Plan, error) {
	if !next.Valid() {
		return Plan{}, fault.New(fault.CodeInvalid, "plan.transition", "target status is invalid")
	}
	if v.Status == next {
		return v, nil
	}
	v.Status = next
	v.Version++
	v.UpdatedAt = now.UTC()
	return v, v.Validate()
}

func (v Plan) Clone() Plan { return v }
