// SPDX-License-Identifier: MIT

package skrub_test

import (
	"testing"

	skrub "github.com/Emin-ACIKGOZ/go-skrub"
)

type namedString string
type namedInt64 int64

func TestTypeMatrixSupportedShapes(t *testing.T) {
	type payload struct {
		I64  int64       `validate:"min=3"`
		U    uint        `validate:"min=3"`
		U8   uint8       `validate:"min=3"`
		NS   namedString `validate:"min=2"`
		NI   namedInt64  `validate:"min=3"`
		PS   *string     `validate:"min=2"`
		PP   **int       `validate:"min=1"`
		Tags *[]string   `validate:"min=1,dive,min=2"`
	}

	s := "alpha"
	i := 5
	p := &i
	tags := []string{"ab", "cd"}
	v := payload{
		I64:  5,
		U:    5,
		U8:   5,
		NS:   "ab",
		NI:   5,
		PS:   &s,
		PP:   &p,
		Tags: &tags,
	}

	rule := skrub.DefStruct().UseTags().Bind(&v)
	if err := rule.Validate(nil); err != nil {
		t.Fatalf("valid matrix shapes rejected: %v", err)
	}
}

func TestTypeMatrixRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name string
		run  func() error
	}{
		{
			name: "int64",
			run: func() error {
				type p struct {
					V int64 `validate:"min=3"`
				}
				v := p{V: 1}
				return skrub.DefStruct().UseTags().Bind(&v).Validate(nil)
			},
		},
		{
			name: "uint",
			run: func() error {
				type p struct {
					V uint `validate:"min=3"`
				}
				v := p{V: 1}
				return skrub.DefStruct().UseTags().Bind(&v).Validate(nil)
			},
		},
		{
			name: "named string",
			run: func() error {
				type p struct {
					V namedString `validate:"min=3"`
				}
				v := p{V: "a"}
				return skrub.DefStruct().UseTags().Bind(&v).Validate(nil)
			},
		},
		{
			name: "double pointer",
			run: func() error {
				type p struct {
					V **int `validate:"min=3"`
				}
				n := 1
				ptr := &n
				v := p{V: &ptr}
				return skrub.DefStruct().UseTags().Bind(&v).Validate(nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.run(); err == nil {
				t.Errorf("%s: expected validation error", tt.name)
			}
		})
	}
}

func TestTypeMatrixRejectsArrayAtConstruction(t *testing.T) {
	type p struct {
		V [2]string `validate:"min=1"`
	}
	v := p{}
	if err := skrub.DefStruct().UseTags().Bind(&v).Validate(nil); err == nil {
		t.Fatal("array field should be rejected at construction")
	}
}
