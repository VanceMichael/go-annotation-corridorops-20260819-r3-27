package policy

import (
	"corridorops/internal/fault"
	"time"
)

func EvaluateTechnicianIsQualified(ctx Context) (Result, error) {
	if err := requireTenant(ctx, "policy.technician_certification"); err != nil {
		return Result{}, err
	}
	if ctx.ActorID == "" || ctx.Kind == "" {
		return Result{}, fault.New(fault.CodeInvalid, "policy.technician_certification", "member and certification kind are required")
	}
	if ctx.Status != "valid" {
		return deny("certification_inactive", "required certification is not active"), nil
	}
	if ctx.Now.Before(ctx.ValidFrom) || !ctx.Now.Before(ctx.ValidUntil) {
		return deny("certification_outside_validity", "certification is not valid at departure time"), nil
	}
	if !ctx.Flags["medical_clearance"] {
		return deny("medical_clearance", "medical clearance is missing"), nil
	}
	return allow("technician member holds a valid certification"), nil
}

var _ = time.Second
var _ = fault.CodeInvalid
