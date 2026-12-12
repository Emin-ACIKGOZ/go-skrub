// SPDX-License-Identifier: MIT

package defs

import (
	"fmt"
	"strconv"
	"sync"

	"github.com/Emin-ACIKGOZ/go-skrub/pkg/core"
)

// TagTemplateFunc is a factory that creates a core.Template from a tag parameter.
// The param is the value after '=' in the tag (e.g., "5" from "min=5").
type TagTemplateFunc func(param string) (core.Template, error)

// tagValidatorRegistry maps tag names to Template factories for tag-based
// struct validation. It lives in defs so the struct-tag builder can consult it
// without importing the root package.
var tagValidatorRegistry sync.Map // map[string]TagTemplateFunc

// RegisterTagValidator registers a tag name that can be used in struct field
// "validate" tags. The factory receives the tag parameter (empty string if no
// parameter was provided) and must return a core.Template that performs the
// validation.
func RegisterTagValidator(tagName string, factory TagTemplateFunc) {
	if factory == nil {
		return
	}
	tagValidatorRegistry.Store(tagName, factory)
}

// ResolveTag returns a core.Template for the given tag name and parameter.
func ResolveTag(tagName, param string) (core.Template, error) {
	factoryIface, ok := tagValidatorRegistry.Load(tagName)
	if !ok {
		return nil, fmt.Errorf("unknown validation tag %q", tagName)
	}
	factory, ok := factoryIface.(TagTemplateFunc)
	if !ok || factory == nil {
		return nil, fmt.Errorf("invalid factory for validation tag %q: %w", tagName, core.ErrMisuse)
	}
	return factory(param)
}

// init registers the default built-in tag validators.
//
//nolint:cyclop // Each registration is a simple factory; the size is unavoidable
func init() {
	// String validators
	RegisterTagValidator("required", func(_ string) (core.Template, error) {
		return NewStringDef().NotEmpty(), nil
	})
	RegisterTagValidator("min", func(param string) (core.Template, error) {
		n, err := strconv.Atoi(param)
		if err != nil {
			return nil, fmt.Errorf("invalid min parameter %q: %w", param, err)
		}
		return NewStringDef().Min(n), nil
	})
	RegisterTagValidator("max", func(param string) (core.Template, error) {
		n, err := strconv.Atoi(param)
		if err != nil {
			return nil, fmt.Errorf("invalid max parameter %q: %w", param, err)
		}
		return NewStringDef().Max(n), nil
	})
	RegisterTagValidator("len", func(param string) (core.Template, error) {
		n, err := strconv.Atoi(param)
		if err != nil {
			return nil, fmt.Errorf("invalid len parameter %q: %w", param, err)
		}
		return NewStringDef().Min(n).Max(n), nil
	})
	RegisterTagValidator("email", func(_ string) (core.Template, error) {
		return NewStringDef().Email(), nil
	})
	RegisterTagValidator("url", func(_ string) (core.Template, error) {
		return NewStringDef().URL(), nil
	})
	RegisterTagValidator("uuid", func(_ string) (core.Template, error) {
		return NewStringDef().UUID(), nil
	})
	RegisterTagValidator("ip", func(_ string) (core.Template, error) {
		return NewStringDef().IP(), nil
	})
	RegisterTagValidator("ipv4", func(_ string) (core.Template, error) {
		return NewStringDef().IPv4(), nil
	})
	RegisterTagValidator("ipv6", func(_ string) (core.Template, error) {
		return NewStringDef().IPv6(), nil
	})

	// Integer-compatible validators
	RegisterTagValidator("gte", func(param string) (core.Template, error) {
		n, err := strconv.Atoi(param)
		if err != nil {
			return nil, fmt.Errorf("invalid gte parameter %q: %w", param, err)
		}
		return NewIntDef().Min(n), nil
	})
	RegisterTagValidator("gt", func(param string) (core.Template, error) {
		n, err := exclusiveBoundParam("gt", param, true)
		if err != nil {
			return nil, err
		}
		return NewIntDef().Min(n), nil
	})
	RegisterTagValidator("lte", func(param string) (core.Template, error) {
		n, err := strconv.Atoi(param)
		if err != nil {
			return nil, fmt.Errorf("invalid lte parameter %q: %w", param, err)
		}
		return NewIntDef().Max(n), nil
	})
	RegisterTagValidator("lt", func(param string) (core.Template, error) {
		n, err := exclusiveBoundParam("lt", param, false)
		if err != nil {
			return nil, err
		}
		return NewIntDef().Max(n), nil
	})
	RegisterTagValidator("eq", func(param string) (core.Template, error) {
		n, err := strconv.Atoi(param)
		if err != nil {
			return nil, fmt.Errorf("invalid eq parameter %q: %w", param, err)
		}
		return NewIntDef().Equal(n), nil
	})
	RegisterTagValidator("ne", func(param string) (core.Template, error) {
		n, err := strconv.Atoi(param)
		if err != nil {
			return nil, fmt.Errorf("invalid ne parameter %q: %w", param, err)
		}
		return NewIntDef().NotEqual(n), nil
	})

	// Slice validators
	RegisterTagValidator("min_len", func(param string) (core.Template, error) {
		n, err := strconv.Atoi(param)
		if err != nil {
			return nil, fmt.Errorf("invalid min_len parameter %q: %w", param, err)
		}
		return NewSliceDef().MinLen(n), nil
	})
	RegisterTagValidator("max_len", func(param string) (core.Template, error) {
		n, err := strconv.Atoi(param)
		if err != nil {
			return nil, fmt.Errorf("invalid max_len parameter %q: %w", param, err)
		}
		return NewSliceDef().MaxLen(n), nil
	})
}
