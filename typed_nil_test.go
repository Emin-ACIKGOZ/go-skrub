// SPDX-License-Identifier: MIT

package skrub_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	skrub "github.com/Emin-ACIKGOZ/go-skrub"
	"github.com/Emin-ACIKGOZ/go-skrub/chains"
	"github.com/Emin-ACIKGOZ/go-skrub/defs"
	"github.com/Emin-ACIKGOZ/go-skrub/middleware"
	"github.com/Emin-ACIKGOZ/go-skrub/pkg/core"
)

func TestTypedNilFieldTemplate(t *testing.T) {
	type payload struct {
		Name string
	}
	p := payload{Name: "x"}
	var tpl *defs.StringDef

	err := skrub.DefStruct().Field("Name", tpl).Bind(&p).Validate(nil)
	if err == nil {
		t.Fatal("typed-nil field template must fail")
	}
}

func TestTypedNilOrRuleInner(t *testing.T) {
	var inner *chains.OmitEmptyRule
	err := chains.NewOrRule([]core.Rule{inner}).Validate(nil)
	if err == nil {
		t.Fatal("typed-nil OrRule alternative must fail")
	}
}

func TestTypedNilOmitInner(t *testing.T) {
	var inner *chains.StringRule
	if err := chains.NewOmitEmptyRule(inner, "x").Validate(nil); err == nil {
		t.Fatal("typed-nil wrapped rule must fail")
	}
}

func TestNilSliceElementTemplate(t *testing.T) {
	type payload struct {
		Values []string
	}
	p := payload{Values: []string{"x"}}
	var tpl *defs.StringDef

	if err := skrub.DefSlice().Elements(tpl).Bind(&p.Values, "Values").Validate(nil); err == nil {
		t.Fatal("nil element template must fail")
	}

	if err := skrub.DefMatrix(1, nil).Bind(&[][]string{{"x"}}, "m").Validate(nil); err == nil {
		t.Fatal("DefMatrix(1, nil) must fail instead of panicking")
	}

	if err := skrub.Slice(&p.Values, "Values").Elements(nil).Validate(nil); err == nil {
		t.Fatal("nil SliceChain element template must fail")
	}
}

func TestTypedNilStructFieldRule(t *testing.T) {
	type payload struct {
		Name string
	}
	p := payload{Name: "x"}
	var rule *chains.StringRule

	chain := chains.NewStructChain(
		reflect.ValueOf(&p).Elem(),
		[]chains.StructFieldRule{{Name: "Name", Rule: rule}},
		nil,
	)
	if err := chain.Validate(core.NewContext(core.Config{})); err == nil {
		t.Fatal("typed-nil field rule must fail")
	}
}

func TestNilMiddlewareHookFallsBack(t *testing.T) {
	h := middleware.NewHooks()
	h.Compose(nil)

	handler := h.Validate(func(*http.Request) error {
		return errors.New("bad request")
	}, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("nil hook: want 400 fallback, got %d", rec.Code)
	}
}

func TestAliasFanOutBudget(t *testing.T) {
	for i := 0; i < 20; i++ {
		name := fmt.Sprintf("test_fanout_%d", i)
		expansion := fmt.Sprintf("test_fanout_%d|test_fanout_%d", i+1, i+1)
		skrub.RegisterAlias(name, expansion)
	}
	skrub.RegisterAlias("test_fanout_20", "required")

	type payload struct {
		Value string `validate:"test_fanout_0"`
	}
	p := payload{}

	done := make(chan error, 1)
	go func() {
		done <- skrub.DefStruct().UseTags().Bind(&p).Validate(nil)
	}()

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("exponentially expanding alias chain must fail")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("alias fan-out hung or exhausted memory")
	}
}
