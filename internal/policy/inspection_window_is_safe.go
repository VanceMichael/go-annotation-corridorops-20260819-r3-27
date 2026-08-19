package policy

import (
	"corridorops/internal/fault"
	"time"
)

func EvaluateInspectionWindowIsSafe(ctx Context) (Result, error) {
	if err := requireTenant(ctx, "policy.inspection_window"); err != nil {
		return Result{}, err
	}
	if ctx.StartsAt.IsZero() || ctx.EndsAt.IsZero() || !ctx.StartsAt.Before(ctx.EndsAt) {
		return deny("invalid_window", "inspection window must have an increasing time range"), nil
	}
	if ctx.Confidence < 70 {
		return deny("forecast_uncertain", "forecast confidence is below the operating threshold"), nil
	}
	if ctx.GasPPM > 70 || ctx.WaterLevelCM > 250 {
		return deny("unsafe_environment", "gas concentration or water ingress exceeds the corridor safety limit"), nil
	}
	result := allow("inspection window is safe for planning")
	result.Quantity = int64(ctx.Confidence)
	return result, nil
}

var _ = time.Second
var _ = fault.CodeInvalid
