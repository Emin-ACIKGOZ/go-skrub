// SPDX-License-Identifier: MIT

package skrub_test

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	skrub "github.com/Emin-ACIKGOZ/go-skrub"
	"github.com/Emin-ACIKGOZ/go-skrub/chains"
	"github.com/Emin-ACIKGOZ/go-skrub/defs"
	"github.com/Emin-ACIKGOZ/go-skrub/pkg/core"
)

type staticRule struct{ err error }

func (r staticRule) Validate(*core.Context) error { return r.err }

func TestValidateMultiRuleBoundTargets(t *testing.T) {
	good := "ok"
	bad := ""
	goodRule := skrub.DefString().NotEmpty().Bind(&good, "good")
	badRule := skrub.DefString().NotEmpty().Bind(&bad, "bad")

	err := skrub.Validate(goodRule, badRule)
	fe, ok := err.(*core.FieldError)
	if !ok {
		t.Fatalf("expected *FieldError, got %T: %v", err, err)
	}
	if fe.Path != "bad" {
		t.Fatalf("error path = %q, want bad", fe.Path)
	}
}

func TestBindEConstructionMisuse(t *testing.T) {
	type payload struct {
		Value string `validate:"required"`
	}
	p := payload{Value: "x"}

	if _, err := skrub.DefStruct().UseTags().BindE(p); !errors.Is(err, core.ErrMisuse) {
		t.Fatalf("BindE(non-pointer): want ErrMisuse, got %v", err)
	}
	if err := skrub.Validate(skrub.DefStruct().UseTags().Bind(p)); !errors.Is(err, core.ErrMisuse) {
		t.Fatalf("Bind(non-pointer).Validate: want ErrMisuse, got %v", err)
	}
}

func TestTypedNilMisuseUsesErrMisuse(t *testing.T) {
	type payload struct {
		Name string
	}
	p := payload{Name: "x"}
	var template *defs.StringDef

	if err := skrub.DefStruct().Field("Name", template).Bind(&p).Validate(nil); !errors.Is(err, core.ErrMisuse) {
		t.Errorf("typed-nil Field template: want ErrMisuse, got %v", err)
	}

	var inner *chains.OmitEmptyRule
	if err := chains.NewOrRule([]core.Rule{inner}).Validate(nil); !errors.Is(err, core.ErrMisuse) {
		t.Errorf("typed-nil OrRule alternative: want ErrMisuse, got %v", err)
	}

	if err := skrub.DefSlice().Elements(template).Bind(&[]string{"x"}, "V").Validate(nil); !errors.Is(err, core.ErrMisuse) {
		t.Errorf("typed-nil slice element template: want ErrMisuse, got %v", err)
	}
}

func TestAliasBudgetExceeded(t *testing.T) {
	for i := 0; i < 20; i++ {
		skrub.RegisterAlias(
			fmt.Sprintf("test_budget_%d", i),
			fmt.Sprintf("test_budget_%d|test_budget_%d", i+1, i+1),
		)
	}
	skrub.RegisterAlias("test_budget_20", "required")

	type payload struct {
		Value string `validate:"test_budget_0"`
	}
	p := payload{}

	err := skrub.Validate(skrub.DefStruct().UseTags().Bind(&p))
	if err == nil || !strings.Contains(err.Error(), "budget exceeded") {
		t.Fatalf("want alias budget error, got %v", err)
	}
}

func TestCustomTagFactoryErrorPropagates(t *testing.T) {
	sentinel := errors.New("factory failure")
	skrub.RegisterTagValidator("test_failing_factory", func(_ string) (core.Template, error) {
		return nil, sentinel
	})

	type payload struct {
		Value string `validate:"test_failing_factory"`
	}
	p := payload{Value: "x"}

	if _, err := skrub.DefStruct().UseTags().BindE(&p); !errors.Is(err, sentinel) {
		t.Fatalf("factory error did not propagate: %v", err)
	}
}

func TestWrappedValidationErrorsFlatten(t *testing.T) {
	inner := core.ValidationErrors{
		core.NewFieldError("Nested", "v", "bad nested value"),
	}
	wrapped := fmt.Errorf("container: %w", inner)

	rule := staticRule{err: wrapped}
	err := skrub.ValidateWithConfig(core.Config{AccumulateErrors: true}, rule)

	ve, ok := err.(core.ValidationErrors)
	if !ok {
		t.Fatalf("expected ValidationErrors, got %T: %v", err, err)
	}
	if len(ve) != 1 {
		t.Fatalf("expected one flattened error, got %d: %v", len(ve), ve)
	}
	if ve[0].Path != "Nested" {
		t.Fatalf("flattened path = %q, want Nested", ve[0].Path)
	}
}

func TestNilFieldRuleHasFieldPath(t *testing.T) {
	type payload struct {
		Value string
	}
	p := payload{Value: "x"}
	var rule *chains.StringRule

	chain := chains.NewStructChain(
		reflect.ValueOf(&p).Elem(),
		[]chains.StructFieldRule{{Name: "Value", Rule: rule}},
		nil,
	)
	err := skrub.ValidateWithConfig(core.Config{AccumulateErrors: true}, chain)
	ve, ok := err.(core.ValidationErrors)
	if !ok || len(ve) != 1 {
		t.Fatalf("expected one accumulated error, got %T: %v", err, err)
	}
	if ve[0].Path != "Value" {
		t.Fatalf("nil field rule path = %q, want Value", ve[0].Path)
	}
}
