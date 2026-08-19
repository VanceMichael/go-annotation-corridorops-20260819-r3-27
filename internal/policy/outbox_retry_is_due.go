package policy

import (
	"corridorops/internal/fault"
	"time"
)

func EvaluateOutboxRetryIsDue(ctx Context) (Result, error) {
	return evaluateDecisionOutboxRetryIsDue(ctx)
}

var _ = time.Second
var _ = fault.CodeInvalid
