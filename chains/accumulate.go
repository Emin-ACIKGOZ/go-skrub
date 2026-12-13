// SPDX-License-Identifier: MIT

package chains

import (
	"errors"

	"github.com/Emin-ACIKGOZ/go-skrub/pkg/core"
)

// recordFieldErrors records a validation error in accumulate mode, flattening
// ValidationErrors and filling an empty path from the current context. It
// prevents the pathless aggregate duplicate that occurred when a container
// returned its accumulated errors to the entry point.
func recordFieldErrors(ctx *core.Context, err error) {
	var aggregate core.ValidationErrors
	if errors.As(err, &aggregate) {
		for _, nested := range aggregate {
			recordFieldErrors(ctx, nested)
		}
		return
	}
	var fieldErr *core.FieldError
	if errors.As(err, &fieldErr) {
		if fieldErr.Path == "" {
			copied := *fieldErr
			copied.Path = ctx.String()
			fieldErr = &copied
		}
		ctx.RecordError(fieldErr)
		return
	}
	ctx.RecordError(&core.FieldError{
		Path:   ctx.String(),
		Reason: err.Error(),
		Cause:  err,
	})
}
