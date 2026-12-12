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
		{name: "ne fail", tag: "ne", param: "5", value: 5, pass: false},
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
