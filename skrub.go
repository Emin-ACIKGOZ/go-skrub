// SPDX-License-Identifier: MIT

package skrub

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/Emin-ACIKGOZ/go-skrub/internal/pool"
	"github.com/Emin-ACIKGOZ/go-skrub/pkg/core"
)

const (
	// DefaultPoolCapacity is sufficient for most high-concurrency environments.
	// It limits the number of Context instances to prevent unbounded memory growth.
	DefaultPoolCapacity = 128
)

var (
	// globalCtxPool manages reusable Context instances to minimize allocation churn.
	// It is configured to block when empty, providing backpressure under heavy load.
	globalCtxPool = pool.NewSafePool(pool.Config{
		Factory: func() any {
			return core.NewContext(core.Config{})
		},
		Capacity:    DefaultPoolCapacity,
		NonBlocking: false, // Blocking ensures validation requests wait for a context.
	})
)

// Validate executes a list of bound validation rules using default configuration.
// Each rule carries its own target; there is no separate target argument.
//
// Defaults: MaxDepth is 100, and recursion warnings are disabled.
func Validate(rules ...Rule) error {
	return ValidateWithConfig(core.Config{}, rules...)
}

// ValidateWithConfig executes validation rules using a custom configuration.
// This is the primary entry point for using features like OnWarning, MaxDepth,
// and error accumulation.
//
// It utilizes a SafePool to retrieve a thread-local Context, ensuring high performance
// and isolation across concurrent goroutines.
func ValidateWithConfig(cfg core.Config, rules ...Rule) error {
	// 1. Acquire a thread-local context from the global pool.
	item, err := globalCtxPool.Get()
	if err != nil {
		return err
	}
	ctx := item.(*core.Context)

	// 2. Apply the provided configuration.
	// If the user provides a custom MaxDepth, we override the pooled context's config.
	ctx.SetMaxDepth(cfg.MaxDepth)
	ctx.SetWarningThreshold(cfg.WarningThreshold, cfg.OnWarning)
	ctx.SetAccumulateErrors(cfg.AccumulateErrors)

	// 3. Ensure the context is returned to the pool after execution.
	// The Put method will automatically call ctx.Reset() via the Resetter interface.
	defer globalCtxPool.Put(ctx)

	// Execute all bound rules
	for _, rule := range rules {
		if isNilRule(rule) {
			err := fmt.Errorf("skrub: nil rule: %w", core.ErrMisuse)
			if !cfg.AccumulateErrors {
				return err
			}
			ctx.RecordError(&core.FieldError{Reason: err.Error(), Cause: core.ErrMisuse})
			continue
		}
		if err := rule.Validate(ctx); err != nil {
			if !cfg.AccumulateErrors {
				return err
			}
			// In accumulate mode, rules either record their own errors and
			// return nil, or return an error that has not been recorded. Flatten
			// ValidationErrors and fill any missing path without wrapping the
			// whole error text as a pathless aggregate.
			recordRuleError(ctx, err)
		}
	}

	if cfg.AccumulateErrors && ctx.HasErrors() {
		return ctx.Errors()
	}
	return nil
}

// recordRuleError records a rule error in accumulate mode. It flattens
// ValidationErrors and fills an empty path from the current context so callers
// receive exactly one entry per failure rather than a pathless aggregate.
func recordRuleError(ctx *core.Context, err error) {
	var aggregate core.ValidationErrors
	if errors.As(err, &aggregate) {
		for _, nested := range aggregate {
			recordRuleError(ctx, nested)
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

// isNilRule reports whether rule is nil or a typed nil pointer. Calling a
// method on a typed nil rule would otherwise panic inside user or library code.
func isNilRule(rule Rule) bool {
	if rule == nil {
		return true
	}
	v := reflect.ValueOf(rule)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
}
