package policy

import (
	"corridorops/internal/fault"
	"time"
)

func EvaluateDeploymentFitsVehicle(ctx Context) (Result, error) {
	if err := requireTenant(ctx, "policy.deployment_capacity"); err != nil {
		return Result{}, err
	}
	if ctx.Requested < 0 || ctx.Used < 0 || ctx.Capacity < 0 {
		return Result{}, fault.New(fault.CodeInvalid, "policy.deployment_capacity", "capacity cannot be negative")
	}
	total := ctx.Used + ctx.Requested
	for _, value := range ctx.Values {
		if value < 0 {
			return Result{}, fault.New(fault.CodeInvalid, "policy.deployment_capacity", "manifest quantity cannot be negative")
		}
		total += value
	}
	if total > ctx.Capacity {
		result := deny("deployment_over_capacity", "deployment manifest exceeds vehicle capacity")
		result.Quantity = total - ctx.Capacity
		return result, nil
	}
	result := allow("deployment manifest fits vehicle capacity")
	result.Quantity = ctx.Capacity - total
	return result, nil
}

var _ = time.Second
var _ = fault.CodeInvalid
