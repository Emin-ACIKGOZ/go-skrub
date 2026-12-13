// SPDX-License-Identifier: MIT

package adapters

import (
	"fmt"
	"reflect"

	"github.com/Emin-ACIKGOZ/go-skrub/pkg/core"
)

// UUIDStringer defines the minimal interface required for a UUID type (a String() method).
// This ensures compatibility across various UUID library implementations.
type UUIDStringer interface {
	String() string
}

// UUIDAdapter wraps any UUID-like type to make it compatible with validation chains,
// primarily chains that operate on strings (e.g., chains.StringChain).
//
// Implementing core.Valuer allows the validation engine to "unwrap" the UUID
// value into a string representation for validation.
type UUIDAdapter struct {
	// Val is the underlying UUID-like value. It must implement String().
	Val UUIDStringer
}

// Unwrap satisfies the core.Valuer interface.
//
// Unwrap returns the string representation of the underlying UUID value.
// If the underlying value is nil, Unwrap returns an empty string.
func (u *UUIDAdapter) Unwrap() any {
	if u == nil || u.Val == nil {
		return ""
	}
	return u.Val.String()
}

// UUID creates and returns a new UUIDAdapter for a UUID value that implements UUIDStringer.
//
// Example:
//
//	skrub.String(adapters.UUID(myID), "id").UUID()
func UUID(u UUIDStringer) *UUIDAdapter {
	return &UUIDAdapter{Val: u}
}

// UUIDPtrE creates a UUIDAdapter for a value or pointer that implements
// UUIDStringer (or fmt.Stringer). It reports an unsupported input instead of
// silently converting it to an empty string.
//
// A nil input is a valid nil UUID and produces an adapter whose Unwrap is "".
func UUIDPtrE(u any) (*UUIDAdapter, error) {
	if u == nil {
		return &UUIDAdapter{Val: nil}, nil
	}
	// A typed nil pointer must not be stored as a non-nil Stringer: calling
	// String() on it would panic. Treat it as a nil UUID.
	v := reflect.ValueOf(u)
	if v.Kind() == reflect.Pointer && v.IsNil() {
		return &UUIDAdapter{Val: nil}, nil
	}

	// Try to assert to the specific UUID Stringer interface.
	if s, ok := u.(UUIDStringer); ok {
		return &UUIDAdapter{Val: s}, nil
	}

	// Fallback check for standard fmt.Stringer interface.
	if s, ok := u.(fmt.Stringer); ok {
		return &UUIDAdapter{Val: s}, nil
	}

	return nil, fmt.Errorf("skrub: UUIDPtrE unsupported type %T: %w", u, core.ErrMisuse)
}

// UUIDPtr creates and returns a new UUIDAdapter for a value or pointer to a value
// that implements UUIDStringer.
//
// Unsupported inputs return nil. Pass the adapter to a validation chain only
// after checking for nil; for an explicit error, use UUIDPtrE.
//
// Example:
//
//	skrub.String(adapters.UUIDPtr(ptrToID), "id").UUID()
func UUIDPtr(u any) *UUIDAdapter {
	adapter, err := UUIDPtrE(u)
	if err != nil {
		return nil
	}
	return adapter
}
