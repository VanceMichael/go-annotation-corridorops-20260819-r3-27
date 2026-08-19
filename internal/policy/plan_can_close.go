package policy

import (
	"corridorops/internal/fault"
	"time"
)

func EvaluatePlanCanClose(ctx Context) (Result, error) {
	if err := requireTenant(ctx, "policy.plan_close"); err != nil {
		return Result{}, err
	}
	if ctx.Status != "in_progress" {
		return deny("plan_state", "only in-progress plans can close"), nil
	}
	required := []string{"all_work_terminal", "deployment_released", "entrypermit_closed", "audit_complete"}
	missing := []string{}
	for _, key := range required {
		if !ctx.Flags[key] {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		result := deny("plan_open_dependencies", "plan still has open dependencies")
		result.IDs = missing
		return result, nil
	}
	if ctx.Cost > ctx.Budget {
		return deny("plan_cost_unsettled", "plan actual cost exceeds budget without approval"), nil
	}
	return allow("plan can close"), nil
}

var _ = time.Second
var _ = fault.CodeInvalid
