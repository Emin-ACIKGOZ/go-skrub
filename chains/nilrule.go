// SPDX-License-Identifier: MIT

package chains

import "reflect"

// isNilRuleInterface reports whether r is nil or a typed nil implementation.
// It exists so guards catch typed-nil pointers, not only nil interfaces.
func isNilRuleInterface(r any) bool {
	if r == nil {
		return true
	}
	v := reflect.ValueOf(r)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
}
