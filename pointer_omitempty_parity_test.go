// SPDX-License-Identifier: MIT

package skrub_test

import (
	"testing"

	"github.com/go-playground/validator/v10"

	skrub "github.com/Emin-ACIKGOZ/go-skrub"
)

// The types below pin the exact go-validator v10.30.1 tag semantics that the
// library claims for omitempty/omitzero/omitnil/isdefault.

type omitEmptyPtrString struct {
	V *string `validate:"omitempty,min=3"`
}
type omitZeroPtrString struct {
	V *string `validate:"omitzero,min=3"`
}
type omitNilPtrString struct {
	V *string `validate:"omitnil,min=3"`
}
type isDefaultPtrString struct {
	V *string `validate:"isdefault"`
}

type omitEmptyPtrPtrString struct {
	V **string `validate:"omitempty,min=3"`
}
type omitZeroPtrPtrString struct {
	V **string `validate:"omitzero,min=3"`
}

type omitEmptyPtrInt struct {
	V *int `validate:"omitempty,min=3"`
}
type omitZeroPtrInt struct {
	V *int `validate:"omitzero,min=3"`
}

type omitEmptyPtrSlice struct {
	V *[]string `validate:"omitempty,min=3"`
}
type omitZeroPtrSlice struct {
	V *[]string `validate:"omitzero,min=3"`
}
type omitNilPtrSlice struct {
	V *[]string `validate:"omitnil,min=3"`
}

type omitEmptyPtrMap struct {
	V *map[string]string `validate:"omitempty,min=3"`
}
type omitZeroPtrMap struct {
	V *map[string]string `validate:"omitzero,min=3"`
}
type omitNilPtrMap struct {
	V *map[string]string `validate:"omitnil,min=3"`
}

type omitEmptyString struct {
	V string `validate:"omitempty,min=3"`
}
type omitEmptySlice struct {
	V []string `validate:"omitempty,min=3"`
}
type omitZeroSlice struct {
	V []string `validate:"omitzero,min=3"`
}
type omitEmptyMap struct {
	V map[string]string `validate:"omitempty,min=3"`
}
type omitZeroMap struct {
	V map[string]string `validate:"omitzero,min=3"`
}

type omitEmptySliceHighMin struct {
	V []string `validate:"omitempty,min=10"`
}
type omitZeroSliceHighMin struct {
	V []string `validate:"omitzero,min=10"`
}
type omitEmptyPtrSliceHighMin struct {
	V *[]string `validate:"omitempty,min=10"`
}
type omitZeroPtrSliceHighMin struct {
	V *[]string `validate:"omitzero,min=10"`
}
type omitEmptyPtrStringHighMin struct {
	V *string `validate:"omitempty,min=10"`
}
type omitZeroPtrStringHighMin struct {
	V *string `validate:"omitzero,min=10"`
}

type isDefaultString struct {
	V string `validate:"isdefault"`
}
type isDefaultInt struct {
	V int `validate:"isdefault"`
}
type isDefaultSlice struct {
	V []string `validate:"isdefault"`
}
type isDefaultMap struct {
	V map[string]string `validate:"isdefault"`
}

func assertParity[T any](t *testing.T, name string, value T, wantPass bool) {
	t.Helper()

	gvErr := validator.New().Struct(value)
	sk := value
	skErr := skrub.Validate(skrub.DefStruct().UseTags().Bind(&sk))

	if (gvErr == nil) != wantPass {
		t.Errorf("%s: go-validator pass=%v (%v), want %v", name, gvErr == nil, gvErr, wantPass)
	}
	if (skErr == nil) != wantPass {
		t.Errorf("%s: go-skrub pass=%v (%v), want %v", name, skErr == nil, skErr, wantPass)
	}
}

