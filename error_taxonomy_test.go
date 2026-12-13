// SPDX-License-Identifier: MIT

package skrub_test

import (
	"errors"
	"testing"

	skrub "github.com/Emin-ACIKGOZ/go-skrub"
	"github.com/Emin-ACIKGOZ/go-skrub/chains"
	"github.com/Emin-ACIKGOZ/go-skrub/pkg/core"
)

type taxonomyRule struct{ err error }

func (r taxonomyRule) Validate(*core.Context) error { return r.err }

func TestErrorTaxonomyMisuseSentinel(t *testing.T) {
	err := skrub.Validate(nil)
	if !errors.Is(err, core.ErrMisuse) {
		t.Fatalf("nil rule: want ErrMisuse, got %v", err)
	}
}

func TestErrorTaxonomyFieldErrorCause(t *testing.T) {
	sentinel := errors.New("root cause")
	rule := taxonomyRule{err: &core.FieldError{
		Path:   "Field",
		Value:  "x",
		Reason: "failed",
		Cause:  sentinel,
	}}

	err := skrub.Validate(rule)
	if !errors.Is(err, sentinel) {
		t.Fatalf("FieldError cause not unwrappable: %v", err)
	}
	var fe *core.FieldError
	if !errors.As(err, &fe) || fe.Path != "Field" {
		t.Fatalf("FieldError not addressable with path: %v", err)
	}
}

func TestErrorTaxonomyValidationErrors(t *testing.T) {
	sentinel := errors.New("accumulated cause")
	rule := taxonomyRule{err: core.ValidationErrors{
		{Path: "A", Reason: "first", Cause: sentinel},
		{Path: "B", Reason: "second"},
	}}

	err := skrub.ValidateWithConfig(core.Config{AccumulateErrors: true}, rule)
	var ve core.ValidationErrors
	if !errors.As(err, &ve) || len(ve) != 2 {
		t.Fatalf("expected 2 ValidationErrors, got %T: %v", err, err)
	}
	if !errors.Is(err, sentinel) {
		t.Fatalf("errors.Is did not search accumulated causes: %v", err)
	}
	var fe *core.FieldError
	if !errors.As(err, &fe) || fe.Path != "A" {
		t.Fatalf("errors.As did not find the first FieldError: %v", err)
	}
}

func TestErrorTaxonomyConcurrencySentinel(t *testing.T) {
	value := "x"
	chain := chains.NewStringChain(&value, "value")
	if err := chain.Acquire(); err != nil {
		t.Fatalf("first acquire: %v", err)
	}
	defer chain.Release()

	if err := chain.Acquire(); !errors.Is(err, core.ErrConcurrencyViolation) {
		t.Fatalf("second acquire: want ErrConcurrencyViolation, got %v", err)
	}
}

func TestErrorTaxonomyRecursionError(t *testing.T) {
	ctx := core.NewContext(core.Config{MaxDepth: 1})
	if err := ctx.Push("a"); err != nil {
		t.Fatalf("first push: %v", err)
	}
	err := ctx.Push("b")
	var re *core.RecursionError
	if !errors.As(err, &re) {
		t.Fatalf("want RecursionError, got %T: %v", err, err)
	}
}
