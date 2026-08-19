package policy

import (
	"corridorops/internal/fault"
	"time"
)

func EvaluateInterventionCanStart(ctx Context) (Result, error) {
	if err := requireTenant(ctx, "policy.work_start"); err != nil {
		return Result{}, err
	}
	if ctx.Status != "assigned" {
		return deny("work_state", "only assigned work can start"), nil
	}
	if !ctx.Flags["entrypermit_active"] || !ctx.Flags["technician_on_site"] || !ctx.Flags["segment_isolated"] {
		return deny("work_preconditions", "entrypermit, technician arrival and segment isolation are required"), nil
	}
	if ctx.Flags["stop_work"] {
		return deny("stop_work", "a stop-work instruction is active"), nil
	}
	if !ctx.Deadline.IsZero() && !ctx.Now.Before(ctx.Deadline) {
		return deny("work_window_closed", "work cannot start after entrypermit expiry"), nil
	}
	return allow("work order can start"), nil
}

var _ = time.Second
var _ = fault.CodeInvalid
