package policy

import (
	"corridorops/internal/fault"
	"time"
)

func EvaluateEntryPermitCanBeActivated(ctx Context) (Result, error) {
	if err := requireTenant(ctx, "policy.entrypermit_activate"); err != nil {
		return Result{}, err
	}
	if ctx.Status != "approved" {
		return deny("entrypermit_state", "only approved entry_permits can be activated"), nil
	}
	if ctx.Now.Before(ctx.StartsAt) || !ctx.Now.Before(ctx.EndsAt) {
		return deny("entrypermit_window", "entrypermit can only activate inside its confirmed window"), nil
	}
	if !ctx.Flags["vehicle_ready"] || !ctx.Flags["technician_checked_in"] {
		return deny("departure_not_ready", "vehicle and technician must be ready"), nil
	}
	if ctx.Flags["inspection_suspended"] {
		return deny("inspection_suspended", "corridor dispatcher suspended departures"), nil
	}
	return allow("entrypermit can be activated"), nil
}

var _ = time.Second
var _ = fault.CodeInvalid
