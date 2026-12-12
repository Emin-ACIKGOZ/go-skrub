// SPDX-License-Identifier: MIT

package skrub_test

import (
	"strings"
	"testing"

	skrub "github.com/Emin-ACIKGOZ/go-skrub"
)

func TestTagComparatorsInt(t *testing.T) {
	tests := []struct {
		name  string
		tag   string
		value int
		pass  bool
	}{
		{name: "gt pass", tag: "gt=3", value: 4, pass: true},
		{name: "gt fail equal", tag: "gt=3", value: 3, pass: false},
		{name: "lt pass", tag: "lt=10", value: 9, pass: true},
		{name: "lt fail equal", tag: "lt=10", value: 10, pass: false},
		{name: "eq pass", tag: "eq=5", value: 5, pass: true},
		{name: "eq fail", tag: "eq=5", value: 6, pass: false},
		{name: "ne pass", tag: "ne=5", value: 0, pass: true},
		{name: "ne fail", tag: "ne=5", value: 5, pass: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			type payload struct {
				V int `validate:"placeholder"`
			}
			// Struct tags cannot be built dynamically; use an override instead.
			v := payload{V: tt.value}
			rule, err := skrub.DefStruct().
				SetRulesOverride(map[string]string{"V": tt.tag}).
				UseTags().
				BindE(&v)
			if err != nil {
				t.Fatalf("BindE: %v", err)
			}
			got := rule.Validate(nil) == nil
			if got != tt.pass {
				t.Errorf("%s: pass=%v, want %v", tt.tag, got, tt.pass)
			}
		})
	}
}

func TestTagComparatorsString(t *testing.T) {
	tests := []struct {
		name  string
		tag   string
		value string
		pass  bool
	}{
		{name: "gt length pass", tag: "gt=3", value: "abcd", pass: true},
		{name: "gt length fail", tag: "gt=3", value: "abc", pass: false},
		{name: "lt length pass", tag: "lt=3", value: "ab", pass: true},
		{name: "lt length fail", tag: "lt=3", value: "abc", pass: false},
		{name: "eq value pass", tag: "eq=abc", value: "abc", pass: true},
		{name: "eq value fail", tag: "eq=abc", value: "abd", pass: false},
		{name: "ne value pass", tag: "ne=abc", value: "abd", pass: true},
		{name: "ne value fail", tag: "ne=abc", value: "abc", pass: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			type payload struct {
				V string `validate:"placeholder"`
			}
			v := payload{V: tt.value}
			rule, err := skrub.DefStruct().
				SetRulesOverride(map[string]string{"V": tt.tag}).
				UseTags().
				BindE(&v)
			if err != nil {
				t.Fatalf("BindE: %v", err)
			}
			got := rule.Validate(nil) == nil
			if got != tt.pass {
				t.Errorf("%s: pass=%v, want %v", tt.tag, got, tt.pass)
			}
		})
	}
}

func TestBindEReportsConstructionErrors(t *testing.T) {
	tests := []struct {
		name   string
		tag    string
		substr string
	}{
		{name: "unknown tag", tag: "does_not_exist", substr: "unknown validation tag"},
		{name: "unclosed keys", tag: "dive,keys,min=1", substr: "endkeys"},
		{name: "structural tag", tag: "structonly", substr: "not supported"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			type payload struct {
				V string `validate:"placeholder"`
			}
			v := payload{}
			rule, err := skrub.DefStruct().
				SetRulesOverride(map[string]string{"V": tt.tag}).
				UseTags().
				BindE(&v)
			if err == nil {
				t.Fatalf("BindE succeeded for %q; want error", tt.tag)
			}
			if rule != nil {
				t.Errorf("BindE returned a rule alongside error: %#v", rule)
			}
			if !strings.Contains(err.Error(), tt.substr) {
				t.Errorf("error %q does not contain %q", err, tt.substr)
			}
		})
	}
}
