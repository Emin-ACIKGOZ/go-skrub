// SPDX-License-Identifier: MIT

package chains

import (
	"reflect"

	"github.com/Emin-ACIKGOZ/go-skrub/pkg/core"
)

// omitValue extracts the field value from a target that is normally the address
// of a field. It unwraps pointer/interface chains to the ultimate value and
// reports whether the field itself was a pointer/interface. The ok result is
// false when a nil pointer/interface was encountered.
func omitValue(target any) (base reflect.Value, wasPointer, ok bool) {
	rv := reflect.ValueOf(target)
	if !rv.IsValid() {
		return reflect.Value{}, false, false
	}
	if rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return reflect.Value{}, false, false
		}
		rv = rv.Elem()
	}
	if rv.Kind() == reflect.Pointer || rv.Kind() == reflect.Interface {
		wasPointer = true
	}
	for rv.Kind() == reflect.Pointer || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return reflect.Value{}, wasPointer, false
		}
		rv = rv.Elem()
	}
	return rv, wasPointer, true
}

// hasValue mirrors go-validator v10.30.1 hasValue: a non-nil pointer is present
// even when it points at a zero value; slices/maps are present when non-nil
// (including non-nil empty collections).
func hasValue(v reflect.Value, wasPointer bool) bool {
	switch v.Kind() {
	case reflect.Slice, reflect.Map, reflect.Chan, reflect.Func:
		return !v.IsNil()
	case reflect.Pointer, reflect.Interface:
		return !v.IsNil()
	default:
		return wasPointer || !v.IsZero()
	}
}

// hasNotZeroValue mirrors go-validator v10.30.1 hasNotZeroValue: slices/maps
// must be non-nil AND non-empty; a pointer to a zero value is zero.
func hasNotZeroValue(v reflect.Value, _ bool) bool {
	switch v.Kind() {
	case reflect.Slice, reflect.Map:
		return !v.IsNil() && v.Len() > 0
	case reflect.Chan, reflect.Func:
		return !v.IsNil()
	default:
		return !v.IsZero()
	}
}

// OmitEmptyRule wraps a Rule and skips validation when go-validator's omitempty
// would skip: nil pointers/interfaces/collections and zero scalars. A non-nil
// pointer is present even when it points at a zero value; a non-nil empty
// slice/map is present (use omitzero for length-zero collections).
type OmitEmptyRule struct {
	inner  core.Rule
	target any
}

// NewOmitEmptyRule creates a new OmitEmptyRule wrapping the given rule.
func NewOmitEmptyRule(inner core.Rule, target any) *OmitEmptyRule {
	return &OmitEmptyRule{inner: inner, target: target}
}

// Validate implements core.Rule. Skips if the target value is empty.
func (r *OmitEmptyRule) Validate(ctx *core.Context) error {
	if isNilRuleInterface(r.inner) {
		return core.ErrMisuse
	}
	if ctx == nil {
		ctx = core.NewContext(core.Config{})
	}
	if r.isEmpty() {
		return nil
	}
	return r.inner.Validate(ctx)
}

func (r *OmitEmptyRule) isEmpty() bool {
	base, wasPointer, ok := omitValue(r.target)
	if !ok {
		return true
	}
	return !hasValue(base, wasPointer)
}

// OmitNilRule skips validation only if the field value (or a pointer in its
// chain) is nil. Unlike OmitEmptyRule, it does NOT skip zero values like 0 or
// "" and does not skip a non-nil pointer to a zero value.
type OmitNilRule struct {
	inner  core.Rule
	target any
}

// NewOmitNilRule creates a new OmitNilRule wrapping the given rule.
func NewOmitNilRule(inner core.Rule, target any) *OmitNilRule {
	return &OmitNilRule{inner: inner, target: target}
}

