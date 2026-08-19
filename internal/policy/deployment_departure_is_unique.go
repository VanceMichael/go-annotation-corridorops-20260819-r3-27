package policy

import (
	"corridorops/internal/fault"
	"time"
)

func EvaluateDeploymentDepartureIsUnique(ctx Context) (Result, error) {
	if err := requireTenant(ctx, "policy.deployment_unique"); err != nil {
		return Result{}, err
	}
	if ctx.ResourceID == "" {
		return Result{}, fault.New(fault.CodeInvalid, "policy.deployment_unique", "deployment ID is required")
	}
	duplicates := []string{}
	for _, id := range ctx.ExistingIDs {
		if id != ctx.ResourceID {
			duplicates = append(duplicates, id)
		}
	}
	if len(duplicates) > 0 {
		result := deny("duplicate_departure", "vehicle already has another departure in the window")
		result.IDs = cloneStrings(duplicates)
		return result, nil
	}
	return allow("vehicle departure is unique in the window"), nil
}

var _ = time.Second
var _ = fault.CodeInvalid
