// SPDX-License-Identifier: MIT

package chains

import "github.com/Emin-ACIKGOZ/go-skrub/pkg/core"

// recordFieldErrors records a validation error in accumulate mode, flattening
// ValidationErrors and filling an empty path from the current context. It
// prevents the pathless aggregate duplicate that occurred when a container
// returned its accumulated errors to the entry point.
func recordFieldErrors(ctx *core.Context, err error) {
	switch e := err.(type) {
	case *core.FieldError:
		if e.Path == "" {
			copied := *e
			copied.Path = ctx.String()
			e = &copied
		}
		ctx.RecordError(e)
	case core.ValidationErrors:
		for _, nested := range e {
			recordFieldErrors(ctx, nested)
		}
	default:
		ctx.RecordError(&core.FieldError{
			Path:   ctx.String(),
			Reason: err.Error(),
			Cause:  err,
		})
	}
}
