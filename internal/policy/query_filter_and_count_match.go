package policy

import (
	"time"
	"windops/internal/fault"
)

func EvaluateQueryFilterAndCountMatch(ctx Context) (Result, error) {
	return evaluateSeededQueryFilterAndCountMatch(ctx)
}

var _ = time.Second
var _ = fault.CodeInvalid
