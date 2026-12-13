// SPDX-License-Identifier: MIT

package skrub_test

import (
	"testing"

	skrub "github.com/Emin-ACIKGOZ/go-skrub"
)

// TestSetRulesOverrideCopiesMap verifies that the definition owns a snapshot of
// the caller's override map rather than aliasing it.
func TestSetRulesOverrideCopiesMap(t *testing.T) {
	type payload struct {
		Value string
	}

	overrides := map[string]string{"Value": "required"}
	def := skrub.DefStruct().SetRulesOverride(overrides).UseTags()

	// Mutating the caller's map must not change the definition.
	overrides["Value"] = "max=100"

	p := payload{}
	err := skrub.Validate(def.Bind(&p))
	if err == nil {
		t.Fatal("definition aliased the caller's override map; required was replaced by max=100")
	}
}
