// SPDX-License-Identifier: MIT

package chains

import (
	"fmt"
	"reflect"
	"sort"

	"github.com/Emin-ACIKGOZ/go-skrub/pkg/core"
)

// MapConstraints describes validators that apply to the map itself rather than
// to its entries.
type MapConstraints struct {
	Required bool
	MinLen   int
	MaxLen   int
	HasMin   bool
	HasMax   bool
}

// MapRule validates map entries by applying separate rules to keys and values.
// Matches go-validator's dive,keys/endkeys behavior.
type MapRule struct {
	keyTpl      core.Template // validates keys (tags between keys and endkeys)
	valTpl      core.Template // validates values (tags after endkeys)
	target      any
	name        string
	constraints MapConstraints
}

// NewMapRule creates a new MapRule without map-level constraints.
func NewMapRule(keyTpl, valTpl core.Template, target any, name string) *MapRule {
	return &MapRule{keyTpl: keyTpl, valTpl: valTpl, target: target, name: name}
}

// NewMapRuleWithConstraints creates a MapRule with map-level constraints.
func NewMapRuleWithConstraints(keyTpl, valTpl core.Template, target any, name string, constraints MapConstraints) *MapRule {
	return &MapRule{
		keyTpl:      keyTpl,
		valTpl:      valTpl,
		target:      target,
		name:        name,
		constraints: constraints,
	}
}

type mapEntry struct {
	key   reflect.Value
	label string
}

// Validate iterates map entries and validates each key and value.
//
// Map iteration order is unspecified, so entries are sorted by their rendered
// key. This makes short-circuit results deterministic and keeps error paths
// readable for non-string keys.
func (r *MapRule) Validate(ctx *core.Context) error {
	if ctx == nil {
		ctx = core.NewContext(core.Config{})
	}

	val, err := r.resolveMap()
	if err != nil {
		return err
	}

	if r.name != "" {
		if err := ctx.Push(r.name); err != nil {
			return err
		}
		defer ctx.Pop()
	}

	if err := r.checkMapLevel(ctx, val); err != nil {
		return err
	}
	if !val.IsValid() || val.IsNil() {
		return nil
	}

	for _, entry := range sortedEntries(val) {
		if err := r.validateEntry(ctx, val, entry); err != nil {
			return err
		}
	}
	return nil
}

// checkMapLevel applies map-level constraints. A nil map is treated as length
// zero; required takes precedence over the length reasons.
func (r *MapRule) checkMapLevel(ctx *core.Context, val reflect.Value) error {
	if !val.IsValid() || val.IsNil() {
		return r.checkNilMap(ctx)
	}
	if r.constraints.HasMin && val.Len() < r.constraints.MinLen {
		return &core.FieldError{Path: ctx.String(), Value: val.Interface(), Reason: core.ReasonMinLength}
	}
	if r.constraints.HasMax && val.Len() > r.constraints.MaxLen {
		return &core.FieldError{Path: ctx.String(), Value: val.Interface(), Reason: core.ReasonMaxLength}
	}
	return nil
}

func (r *MapRule) checkNilMap(ctx *core.Context) error {
	switch {
	case r.constraints.Required:
		return &core.FieldError{Path: ctx.String(), Reason: core.ReasonRequired}
	case r.constraints.HasMin && r.constraints.MinLen > 0:
		return &core.FieldError{Path: ctx.String(), Reason: core.ReasonMinLength}
	case r.constraints.HasMax && r.constraints.MaxLen < 0:
		return &core.FieldError{Path: ctx.String(), Reason: core.ReasonMaxLength}
	default:
		return nil
	}
}

func (r *MapRule) resolveMap() (reflect.Value, error) {
	val := reflect.ValueOf(r.target)
	for val.Kind() == reflect.Pointer || val.Kind() == reflect.Interface {
		if val.IsNil() {
			return reflect.Value{}, nil
		}
		val = val.Elem()
	}
	if val.Kind() != reflect.Map {
		return reflect.Value{}, core.ErrMisuse
	}
	return val, nil
}

func sortedEntries(val reflect.Value) []mapEntry {
	entries := make([]mapEntry, 0, val.Len())
	for _, key := range val.MapKeys() {
		entries = append(entries, mapEntry{key: key, label: mapKeyString(key)})
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].label < entries[j].label
	})
	return entries
}

func (r *MapRule) validateEntry(ctx *core.Context, val reflect.Value, entry mapEntry) error {
	if err := ctx.Push(entry.label); err != nil {
		return err
	}
	defer ctx.Pop()

	keyErr := r.validateKey(ctx, entry.key)
	if keyErr != nil {
		if !ctx.IsAccumulating() {
			return keyErr
		}
		recordFieldErrors(ctx, keyErr)
	}

	valueErr := r.validateValue(ctx, val, entry.key)
	if valueErr != nil {
		if !ctx.IsAccumulating() {
			return valueErr
		}
		recordFieldErrors(ctx, valueErr)
	}
	return nil
}

func (r *MapRule) validateKey(ctx *core.Context, key reflect.Value) error {
	if r.keyTpl == nil {
		return nil
	}
	keyRule := r.keyTpl.Bind(makeAddressable(key), "")
	return keyRule.Validate(ctx)
}

func (r *MapRule) validateValue(ctx *core.Context, val, key reflect.Value) error {
	if r.valTpl == nil {
		return nil
	}
	valRule := r.valTpl.Bind(makeAddressable(val.MapIndex(key)), "")
	return valRule.Validate(ctx)
}

// mapKeyString renders a map key as its value rather than reflect.Value.String,
// which returns "<int Value>" for non-string kinds.
func mapKeyString(key reflect.Value) string {
	if key.Kind() == reflect.String {
		return key.String()
	}
	if key.CanInterface() {
		return fmt.Sprint(key.Interface())
	}
	return key.Kind().String()
}

// makeAddressable creates an addressable copy of a reflect.Value.
// Map keys and values are not addressable in Go, but go-skrub's rule binding
// requires addressable targets. This helper creates a copy that can be addressed.
func makeAddressable(v reflect.Value) any {
	// Create a new pointer to the same type, copy the value
	ptr := reflect.New(v.Type())
	ptr.Elem().Set(v)
	return ptr.Interface()
}
