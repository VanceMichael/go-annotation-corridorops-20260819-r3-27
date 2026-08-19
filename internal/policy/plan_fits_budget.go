package policy

import (
	"corridorops/internal/fault"
	"time"
)

func EvaluatePlanFitsBudget(ctx Context) (Result, error) {
	if err := requireTenant(ctx, "policy.plan_budget"); err != nil {
		return Result{}, err
	}
	if ctx.Budget < 0 || ctx.Cost < 0 {
		return Result{}, fault.New(fault.CodeInvalid, "policy.plan_budget", "budget and cost cannot be negative")
	}
	total := ctx.Cost
	for _, value := range ctx.Values {
		if value < 0 {
			return Result{}, fault.New(fault.CodeInvalid, "policy.plan_budget", "line cost cannot be negative")
		}
		total += value
	}
	if total > ctx.Budget {
		result := deny("budget_exceeded", "plan cost exceeds approved budget")
		result.Quantity = total - ctx.Budget
		return result, nil
	}
	result := allow("plan is within approved budget")
	result.Quantity = ctx.Budget - total
	return result, nil
}

var _ = time.Second
var _ = fault.CodeInvalid