// Validate implements core.Rule. Skips if the target value is nil.
func (r *OmitNilRule) Validate(ctx *core.Context) error {
	if isNilRuleInterface(r.inner) {
		return core.ErrMisuse
	}
	if ctx == nil {
		ctx = core.NewContext(core.Config{})
	}
	if r.isNil() {
		return nil
	}
	return r.inner.Validate(ctx)
}

func (r *OmitNilRule) isNil() bool {
	base, _, ok := omitValue(r.target)
	if !ok {
		return true
	}
	switch base.Kind() {
	case reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return base.IsNil()
	default:
		return false
	}
}

// OmitZeroRule skips validation when go-validator's omitzero would skip: zero
// scalars/structs, non-nil pointers to zero values, and nil or empty
// slices/maps. It is stronger than OmitEmptyRule for collections.
type OmitZeroRule struct {
	inner  core.Rule
	target any
}

// NewOmitZeroRule creates a new OmitZeroRule wrapping the given rule.
func NewOmitZeroRule(inner core.Rule, target any) *OmitZeroRule {
	return &OmitZeroRule{inner: inner, target: target}
}

// Validate implements core.Rule. Skips if the target value is zero.
func (r *OmitZeroRule) Validate(ctx *core.Context) error {
	if isNilRuleInterface(r.inner) {
		return core.ErrMisuse
	}
	if ctx == nil {
		ctx = core.NewContext(core.Config{})
	}
	if r.isZero() {
		return nil
	}
	return r.inner.Validate(ctx)
}

func (r *OmitZeroRule) isZero() bool {
	base, wasPointer, ok := omitValue(r.target)
	if !ok {
		return true
	}
	return !hasNotZeroValue(base, wasPointer)
}

// IsDefaultRule passes validation only when the value IS the default according
// to go-validator's hasValue (the opposite of required). A non-nil pointer to
// a zero value is not the default.
type IsDefaultRule struct {
	inner  core.Rule
	target any
}

// NewIsDefaultRule creates a new IsDefaultRule wrapping the given rule.
func NewIsDefaultRule(inner core.Rule, target any) *IsDefaultRule {
	return &IsDefaultRule{inner: inner, target: target}
}

// Validate implements core.Rule. Passes only if the target value is zero.
func (r *IsDefaultRule) Validate(ctx *core.Context) error {
	if isNilRuleInterface(r.inner) {
		return core.ErrMisuse
	}
	if r.isZero() {
		return nil
	}
	path := ""
	if ctx != nil {
		path = ctx.String()
	}
	return &core.FieldError{
		Path:   path,
		Value:  r.target,
		Reason: "value is not default",
	}
}

func (r *IsDefaultRule) isZero() bool {
	base, wasPointer, ok := omitValue(r.target)
	if !ok {
		return true
	}
	// isdefault is the opposite of required/hasValue. A non-nil pointer to a
	// zero value is not the default.
	return !hasValue(base, wasPointer)
}

// OrRule tries each alternative Rule in order and returns success
// on the first passing alternative. Matches go-validator's | operator.
type OrRule struct {
	alternatives []core.Rule
}

// NewOrRule creates a new OrRule.
func NewOrRule(alternatives []core.Rule) *OrRule {
	return &OrRule{alternatives: alternatives}
}

// Validate implements core.Rule. Tries each alternative; first success wins.
func (r *OrRule) Validate(ctx *core.Context) error {
	if ctx == nil {
		ctx = core.NewContext(core.Config{})
	}
	if len(r.alternatives) == 0 {
		return core.ErrMisuse
	}
	if len(r.alternatives) == 1 {
		if isNilRuleInterface(r.alternatives[0]) {
			return core.ErrMisuse
		}
		return r.alternatives[0].Validate(ctx)
	}
	for _, alt := range r.alternatives {
		if isNilRuleInterface(alt) {
			continue
		}
		if err := alt.Validate(ctx); err == nil {
			return nil
		}
	}
	last := r.alternatives[len(r.alternatives)-1]
	if isNilRuleInterface(last) {
		return core.ErrMisuse
	}
	return last.Validate(ctx)
}
