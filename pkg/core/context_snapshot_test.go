// SPDX-License-Identifier: MIT

package core_test

import (
	"testing"

	"github.com/Emin-ACIKGOZ/go-skrub/pkg/core"
)

func TestContextErrorsIsSnapshot(t *testing.T) {
	ctx := core.NewContext(core.Config{})
	ctx.RecordError(core.NewFieldError("original", "v1", "first"))
	held := ctx.Errors()

	ctx.Reset()
	ctx.RecordError(core.NewFieldError("replacement", "v2", "second"))

	if len(held) != 1 {
		t.Fatalf("held errors length = %d, want 1", len(held))
	}
	if held[0].Path != "original" || held[0].Reason != "first" {
		t.Fatalf("held error mutated: %+v", held[0])
	}
}

func TestContextResetClearsErrors(t *testing.T) {
	ctx := core.NewContext(core.Config{})
	ctx.RecordError(core.NewFieldError("a", "v", "reason"))
	if !ctx.HasErrors() {
		t.Fatal("expected recorded error")
	}

	ctx.Reset()
	if ctx.HasErrors() {
		t.Fatal("Reset left errors in the context")
	}
	if got := ctx.Errors(); got != nil {
		t.Fatalf("Errors after Reset = %v, want nil", got)
	}
}
