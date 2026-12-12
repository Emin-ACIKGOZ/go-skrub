// SPDX-License-Identifier: MIT

package skrub_test

import (
	"strings"
	"testing"

	skrub "github.com/Emin-ACIKGOZ/go-skrub"
	"github.com/Emin-ACIKGOZ/go-skrub/pkg/core"
)

func TestMapRequiredNilMap(t *testing.T) {
	type payload struct {
		Values map[string]string `validate:"required"`
	}

	nilMap := payload{}
	if err := skrub.DefStruct().UseTags().Bind(&nilMap).Validate(nil); err == nil {
		t.Fatal("nil map with required must fail")
	}

	empty := payload{Values: map[string]string{}}
	if err := skrub.DefStruct().UseTags().Bind(&empty).Validate(nil); err != nil {
		t.Fatalf("empty non-nil map should satisfy required: %v", err)
	}

	nonEmpty := payload{Values: map[string]string{"a": "b"}}
	if err := skrub.DefStruct().UseTags().Bind(&nonEmpty).Validate(nil); err != nil {
		t.Fatalf("non-empty map should pass: %v", err)
	}
}

func TestMapDiveWithoutKeys(t *testing.T) {
	type payload struct {
		Values map[string]string `validate:"dive,required"`
	}
	p := payload{Values: map[string]string{"a": "", "b": "ok"}}

	err := skrub.DefStruct().UseTags().Bind(&p).Validate(nil)
	if err == nil {
		t.Fatal("dive,required should validate map values")
	}
}

func TestMapOrGroupAfterDive(t *testing.T) {
	type payload struct {
		Values map[string]string `validate:"dive,required|email"`
	}
	bad := payload{Values: map[string]string{"a": "", "b": "not-an-email"}}
	if err := skrub.DefStruct().UseTags().Bind(&bad).Validate(nil); err == nil {
		t.Fatal("OR group after dive must validate each value")
	}

	good := payload{Values: map[string]string{"a": "a@b.co", "b": "ok@example.com"}}
	if err := skrub.DefStruct().UseTags().Bind(&good).Validate(nil); err != nil {
		t.Fatalf("valid OR values rejected: %v", err)
	}
}

func TestMapAccumulationAllValues(t *testing.T) {
	type payload struct {
		Values map[string]string `validate:"dive,required"`
	}
	p := payload{Values: map[string]string{"a": "", "b": "", "c": ""}}

	err := skrub.ValidateWithConfig(core.Config{AccumulateErrors: true},
		skrub.DefStruct().UseTags().Bind(&p))
	ve, ok := err.(core.ValidationErrors)
	if !ok {
		t.Fatalf("expected ValidationErrors, got %T: %v", err, err)
	}
	if len(ve) != 3 {
		t.Fatalf("expected exactly 3 map errors, got %d: %v", len(ve), ve)
	}
}

func TestMapIntKeyPathUsesValue(t *testing.T) {
	type payload struct {
		Values map[int]int `validate:"dive,keys,min=1,endkeys,min=1"`
	}
	p := payload{Values: map[int]int{0: 0}}

	err := skrub.DefStruct().UseTags().Bind(&p).Validate(nil)
	if err == nil {
		t.Fatal("expected validation error")
	}
	fe, ok := err.(*core.FieldError)
	if !ok {
		t.Fatalf("expected *FieldError, got %T", err)
	}
	if strings.Contains(fe.Path, "<int Value>") || !strings.Contains(fe.Path, "0") {
		t.Fatalf("map int key path = %q, want the rendered key", fe.Path)
	}
}

func TestMapShortCircuitOrderDeterministic(t *testing.T) {
	type payload struct {
		Values map[string]string `validate:"dive,required"`
	}
	p := payload{Values: map[string]string{"b": "", "a": ""}}

	for i := 0; i < 20; i++ {
		err := skrub.DefStruct().UseTags().Bind(&p).Validate(nil)
		fe, ok := err.(*core.FieldError)
		if !ok {
			t.Fatalf("expected *FieldError, got %T: %v", err, err)
		}
		if !strings.HasSuffix(fe.Path, ".a") {
			t.Fatalf("first map error = %q, want deterministic key a", fe.Path)
		}
	}
}

