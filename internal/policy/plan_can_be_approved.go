package policy

import (
	"corridorops/internal/fault"
	"time"
)

func EvaluatePlanCanBeApproved(ctx Context) (Result, error) {
	if err := requireTenant(ctx, "policy.plan_approval"); err != nil {
		return Result{}, err
	}
	required := []string{"window_confirmed", "access_slots_booked", "budget_reviewed", "risk_assessed"}
	missing := make([]string, 0)
	for _, key := range required {
		if !ctx.Flags[key] {
			missing = append(missing, key)
		}
	}
	if ctx.Status != "planned" {
		return deny("plan_state", "only planned plans can be approved"), nil
	}
	if len(missing) > 0 {
		result := deny("plan_incomplete", "plan prerequisites are incomplete")
		result.IDs = missing
		return result, nil
	}
	return allow("plan can be approved"), nil
}

var _ = time.Second
var _ = fault.CodeInvalid
