// SPDX-License-Identifier: MIT

package skrub_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	skrub "github.com/Emin-ACIKGOZ/go-skrub"
	"github.com/Emin-ACIKGOZ/go-skrub/chains"
	"github.com/Emin-ACIKGOZ/go-skrub/middleware"
	"github.com/Emin-ACIKGOZ/go-skrub/pkg/core"
)

func mustNotPanic(t *testing.T, name string, fn func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("%s panicked: %v", name, r)
		}
	}()
	fn()
}

func TestZeroPanicNilRule(t *testing.T) {
	mustNotPanic(t, "nil rule", func() {
		err := skrub.Validate(nil, nil)
		if err == nil || !errors.Is(err, core.ErrMisuse) {
			t.Errorf("nil rule: want ErrMisuse, got %v", err)
		}
	})

	var typedNil *chains.StringRule
	mustNotPanic(t, "typed nil rule", func() {
		err := skrub.Validate(nil, typedNil)
		if err == nil || !errors.Is(err, core.ErrMisuse) {
			t.Errorf("typed nil rule: want ErrMisuse, got %v", err)
		}
	})
}

func TestZeroPanicNilTargets(t *testing.T) {
	mustNotPanic(t, "nil string target", func() {
		err := skrub.String(nil, "s").Min(1).Validate(nil)
		if err == nil {
			t.Error("nil string target: want error")
		}
	})

	mustNotPanic(t, "nil int target", func() {
		err := chains.NewIntChain(nil, "i").Min(1).Validate(nil)
		if err == nil {
			t.Error("nil int target: want error")
		}
	})

	mustNotPanic(t, "nil slice target", func() {
		err := skrub.Slice(nil, "v").MinLen(1).Validate(nil)
		if err == nil {
			t.Error("nil slice target: want error")
		}
	})

	mustNotPanic(t, "nil map target", func() {
		err := chains.NewMapRule(nil, nil, nil, "m").Validate(nil)
		if err == nil {
			t.Error("nil map target: want error")
		}
	})
}

func TestZeroPanicInvalidRegex(t *testing.T) {
	s := "value"
	mustNotPanic(t, "invalid string pattern", func() {
		if err := skrub.DefString().Pattern("[").Bind(&s, "s").Validate(nil); err == nil {
			t.Error("invalid pattern: want validation error")
		}
	})

	i := 1
	mustNotPanic(t, "invalid int pattern", func() {
		if err := skrub.DefInt().MatchString("[").Bind(&i, "i").Validate(nil); err == nil {
			t.Error("invalid int pattern: want validation error")
		}
	})
}

func TestZeroPanicStructMisuse(t *testing.T) {
	type sample struct {
		Name string `validate:"required"`
	}

	mustNotPanic(t, "non-pointer struct bind", func() {
		if err := skrub.DefStruct().UseTags().Bind(sample{}).Validate(nil); err == nil {
			t.Error("non-pointer bind: want error")
		}
	})

	mustNotPanic(t, "nil callback", func() {
		s := sample{Name: "ok"}
		if err := skrub.DefStruct().ValidateWith(nil).Bind(&s).Validate(nil); err != nil {
			t.Errorf("nil callback should be ignored, got %v", err)
		}
	})

	mustNotPanic(t, "nil field template", func() {
		s := sample{Name: "ok"}
		if err := skrub.DefStruct().Field("Name", nil).Bind(&s).Validate(nil); err == nil {
			t.Error("nil field template: want error")
		}
	})
}

func TestZeroPanicUnexportedFieldValue(t *testing.T) {
	type sample struct {
		hidden string
		Name   string
	}
	s := sample{hidden: "x", Name: "ok"}

	var gotErr error
	rule := skrub.DefStruct().ValidateWith(func(sl core.StructLevel) error {
		_, gotErr = sl.FieldValue("hidden")
		return nil
	}).Bind(&s)

	mustNotPanic(t, "unexported FieldValue", func() {
		_ = rule.Validate(nil)
	})
	if gotErr == nil {
		t.Error("unexported FieldValue: want error")
	}
}

