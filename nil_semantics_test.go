// SPDX-License-Identifier: MIT

package skrub_test

import (
	"testing"

	skrub "github.com/Emin-ACIKGOZ/go-skrub"
)

func TestNilStructPointerBindFails(t *testing.T) {
	type payload struct {
		Name string `validate:"required"`
	}
	var p *payload

	err := skrub.DefStruct().UseTags().Bind(p).Validate(nil)
	if err == nil {
		t.Fatal("binding a nil struct pointer must not silently pass")
	}
}

func TestNilPointerRequiredFieldFails(t *testing.T) {
	type payload struct {
		Value *string `validate:"required"`
	}
	p := payload{}

	err := skrub.DefStruct().UseTags().Bind(&p).Validate(nil)
	if err == nil {
		t.Fatal("nil pointer field with required must fail")
	}
}

func TestNilPointerNonRequiredValidatorFails(t *testing.T) {
	type payload struct {
		Value *string `validate:"min=2"`
	}
	p := payload{}

	err := skrub.DefStruct().UseTags().Bind(&p).Validate(nil)
	if err == nil {
		t.Fatal("nil pointer field with an active validator must fail")
	}
}

func TestNilSlicePointerActiveValidatorFails(t *testing.T) {
	type payload struct {
		Value *[]string `validate:"min=1"`
	}
	p := payload{}

	if err := skrub.DefStruct().UseTags().Bind(&p).Validate(nil); err == nil {
		t.Fatal("nil pointer-to-slice with an active validator must fail")
	}
}

func TestNilSlicePointerOmitTagsSkip(t *testing.T) {
	type omitEmptyPayload struct {
		Value *[]string `validate:"omitempty,min=1"`
	}
	if err := skrub.DefStruct().UseTags().Bind(&omitEmptyPayload{}).Validate(nil); err != nil {
		t.Fatalf("omitempty should skip a nil pointer-to-slice: %v", err)
	}

	type omitNilPayload struct {
		Value *[]string `validate:"omitnil,min=1"`
	}
	if err := skrub.DefStruct().UseTags().Bind(&omitNilPayload{}).Validate(nil); err != nil {
		t.Fatalf("omitnil should skip a nil pointer-to-slice: %v", err)
	}
}

func TestNilPointerWithoutValidatorsSkips(t *testing.T) {
	type payload struct {
		Value *string
	}
	p := payload{}

	if err := skrub.DefStruct().UseTags().Bind(&p).Validate(nil); err != nil {
		t.Fatalf("nil pointer without validators should skip, got %v", err)
	}
}
