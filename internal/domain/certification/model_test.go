package certification

import (
	"testing"
	"time"
)

func validCertification(now time.Time) Certification {
	return Certification{
		ID:       "certification-1",
		TenantID: "tenant-a",
		MemberID: "technician-1", Kind: "confined-space-entry", ValidFrom: now.AddDate(-1, 0, 0), ValidUntil: now.AddDate(1, 0, 0),
		Status:    StatusValid,
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func TestCertificationValidationAcceptsCompleteValue(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	value := validCertification(now)
	if err := value.Validate(); err != nil {
		t.Fatalf("complete value should validate: %v", err)
	}
}

func TestCertificationValidationRequiresIdentityTenantStatusAndTimestamps(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		name   string
		mutate func(*Certification)
	}{
		{name: "missing id", mutate: func(value *Certification) { value.ID = "" }},
		{name: "missing tenant", mutate: func(value *Certification) { value.TenantID = "" }},
		{name: "invalid status", mutate: func(value *Certification) { value.Status = Status("unknown") }},
		{name: "invalid version", mutate: func(value *Certification) { value.Version = 0 }},
		{name: "missing created timestamp", mutate: func(value *Certification) { value.CreatedAt = time.Time{} }},
		{name: "missing updated timestamp", mutate: func(value *Certification) { value.UpdatedAt = time.Time{} }},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			value := validCertification(now)
			item.mutate(&value)
			if err := value.Validate(); err == nil {
				t.Fatal("invalid value unexpectedly passed validation")
			}
		})
	}
}

func TestCertificationTransitionUpdatesVersionAndTimestamp(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	value := validCertification(now)
	nextAt := now.Add(15 * time.Minute)
	transitioned, err := value.WithStatus(StatusSuspended, nextAt)
	if err != nil {
		t.Fatalf("transition: %v", err)
	}
	if transitioned.Status != StatusSuspended {
		t.Fatalf("unexpected status: %s", transitioned.Status)
	}
	if transitioned.Version != value.Version+1 {
		t.Fatalf("version did not increment: %d", transitioned.Version)
	}
	if !transitioned.UpdatedAt.Equal(nextAt) {
		t.Fatalf("updated timestamp mismatch: %s", transitioned.UpdatedAt)
	}
	if value.Status != StatusValid || value.Version != 1 {
		t.Fatalf("transition mutated original value: %+v", value)
	}
}

func TestCertificationTransitionRejectsUnknownStatus(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	value := validCertification(now)
	if _, err := value.WithStatus(Status("unknown"), now.Add(time.Minute)); err == nil {
		t.Fatal("unknown target status should be rejected")
	}
}
