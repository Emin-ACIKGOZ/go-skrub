// SPDX-License-Identifier: MIT

package skrub_test

import (
	"testing"

	skrub "github.com/Emin-ACIKGOZ/go-skrub"
	"github.com/Emin-ACIKGOZ/go-skrub/pkg/core"
)

func TestResolveTagComparators(t *testing.T) {
	tests := []struct {
		name  string
		tag   string
		param string
		value int
		pass  bool
	}{
		{name: "ne pass", tag: "ne", param: "5", value: 0, pass: true},
		{name: "ne pass seven", tag: "ne", param: "5", value: 7, pass: true},
		{name: "ne fail", tag: "ne", param: "5", value: 5, pass: false},
		{name: "eq pass", tag: "eq", param: "5", value: 5, pass: true},
		{name: "eq fail", tag: "eq", param: "5", value: 4, pass: false},
		{name: "gt pass", tag: "gt", param: "3", value: 4, pass: true},
		{name: "gt fail", tag: "gt", param: "3", value: 3, pass: false},
		{name: "lt pass", tag: "lt", param: "10", value: 9, pass: true},
		{name: "lt fail", tag: "lt", param: "10", value: 10, pass: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tpl, err := skrub.ResolveTag(tt.tag, tt.param)
			if err != nil {
				t.Fatalf("ResolveTag(%q,%q): %v", tt.tag, tt.param, err)
			}
			v := tt.value
			got := tpl.Bind(&v, "v").Validate(nil) == nil
			if got != tt.pass {
				t.Errorf("%s=%s on %d: pass=%v, want %v", tt.tag, tt.param, tt.value, got, tt.pass)
			}
		})
	}
}

func TestResolveTagUnknown(t *testing.T) {
	if _, err := skrub.ResolveTag("test_definitely_unknown_tag", ""); err == nil {
		t.Fatal("expected an error for an unknown tag")
	}
}

func TestCustomTagInStructTag(t *testing.T) {
	skrub.RegisterTagValidator("test_custom_nonneg", func(_ string) (core.Template, error) {
		return skrub.DefInt().Min(0), nil
	})

	type payload struct {
		Value int `validate:"test_custom_nonneg"`
	}
	bad := payload{Value: -1}
	if err := skrub.DefStruct().UseTags().Bind(&bad).Validate(nil); err == nil {
		t.Fatal("custom struct tag should reject a negative value")
	}

	good := payload{Value: 1}
	if err := skrub.DefStruct().UseTags().Bind(&good).Validate(nil); err != nil {
		t.Fatalf("custom struct tag should accept a positive value: %v", err)
	}
}

func TestMixedCustomAndBuiltinTagFailsClosed(t *testing.T) {
	skrub.RegisterTagValidator("test_custom_nonneg", func(_ string) (core.Template, error) {
		return skrub.DefInt().Min(0), nil
	})

	type payload struct {
		Value int `validate:"required,test_custom_nonneg"`
	}
	p := payload{Value: 1}
	if _, err := skrub.DefStruct().UseTags().BindE(&p); err == nil {
		t.Fatal("mixing a custom tag with built-in tags must fail closed at construction")
	}
}

func TestInapplicableBuiltinTagFailsClosed(t *testing.T) {
	type intEmail struct {
		Value int `validate:"email"`
	}
	if _, err := skrub.DefStruct().UseTags().BindE(&intEmail{Value: 1}); err == nil {
		t.Fatal("email on an int field must fail at construction")
	}

	type intMinLen struct {
		Value int `validate:"min_len=1"`
	}
	if _, err := skrub.DefStruct().UseTags().BindE(&intMinLen{Value: 1}); err == nil {
		t.Fatal("min_len on an int field must fail at construction")
	}

	type stringGte struct {
		Value string `validate:"gte=2"`
	}
	if _, err := skrub.DefStruct().UseTags().BindE(&stringGte{Value: "ab"}); err != nil {
		t.Fatalf("string gte is a built-in and should be accepted: %v", err)
	}
}

func TestRegisterTagValidatorResolves(t *testing.T) {
	skrub.RegisterTagValidator("test_nonnegative", func(_ string) (core.Template, error) {
		return skrub.DefInt().Min(0), nil
	})

	tpl, err := skrub.ResolveTag("test_nonnegative", "")
	if err != nil {
		t.Fatalf("ResolveTag: %v", err)
	}
	negative := -1
	if tpl.Bind(&negative, "v").Validate(nil) == nil {
		t.Fatal("custom tag should reject a negative value")
	}
	positive := 1
	if err := tpl.Bind(&positive, "v").Validate(nil); err != nil {
		t.Fatalf("custom tag should accept a positive value: %v", err)
	}
}
