// SPDX-License-Identifier: MIT

package skrub_test

import (
	"sync"
	"testing"

	skrub "github.com/Emin-ACIKGOZ/go-skrub"
	"github.com/Emin-ACIKGOZ/go-skrub/pkg/core"
)

// TestPublicDefSliceRuleConcurrentReuse exercises the documented contract that a
// stateless rule may be shared across goroutines. Run with -race to detect
// shared mutable target state in the element flyweight cache.
func TestPublicDefSliceRuleConcurrentReuse(t *testing.T) {
	data := []string{"alpha", "beta", "gamma"}
	rule := skrub.DefSlice().
		MinLen(1).
		Elements(skrub.DefString().Min(3)).
		Bind(&data, "data")

	const goroutines = 32
	const iterations = 25

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				if err := skrub.Validate(&data, rule); err != nil {
					t.Errorf("unexpected validation error: %v", err)
					return
				}
			}
		}()
	}
	wg.Wait()
}

// TestPublicTaggedStructSliceConcurrentReuse covers the struct-tag path: the
// bound StructChain contains a SliceRule for the tagged slice field and must be
// safe to share across goroutines once bound.
func TestPublicTaggedStructSliceConcurrentReuse(t *testing.T) {
	type payload struct {
		Name string   `validate:"required,min=2"`
		Tags []string `validate:"min=1,dive,min=2"`
	}

	p := payload{Name: "ok", Tags: []string{"alpha", "beta"}}
	rule := skrub.DefStruct().UseTags().Bind(&p)

	const goroutines = 32
	const iterations = 25

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				if err := skrub.Validate(&p, rule); err != nil {
					t.Errorf("unexpected validation error: %v", err)
					return
				}
			}
		}()
	}
	wg.Wait()
}

// TestPublicSliceRuleConcurrentInvalidElementPath verifies that concurrent
// callers validate the correct element, not just that they avoid a data race.
func TestPublicSliceRuleConcurrentInvalidElementPath(t *testing.T) {
	data := []string{"ok", "x", "ok"}
	rule := skrub.DefSlice().
		Elements(skrub.DefString().Min(2)).
		Bind(&data, "data")

	const goroutines = 16
	const iterations = 20

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				err := skrub.Validate(&data, rule)
				fe, ok := err.(*core.FieldError)
				if !ok {
					t.Errorf("expected *FieldError, got %T: %v", err, err)
					return
				}
				if fe.Path != "data[1]" {
					t.Errorf("error path = %q, want %q", fe.Path, "data[1]")
					return
				}
			}
		}()
	}
	wg.Wait()
}

// TestPublicMatrixRuleConcurrentReuse covers recursive SliceRule nesting.
func TestPublicMatrixRuleConcurrentReuse(t *testing.T) {
	matrix := [][]int{{1, 2}, {3, 4}}
	rule := skrub.DefMatrix(2, skrub.DefInt().Min(1)).Bind(&matrix, "matrix")

	const goroutines = 16
	const iterations = 10

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				if err := skrub.Validate(&matrix, rule); err != nil {
					t.Errorf("unexpected validation error: %v", err)
					return
				}
			}
		}()
	}
	wg.Wait()
}
