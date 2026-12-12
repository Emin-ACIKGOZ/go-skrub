// SPDX-License-Identifier: MIT

package defs

import "github.com/Emin-ACIKGOZ/go-skrub/chains"

// Equal enforces exact string equality.
func (d *StringDef) Equal(want string) *StringDef {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.modifiers = append(d.modifiers, func(c *chains.StringChain) {
		c.Equal(want)
	})
	return d
}

// NotEqual enforces string inequality.
func (d *StringDef) NotEqual(unwanted string) *StringDef {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.modifiers = append(d.modifiers, func(c *chains.StringChain) {
		c.NotEqual(unwanted)
	})
	return d
}

// Equal enforces exact integer equality.
func (d *IntDef) Equal(want int) *IntDef {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.modifiers = append(d.modifiers, func(c *chains.IntChain) {
		c.Equal(want)
	})
	return d
}

// NotEqual enforces integer inequality.
func (d *IntDef) NotEqual(unwanted int) *IntDef {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.modifiers = append(d.modifiers, func(c *chains.IntChain) {
		c.NotEqual(unwanted)
	})
	return d
}