func TestPointerOmitEmptyParity(t *testing.T) {
	zeroString, nonZeroString := "", "abcd"
	zeroInt, nonZeroInt := 0, 4
	emptySlice, nonEmptySlice := []string{}, []string{"a", "b", "c"}
	emptyMap := map[string]string{}
	nonEmptyMap := map[string]string{"a": "1", "b": "2", "c": "3"}
	var nilSlice []string
	var nilMap map[string]string

	t.Run("ptr string", func(t *testing.T) {
		assertParity(t, "nil", omitEmptyPtrString{}, true)
		assertParity(t, "zero", omitEmptyPtrString{V: &zeroString}, false)
		assertParity(t, "nonzero", omitEmptyPtrString{V: &nonZeroString}, true)
	})

	t.Run("ptr ptr string", func(t *testing.T) {
		zeroPtr, nonZeroPtr := &zeroString, &nonZeroString
		assertParity(t, "nil outer", omitEmptyPtrPtrString{}, true)
		assertParity(t, "outer to nil inner", omitEmptyPtrPtrString{V: new(*string)}, true)
		assertParity(t, "outer to zero", omitEmptyPtrPtrString{V: &zeroPtr}, false)
		assertParity(t, "outer to nonzero", omitEmptyPtrPtrString{V: &nonZeroPtr}, true)
	})

	t.Run("ptr int", func(t *testing.T) {
		assertParity(t, "nil", omitEmptyPtrInt{}, true)
		assertParity(t, "zero", omitEmptyPtrInt{V: &zeroInt}, false)
		assertParity(t, "nonzero", omitEmptyPtrInt{V: &nonZeroInt}, true)
	})

	t.Run("ptr slice", func(t *testing.T) {
		assertParity(t, "nil ptr", omitEmptyPtrSlice{}, true)
		assertParity(t, "ptr to nil slice", omitEmptyPtrSlice{V: &nilSlice}, true)
		assertParity(t, "ptr to empty slice", omitEmptyPtrSlice{V: &emptySlice}, false)
		assertParity(t, "ptr to nonempty slice", omitEmptyPtrSlice{V: &nonEmptySlice}, true)
	})

	t.Run("ptr map", func(t *testing.T) {
		assertParity(t, "nil ptr", omitEmptyPtrMap{}, true)
		assertParity(t, "ptr to nil map", omitEmptyPtrMap{V: &nilMap}, true)
		assertParity(t, "ptr to empty map", omitEmptyPtrMap{V: &emptyMap}, false)
		assertParity(t, "ptr to nonempty map", omitEmptyPtrMap{V: &nonEmptyMap}, true)
	})

	t.Run("plain values", func(t *testing.T) {
		assertParity(t, "empty string", omitEmptyString{}, true)
		assertParity(t, "nonempty string", omitEmptyString{V: "abcd"}, true)
		assertParity(t, "nil slice", omitEmptySlice{}, true)
		assertParity(t, "empty slice", omitEmptySlice{V: []string{}}, false)
		assertParity(t, "nonempty slice", omitEmptySlice{V: nonEmptySlice}, true)
		assertParity(t, "nil map", omitEmptyMap{}, true)
		assertParity(t, "empty map", omitEmptyMap{V: map[string]string{}}, false)
		assertParity(t, "nonempty map", omitEmptyMap{V: nonEmptyMap}, true)
	})
}

func TestPointerOmitZeroParity(t *testing.T) {
	zeroString := ""
	zeroInt := 0
	emptySlice, nonEmptySlice := []string{}, []string{"a", "b", "c"}
	emptyMap := map[string]string{}
	nonEmptyMap := map[string]string{"a": "1", "b": "2", "c": "3"}
	var nilSlice []string
	var nilMap map[string]string

	t.Run("ptr string", func(t *testing.T) {
		assertParity(t, "nil", omitZeroPtrString{}, true)
		assertParity(t, "zero", omitZeroPtrString{V: &zeroString}, true)
	})

	t.Run("ptr ptr string", func(t *testing.T) {
		zeroPtr := &zeroString
		assertParity(t, "nil outer", omitZeroPtrPtrString{}, true)
		assertParity(t, "outer to nil inner", omitZeroPtrPtrString{V: new(*string)}, true)
		assertParity(t, "outer to zero", omitZeroPtrPtrString{V: &zeroPtr}, true)
	})

	t.Run("ptr int", func(t *testing.T) {
		assertParity(t, "nil", omitZeroPtrInt{}, true)
		assertParity(t, "zero", omitZeroPtrInt{V: &zeroInt}, true)
	})

	t.Run("ptr slice", func(t *testing.T) {
		assertParity(t, "nil ptr", omitZeroPtrSlice{}, true)
		assertParity(t, "ptr to nil slice", omitZeroPtrSlice{V: &nilSlice}, true)
		assertParity(t, "ptr to empty slice", omitZeroPtrSlice{V: &emptySlice}, true)
		assertParity(t, "ptr to nonempty slice", omitZeroPtrSlice{V: &nonEmptySlice}, true)
	})

	t.Run("ptr map", func(t *testing.T) {
		assertParity(t, "nil ptr", omitZeroPtrMap{}, true)
		assertParity(t, "ptr to nil map", omitZeroPtrMap{V: &nilMap}, true)
		assertParity(t, "ptr to empty map", omitZeroPtrMap{V: &emptyMap}, true)
		assertParity(t, "ptr to nonempty map", omitZeroPtrMap{V: &nonEmptyMap}, true)
	})

	t.Run("plain collections", func(t *testing.T) {
		assertParity(t, "nil slice", omitZeroSlice{}, true)
		assertParity(t, "empty slice", omitZeroSlice{V: []string{}}, true)
		assertParity(t, "nonempty slice", omitZeroSlice{V: nonEmptySlice}, true)
		assertParity(t, "nil map", omitZeroMap{}, true)
		assertParity(t, "empty map", omitZeroMap{V: map[string]string{}}, true)
		assertParity(t, "nonempty map", omitZeroMap{V: nonEmptyMap}, true)
	})
}

