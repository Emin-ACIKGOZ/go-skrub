// SPDX-License-Identifier: MIT

package skrub_test

import (
	"testing"

	skrub "github.com/Emin-ACIKGOZ/go-skrub"
	"github.com/Emin-ACIKGOZ/go-skrub/pkg/core"
)

func errorPaths(ve core.ValidationErrors) []string {
	paths := make([]string, len(ve))
	for i, fe := range ve {
		paths[i] = fe.Path
	}
	return paths
}

// TestAccumulationExactlyTwoStructFields verifies F-04: no pathless aggregate
// duplicate and exactly one error per failing field.
func TestAccumulationExactlyTwoStructFields(t *testing.T) {
	type payload struct {
		Alpha string `validate:"required"`
		Beta  string `validate:"required"`
	}
	p := payload{}
	rule := skrub.DefStruct().UseTags().Bind(&p)

	err := skrub.ValidateWithConfig(core.Config{AccumulateErrors: true}, rule)
	ve, ok := err.(core.ValidationErrors)
	if !ok {
		t.Fatalf("expected ValidationErrors, got %T: %v", err, err)
	}
	if len(ve) != 2 {
		t.Fatalf("expected exactly 2 errors, got %d: %v", len(ve), ve)
	}
	want := map[string]bool{"Alpha": true, "Beta": true}
	for _, p := range errorPaths(ve) {
		if !want[p] {
			t.Errorf("unexpected error path %q (all: %v)", p, errorPaths(ve))
		}
		delete(want, p)
	}
	if len(want) != 0 {
		t.Errorf("missing error paths: %v (all: %v)", want, errorPaths(ve))
	}
}

// TestAccumulationAllSliceElements verifies F-04: every invalid element is
// represented, not just the first plus an aggregate.
func TestAccumulationAllSliceElements(t *testing.T) {
	type payload struct {
		Tags []string `validate:"dive,min=2"`
	}
	p := payload{Tags: []string{"a", "b", "c"}}
	rule := skrub.DefStruct().UseTags().Bind(&p)

	err := skrub.ValidateWithConfig(core.Config{AccumulateErrors: true}, rule)
	ve, ok := err.(core.ValidationErrors)
	if !ok {
		t.Fatalf("expected ValidationErrors, got %T: %v", err, err)
	}
	if len(ve) != 3 {
		t.Fatalf("expected exactly 3 errors, got %d: %v", len(ve), ve)
	}
	want := map[string]bool{"Tags[0]": true, "Tags[1]": true, "Tags[2]": true}
	for _, p := range errorPaths(ve) {
		if !want[p] {
			t.Errorf("unexpected error path %q (all: %v)", p, errorPaths(ve))
		}
		delete(want, p)
	}
	if len(want) != 0 {
		t.Errorf("missing error paths: %v (all: %v)", want, errorPaths(ve))
	}
}

// TestIsDefaultCarriesPath verifies F-34: isdefault errors identify the field.
func TestIsDefaultCarriesPath(t *testing.T) {
	type payload struct {
		Field string `validate:"isdefault"`
	}
	p := payload{Field: "not-default"}
	rule := skrub.DefStruct().UseTags().Bind(&p)

	err := rule.Validate(nil)
	if err == nil {
		t.Fatal("expected error")
	}
	fe, ok := err.(*core.FieldError)
	if !ok {
		t.Fatalf("expected *FieldError, got %T", err)
	}
	if fe.Path != "Field" {
		t.Errorf("isdefault path = %q, want %q", fe.Path, "Field")
	}
}

// TestPooledErrorsRemainStableAcrossReuse verifies F-02 end to end: a held
// ValidationErrors snapshot is not mutated by later pooled validations.
func TestPooledErrorsRemainStableAcrossReuse(t *testing.T) {
	type payload struct {
		First  string `validate:"required"`
		Second string `validate:"required"`
	}

	p := payload{}
	rule := skrub.DefStruct().UseTags().Bind(&p)

	err := skrub.ValidateWithConfig(core.Config{AccumulateErrors: true}, rule)
	if err == nil {
		t.Fatal("expected validation errors")
	}
	held, ok := err.(core.ValidationErrors)
	if !ok {
		t.Fatalf("expected ValidationErrors, got %T", err)
	}
	if len(held) != 2 {
		t.Fatalf("expected exactly 2 errors, got %d: %v", len(held), held)
	}
	before := held[0].Path

	for i := 0; i < 200; i++ {
		_ = skrub.ValidateWithConfig(core.Config{AccumulateErrors: true}, rule)
	}

	if held[0].Path != before {
		t.Fatalf("held error mutated after pool reuse: %q -> %q", before, held[0].Path)
	}
	if len(held) != 2 {
		t.Fatalf("held error length mutated after pool reuse: %d", len(held))
	}
}
