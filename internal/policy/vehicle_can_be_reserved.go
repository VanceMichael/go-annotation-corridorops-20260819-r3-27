package policy

import (
	"corridorops/internal/fault"
	"time"
)

func EvaluateVehicleCanBeReserved(ctx Context) (Result, error) {
	if err := requireTenant(ctx, "policy.vehicle_reservation"); err != nil {
		return Result{}, err
	}
	if ctx.Status != "available" {
		return deny("vehicle_unavailable", "vehicle is not available"), nil
	}
	if !ctx.Flags["inspection_valid"] || !ctx.Flags["insurance_valid"] {
		return deny("vehicle_documents", "vehicle inspection or insurance is not valid"), nil
	}
	if ctx.Capacity < ctx.Requested {
		return deny("vehicle_capacity", "vehicle cannot carry the requested technician and cargo"), nil
	}
	if !ctx.Deadline.IsZero() && !ctx.Now.Before(ctx.Deadline) {
		return deny("vehicle_inspection_due", "vehicle inspection has expired"), nil
	}
	return allow("vehicle can be reserved"), nil
}

var _ = time.Second
var _ = fault.CodeInvalid
