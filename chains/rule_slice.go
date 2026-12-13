// SPDX-License-Identifier: MIT

package chains

import (
	"fmt"
	"reflect"
	"sync"

	safeReflect "github.com/Emin-ACIKGOZ/go-skrub/internal/skrubreflect"
	"github.com/Emin-ACIKGOZ/go-skrub/pkg/core"
)

// flyweightCache is a per-call cache of element rules. A cache is owned by one
// Validate call at a time; the pool only recycles it between calls of the same
// SliceRule, so cached rules always match the same element templates.
type flyweightCache struct {
	rules      []core.Rule
	rebindable []core.Rebindable
}

func (c *flyweightCache) get(n int) ([]core.Rule, []core.Rebindable) {
	if cap(c.rules) < n {
		c.rules = make([]core.Rule, n)
		c.rebindable = make([]core.Rebindable, n)
	}
	c.rules = c.rules[:n]
	c.rebindable = c.rebindable[:n]
	return c.rules, c.rebindable
}

// SliceRule is a goroutine-safe validation rule for slice values.
// Configuration and templates are immutable after construction. Element rules
// live in a pool of per-call caches: a cache is used by exactly one Validate
// call at a time, so concurrent callers never share mutable rule state, while
// sequential calls reuse the bound rule instances.
type SliceRule struct {
	config           *core.ChainConfig
	target           any
	name             string
	elementTemplates []core.Template
	cachePool        sync.Pool
}

// NewSliceRule creates a SliceRule from the given config, target, name,
// and element templates for recursive validation.
func NewSliceRule(config *core.ChainConfig, target any, name string, elementTemplates []core.Template) *SliceRule {
	return &SliceRule{
		config:           config,
		target:           target,
		name:             name,
		elementTemplates: elementTemplates,
		cachePool:        sync.Pool{New: func() any { return &flyweightCache{} }},
	}
}

// SetTarget updates the validation target, enabling the flyweight pattern.
// It must not be called concurrently with Validate on the same rule; bind a
// separate rule per concurrent fixed target instead.
func (r *SliceRule) SetTarget(target any) {
	r.target = target
}

// Validate executes all slice-level validators and recursively validates
// each element. It is goroutine-safe: each call uses its own flyweight cache.
func (r *SliceRule) Validate(ctx *core.Context) error {
	if ctx == nil {
		ctx = core.NewContext(core.Config{})
	}

	val, isNil, err := r.resolveTarget()
	if err != nil {
		return err
	}
	if isNil {
		if len(r.config.Validators) == 0 {
			return nil
		}
		return nilValueError(ctx, r.name)
	}

	for _, fn := range r.config.Validators {
		if fe := fn(ctx, val.Interface()); fe != nil {
			return r.wrapError(ctx, fe)
		}
	}

	if r.name != "" {
		if err := ctx.Push(r.name); err != nil {
			return err
		}
		defer ctx.Pop()
	}

	return r.validateElements(ctx, val)
}

func (r *SliceRule) resolveTarget() (reflect.Value, bool, error) {
	val := reflect.ValueOf(r.target)
	for val.Kind() == reflect.Pointer || val.Kind() == reflect.Interface {
		if val.IsNil() {
			return reflect.Value{}, true, nil
		}
		val = val.Elem()
	}
	if val.Kind() != reflect.Slice {
		return reflect.Value{}, false, core.ErrMisuse
	}
	return val, false, nil
}

func (r *SliceRule) validateElements(ctx *core.Context, val reflect.Value) error {
	tmplCount := len(r.elementTemplates)
	if tmplCount == 0 {
		return nil
	}

	// The flyweight cache belongs to this Validate call only. Sharing it across
	// calls would reintroduce the data race this design fixes: SetTarget mutates
	// rule state, so two goroutines must never share a mutable element rule.
	cache := r.cachePool.Get().(*flyweightCache)
	defer r.cachePool.Put(cache)
	rules, rebindable := cache.get(tmplCount)

	for i := 0; i < val.Len(); i++ {
		elem := val.Index(i)
		if elem.Kind() == reflect.Pointer && elem.IsNil() {
			continue
		}

		if err := ctx.PushIndex(i); err != nil {
			return err
		}

		err := r.validateElement(ctx, elem, rules, rebindable)
		ctx.Pop()
		if err != nil {
			return err
		}
	}
	return nil
}

// validateElement applies every element template to one slice element using
// the caller-owned flyweight cache.
func (r *SliceRule) validateElement(ctx *core.Context, elem reflect.Value, rules []core.Rule, rebindable []core.Rebindable) error {
	bindTarget := safeReflect.ResolveValue(elem)
	for j, tmpl := range r.elementTemplates {
		if isNilRuleInterface(tmpl) {
			return fmt.Errorf("skrub: nil element template: %w", core.ErrMisuse)
		}
		if rules[j] == nil {
			// First element in this call: bind a fresh rule.
			rules[j] = tmpl.Bind(bindTarget, "")
			if rb, ok := rules[j].(core.Rebindable); ok {
				rebindable[j] = rb
			}
		} else if rebindable[j] != nil {
			// Reuse within this call: the rule is not visible to other calls.
			rebindable[j].SetTarget(bindTarget)
		} else {
			rules[j] = tmpl.Bind(bindTarget, "")
		}

		if err := rules[j].Validate(ctx); err != nil {
			if ctx.IsAccumulating() {
				recordFieldErrors(ctx, err)
				continue
			}
			return err
		}
	}
	return nil
}

func (r *SliceRule) wrapError(ctx *core.Context, fe *core.FieldError) error {
	path := r.name
	if ctx != nil {
		if p := ctx.String(); p != "" {
			path = p
		}
	}
	return &core.FieldError{
		Path:   path,
		Value:  fe.Value,
		Reason: fe.Reason,
		Cause:  fe.Cause,
	}
}