func TestOmitNilParity(t *testing.T) {
	zeroString, nonZeroString := "", "abcd"
	emptySlice, nonEmptySlice := []string{}, []string{"a", "b", "c"}
	emptyMap := map[string]string{}
	nonEmptyMap := map[string]string{"a": "1", "b": "2", "c": "3"}
	var nilSlice []string
	var nilMap map[string]string

	assertParity(t, "ptr string nil", omitNilPtrString{}, true)
	assertParity(t, "ptr string zero", omitNilPtrString{V: &zeroString}, false)
	assertParity(t, "ptr string nonzero", omitNilPtrString{V: &nonZeroString}, true)

	assertParity(t, "ptr slice nil", omitNilPtrSlice{}, true)
	assertParity(t, "ptr to nil slice", omitNilPtrSlice{V: &nilSlice}, true)
	assertParity(t, "ptr to empty slice", omitNilPtrSlice{V: &emptySlice}, false)
	assertParity(t, "ptr to nonempty slice", omitNilPtrSlice{V: &nonEmptySlice}, true)

	assertParity(t, "ptr map nil", omitNilPtrMap{}, true)
	assertParity(t, "ptr to nil map", omitNilPtrMap{V: &nilMap}, true)
	assertParity(t, "ptr to empty map", omitNilPtrMap{V: &emptyMap}, false)
	assertParity(t, "ptr to nonempty map", omitNilPtrMap{V: &nonEmptyMap}, true)
}

func TestPointerIsDefaultParity(t *testing.T) {
	zeroString, nonZeroString := "", "abcd"

	assertParity(t, "ptr nil", isDefaultPtrString{}, true)
	assertParity(t, "ptr zero", isDefaultPtrString{V: &zeroString}, false)
	assertParity(t, "ptr nonzero", isDefaultPtrString{V: &nonZeroString}, false)

	assertParity(t, "string zero", isDefaultString{}, true)
	assertParity(t, "string nonzero", isDefaultString{V: "x"}, false)
	assertParity(t, "int zero", isDefaultInt{}, true)
	assertParity(t, "int nonzero", isDefaultInt{V: 5}, false)
	assertParity(t, "slice nil", isDefaultSlice{}, true)
	assertParity(t, "slice empty", isDefaultSlice{V: []string{}}, false)
	assertParity(t, "slice nonempty", isDefaultSlice{V: []string{"a"}}, false)
	assertParity(t, "map nil", isDefaultMap{}, true)
	assertParity(t, "map empty", isDefaultMap{V: map[string]string{}}, false)
	assertParity(t, "map nonempty", isDefaultMap{V: map[string]string{"a": "1"}}, false)
}

// TestOmitDoesNotSkipPresentValues uses a validator that the present value
// cannot satisfy, proving that omitempty/omitzero did not skip it.
func TestOmitDoesNotSkipPresentValues(t *testing.T) {
	nonEmptySlice := []string{"a", "b", "c"}
	nonZeroString := "abcd"

	assertParity(t, "omitempty nonempty slice", omitEmptySliceHighMin{V: nonEmptySlice}, false)
	assertParity(t, "omitzero nonempty slice", omitZeroSliceHighMin{V: nonEmptySlice}, false)
	assertParity(t, "omitempty ptr nonempty slice", omitEmptyPtrSliceHighMin{V: &nonEmptySlice}, false)
	assertParity(t, "omitzero ptr nonempty slice", omitZeroPtrSliceHighMin{V: &nonEmptySlice}, false)
	assertParity(t, "omitempty ptr nonzero string", omitEmptyPtrStringHighMin{V: &nonZeroString}, false)
	assertParity(t, "omitzero ptr nonzero string", omitZeroPtrStringHighMin{V: &nonZeroString}, false)
}

// TestPointerOmitEmptyVsOmitZero locks the exact distinction: omitempty treats
// a non-nil pointer as present even when it points at zero; omitzero treats it
// as zero.
func TestPointerOmitEmptyVsOmitZero(t *testing.T) {
	zeroString := ""
	emptySlice := []string{}

	if err := skrub.Validate(skrub.DefStruct().UseTags().Bind(&omitEmptyPtrString{V: &zeroString})); err == nil {
		t.Fatal("omitempty must validate a non-nil pointer to an empty string")
	}
	if err := skrub.Validate(skrub.DefStruct().UseTags().Bind(&omitZeroPtrString{V: &zeroString})); err != nil {
		t.Fatalf("omitzero must skip a pointer to an empty string: %v", err)
	}

	if err := skrub.Validate(skrub.DefStruct().UseTags().Bind(&omitEmptyPtrSlice{V: &emptySlice})); err == nil {
		t.Fatal("omitempty must validate a non-nil pointer to an empty slice")
	}
	if err := skrub.Validate(skrub.DefStruct().UseTags().Bind(&omitZeroPtrSlice{V: &emptySlice})); err != nil {
		t.Fatalf("omitzero must skip a non-nil empty slice: %v", err)
	}
}
