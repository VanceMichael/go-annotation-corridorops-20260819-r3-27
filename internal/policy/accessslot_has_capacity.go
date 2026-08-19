package policy

import (
	"corridorops/internal/fault"
	"time"
)

func EvaluateAccessSlotHasCapacity(ctx Context) (Result, error) {
	if err := requireTenant(ctx, "policy.accessslot_capacity"); err != nil {
		return Result{}, err
	}
	if ctx.Capacity < 0 || ctx.Used < 0 || ctx.Requested <= 0 {
		return Result{}, fault.New(fault.CodeInvalid, "policy.accessslot_capacity", "capacity values are invalid")
	}
	if ctx.Used > ctx.Capacity {
		return Result{}, fault.New(fault.CodePrecondition, "policy.accessslot_capacity", "stored usage already exceeds capacity")
	}
	remaining := ctx.Capacity - ctx.Used
	if ctx.Requested > remaining {
		result := deny("accessslot_full", "maintenance accessslot does not have enough capacity")
		result.Quantity = remaining
		return result, nil
	}
	result := allow("maintenance accessslot has capacity")
	result.Quantity = remaining - ctx.Requested
	return result, nil
}

var _ = time.Second
var _ = fault.CodeInvalid
