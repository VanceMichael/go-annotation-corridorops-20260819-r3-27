package policy

import (
	"corridorops/internal/fault"
	"time"
)

func EvaluateEntryPermitExpiryIsBounded(ctx Context) (Result, error) {
	if err := requireTenant(ctx, "policy.entrypermit_expiry"); err != nil {
		return Result{}, err
	}
	if ctx.StartsAt.IsZero() || ctx.EndsAt.IsZero() || ctx.Deadline.IsZero() {
		return Result{}, fault.New(fault.CodeInvalid, "policy.entrypermit_expiry", "window and expiry are required")
	}
	if ctx.Deadline.After(ctx.EndsAt) {
		return deny("entrypermit_expiry", "entrypermit expiry cannot exceed inspection window"), nil
	}
	if ctx.Deadline.Before(ctx.StartsAt) {
		return deny("entrypermit_expiry", "entrypermit expiry cannot precede inspection window"), nil
	}
	if ctx.Deadline.Sub(ctx.StartsAt) > 12*time.Hour {
		return deny("entrypermit_duration", "entrypermit duration cannot exceed twelve hours"), nil
	}
	return allow("entrypermit expiry is bounded by the operating window"), nil
}

var _ = time.Second
var _ = fault.CodeInvalid