func TestZeroPanicPointerMapField(t *testing.T) {
	type sample struct {
		M *map[string]string `validate:"min=1"`
	}

	m := map[string]string{"a": "b"}
	s := sample{M: &m}
	mustNotPanic(t, "pointer-to-map field", func() {
		if err := skrub.DefStruct().UseTags().Bind(&s).Validate(nil); err != nil {
			t.Errorf("pointer-to-map: unexpected error %v", err)
		}
	})

	var nilMap *map[string]string
	s2 := sample{M: nilMap}
	mustNotPanic(t, "nil pointer-to-map field", func() {
		_ = skrub.DefStruct().UseTags().Bind(&s2).Validate(nil)
	})
}

func TestZeroPanicMultiLevelPointerTerminates(t *testing.T) {
	type sample struct {
		P **int `validate:"min=1"`
	}

	v := 5
	p := &v
	s := sample{P: &p}
	rule := skrub.DefStruct().UseTags().Bind(&s)

	done := make(chan error, 1)
	go func() { done <- rule.Validate(nil) }()

	select {
	case err := <-done:
		// WU-02 only guarantees termination. Supporting **int as a value is
		// WU-05 scope; either a valid result or a deterministic ErrMisuse is
		// acceptable here, but a hang or panic is not.
		if err != nil && !errors.Is(err, core.ErrMisuse) {
			t.Errorf("multi-level pointer: unexpected error %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("multi-level pointer validation hung")
	}
}

func TestZeroPanicEmptyOrRule(t *testing.T) {
	mustNotPanic(t, "empty OrRule", func() {
		if err := chains.NewOrRule(nil).Validate(nil); err == nil {
			t.Error("empty OrRule: want error")
		}
	})
}

func TestZeroPanicMiddlewareMisconfiguration(t *testing.T) {
	h := middleware.NewHooks()
	handler := h.Validate(nil, nil)

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)

	mustNotPanic(t, "middleware nil validator/next", func() {
		handler.ServeHTTP(rec, req)
	})
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("middleware misconfiguration: want 500, got %d", rec.Code)
	}
}

func TestZeroPanicRegistryMisuse(t *testing.T) {
	skrub.RegisterTagValidator("test_nil_factory", nil)
	mustNotPanic(t, "nil tag factory", func() {
		if _, err := skrub.ResolveTag("test_nil_factory", ""); err == nil {
			t.Error("nil tag factory: want error")
		}
	})

	var nilPtr *int
	mustNotPanic(t, "typed nil GetChain target", func() {
		if _, err := skrub.GetChain(nilPtr, "x"); err == nil || !errors.Is(err, core.ErrMisuse) {
			t.Errorf("typed nil GetChain: want ErrMisuse, got %v", err)
		}
	})
}

func TestZeroPanicAliasCycles(t *testing.T) {
	skrub.RegisterAlias("test_self_cycle", "test_self_cycle")
	skrub.RegisterAlias("test_cycle_a", "test_cycle_b")
	skrub.RegisterAlias("test_cycle_b", "test_cycle_a")

	type sample struct {
		Name string `validate:"test_self_cycle"`
	}
	s := sample{Name: "x"}

	mustNotPanic(t, "self-referential alias", func() {
		err := skrub.DefStruct().UseTags().Bind(&s).Validate(nil)
		if err == nil || !strings.Contains(err.Error(), "cycle") {
			t.Errorf("self alias: want cycle error, got %v", err)
		}
	})

	type sample2 struct {
		Name string `validate:"test_cycle_a"`
	}
	s2 := sample2{Name: "x"}
	mustNotPanic(t, "two-node alias cycle", func() {
		err := skrub.DefStruct().UseTags().Bind(&s2).Validate(nil)
		if err == nil || !strings.Contains(err.Error(), "cycle") {
			t.Errorf("two-node alias: want cycle error, got %v", err)
		}
	})
}
