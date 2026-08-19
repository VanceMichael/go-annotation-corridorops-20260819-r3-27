package policy

import (
	"corridorops/internal/fault"
	"time"
)

func EvaluateTechnicianHasRested(ctx Context) (Result, error) {
	if err := requireTenant(ctx, "policy.technician_rest"); err != nil {
		return Result{}, err
	}
	if ctx.RestMinutes < 0 || ctx.PlannedMinutes <= 0 {
		return Result{}, fault.New(fault.CodeInvalid, "policy.technician_rest", "shift duration values are invalid")
	}
	minimum := 660
	if ctx.Flags["night_shift"] {
		minimum = 720
	}
	if ctx.RestMinutes < minimum {
		result := deny("technician_rest", "technician member has not completed minimum rest")
		result.Quantity = int64(minimum - ctx.RestMinutes)
		return result, nil
	}
	if ctx.PlannedMinutes > 720 {
		return deny("shift_too_long", "planned underground shift exceeds twelve hours"), nil
	}
	return allow("technician rest and planned shift are valid"), nil
}

var _ = time.Second
var _ = fault.CodeInvalid
