// SPDX-License-Identifier: MIT

package chains

import (
	"reflect"

	"github.com/Emin-ACIKGOZ/go-skrub/pkg/core"
)

// maxResolveDepth bounds pointer/interface unwrapping and Valuer delegation so
// pathological target shapes cannot loop forever.
const maxResolveDepth = 32

// valuerType lets resolveValue test for core.Valuer without boxing the value
// into an interface on the common string/int path.
var valuerType = reflect.TypeOf((*core.Valuer)(nil)).Elem()

// resolveStringTarget resolves a string target across pointer/interface chains,
// named string types, and core.Valuer implementations. It reports isNil when a
// nil pointer/interface is encountered.
func resolveStringTarget(target any) (string, bool, error) {
	// Fast path for the most common bound target; avoids reflection entirely.
	if p, ok := target.(*string); ok {
		if p == nil {
			return "", true, nil
		}
		return *p, false, nil
	}
	v, isNil, err := resolveValue(target, 0)
	if err != nil || isNil {
		return "", isNil, err
	}
	if v.Kind() == reflect.String {
		return v.String(), false, nil
	}
	return "", false, core.ErrMisuse
}

// resolveIntTarget resolves an integer target across pointer/interface chains,
// named integer types, and core.Valuer implementations. It reports isNil when a
// nil pointer/interface is encountered. Values outside the int range are
// rejected rather than silently truncated.
func resolveIntTarget(target any) (int, bool, error) {
	// Fast path for the most common bound target; avoids reflection entirely.
	if p, ok := target.(*int); ok {
		if p == nil {
			return 0, true, nil
		}
		return *p, false, nil
	}
	v, isNil, err := resolveValue(target, 0)
	if err != nil || isNil {
		return 0, isNil, err
	}
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n := int(v.Int())
		if int64(n) != v.Int() {
			return 0, false, core.ErrMisuse
		}
		return n, false, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		u := v.Uint()
		if u > uint64(^uint(0)>>1) {
			return 0, false, core.ErrMisuse
		}
		// Range checked above; the conversion cannot overflow.
		return int(u), false, nil
	default:
		return 0, false, core.ErrMisuse
	}
}

// resolveValue unwraps pointers/interfaces and delegates through core.Valuer
// until it reaches a concrete value. The returned bool reports a nil pointer or
// interface encountered on the way.
//
//nolint:cyclop // Bounded pointer/Valuer unwrapping is one explicit state machine.
func resolveValue(target any, depth int) (reflect.Value, bool, error) {
	if depth > maxResolveDepth {
		return reflect.Value{}, false, core.ErrMisuse
	}
	v := reflect.ValueOf(target)
	if !v.IsValid() {
		return reflect.Value{}, false, core.ErrMisuse
	}
	for i := 0; i <= maxResolveDepth; i++ {
		if isNilableKind(v.Kind()) && v.IsNil() {
			return reflect.Value{}, true, nil
		}
		if v.CanInterface() && v.Type().Implements(valuerType) {
			if valuer, ok := v.Interface().(core.Valuer); ok {
				return resolveValue(valuer.Unwrap(), depth+1)
			}
		}
		if v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
			v = v.Elem()
			continue
		}
		return v, false, nil
	}
	return reflect.Value{}, false, core.ErrMisuse
}

// nilValueError reports a nil target that was expected to hold a value.
// Callers use it when a nil pointer reaches a rule with active validators;
// omitempty/omitnil/omitzero wrappers skip before reaching this point.
func nilValueError(ctx *core.Context, name string) error {
	path := name
	if ctx != nil {
		if p := ctx.String(); p != "" {
			path = p
		}
	}
	return &core.FieldError{Path: path, Reason: core.ReasonRequired}
}

func isNilableKind(k reflect.Kind) bool {
	switch k {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return true
	default:
		return false
	}
}
