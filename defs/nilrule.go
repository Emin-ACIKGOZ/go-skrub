// SPDX-License-Identifier: MIT

package defs

import "reflect"

// isNilTemplate reports whether t is nil or a typed nil implementation.
func isNilTemplate(t any) bool {
	if t == nil {
		return true
	}
	v := reflect.ValueOf(t)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
}
