package policy

import (
	"corridorops/internal/fault"
	"time"
)

func EvaluateEntryPermitCanBeSubmitted(ctx Context) (Result, error) {
	if err := requireTenant(ctx, "policy.entrypermit_submit"); err != nil {
		return Result{}, err
	}
	if ctx.Status != "draft" {
		return deny("entrypermit_state", "only draft entry_permits can be submitted"), nil
	}
	required := []string{"plan_approved", "vehicle_reserved", "technician_complete", "window_confirmed"}
	missing := []string{}
	for _, key := range required {
		if !ctx.Flags[key] {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		result := deny("entrypermit_incomplete", "entrypermit prerequisites are incomplete")
		result.IDs = missing
		return result, nil
	}
	return allow("entrypermit can be submitted"), nil
}

var _ = time.Second
var _ = fault.CodeInvalid