func TestSliceOrGroupAfterDive(t *testing.T) {
	type payload struct {
		Values []string `validate:"dive,required|email"`
	}
	bad := payload{Values: []string{"", "bad"}}
	if err := skrub.DefStruct().UseTags().Bind(&bad).Validate(nil); err == nil {
		t.Fatal("slice OR group after dive must validate each element")
	}

	good := payload{Values: []string{"a@b.co", "ok@example.com"}}
	if err := skrub.DefStruct().UseTags().Bind(&good).Validate(nil); err != nil {
		t.Fatalf("valid slice OR values rejected: %v", err)
	}
}

func TestSliceOrGroupBeforeDive(t *testing.T) {
	type payload struct {
		Values []string `validate:"min=5|max=1"`
	}

	mid := payload{Values: []string{"a", "b"}}
	if err := skrub.DefStruct().UseTags().Bind(&mid).Validate(nil); err == nil {
		t.Fatal("min=5|max=1 should reject a 2-element slice")
	}

	empty := payload{Values: []string{}}
	if err := skrub.DefStruct().UseTags().Bind(&empty).Validate(nil); err != nil {
		t.Fatalf("min=5|max=1 should accept an empty slice via max=1: %v", err)
	}

	long := payload{Values: []string{"a", "b", "c", "d", "e", "f"}}
	if err := skrub.DefStruct().UseTags().Bind(&long).Validate(nil); err != nil {
		t.Fatalf("min=5|max=1 should accept a 6-element slice via min=5: %v", err)
	}
}

func TestMapNilLengthConstraints(t *testing.T) {
	type minPayload struct {
		Values map[string]string `validate:"min=1"`
	}
	if err := skrub.DefStruct().UseTags().Bind(&minPayload{}).Validate(nil); err == nil {
		t.Fatal("min=1 on a nil map must fail")
	}

	type lenZeroPayload struct {
		Values map[string]string `validate:"len=0"`
	}
	if err := skrub.DefStruct().UseTags().Bind(&lenZeroPayload{}).Validate(nil); err != nil {
		t.Fatalf("len=0 on a nil map should pass: %v", err)
	}
}

func TestMapOmitEmptyNilVsEmpty(t *testing.T) {
	type payload struct {
		Values map[string]string `validate:"omitempty,min=2"`
	}

	nilMap := payload{}
	if err := skrub.DefStruct().UseTags().Bind(&nilMap).Validate(nil); err != nil {
		t.Fatalf("omitempty should skip nil map: %v", err)
	}

	// go-validator treats a non-nil empty map as present, so min=2 must run.
	empty := payload{Values: map[string]string{}}
	if err := skrub.DefStruct().UseTags().Bind(&empty).Validate(nil); err == nil {
		t.Fatal("omitempty must not skip a non-nil empty map")
	}

	ok := payload{Values: map[string]string{"a": "1", "b": "2"}}
	if err := skrub.DefStruct().UseTags().Bind(&ok).Validate(nil); err != nil {
		t.Fatalf("2-entry map should pass min=2: %v", err)
	}
}

func TestSliceOmitEmptyNilVsEmpty(t *testing.T) {
	type payload struct {
		Values []string `validate:"omitempty,min=2"`
	}

	nilSlice := payload{}
	if err := skrub.DefStruct().UseTags().Bind(&nilSlice).Validate(nil); err != nil {
		t.Fatalf("omitempty should skip nil slice: %v", err)
	}

	empty := payload{Values: []string{}}
	if err := skrub.DefStruct().UseTags().Bind(&empty).Validate(nil); err == nil {
		t.Fatal("omitempty must not skip a non-nil empty slice")
	}

	ok := payload{Values: []string{"a", "b"}}
	if err := skrub.DefStruct().UseTags().Bind(&ok).Validate(nil); err != nil {
		t.Fatalf("2-element slice should pass min=2: %v", err)
	}
}
