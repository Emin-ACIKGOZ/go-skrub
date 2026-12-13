// SPDX-License-Identifier: MIT

package chains

import "github.com/Emin-ACIKGOZ/go-skrub/pkg/core"

// Equal validates that the string equals want.
func (c *StringChain) Equal(want string) *StringChain {
	c.validators = append(c.validators, func(v string) error {
		if v != want {
			return core.NewFieldError("", v, core.ReasonEqual)
		}
		return nil
	})
	return c
}

// NotEqual validates that the string does not equal unwanted.
func (c *StringChain) NotEqual(unwanted string) *StringChain {
	c.validators = append(c.validators, func(v string) error {
		if v == unwanted {
			return core.NewFieldError("", v, core.ReasonNotEqual)
		}
		return nil
	})
	return c
}

// Equal validates that the integer equals want.
func (c *IntChain) Equal(want int) *IntChain {
	c.validators = append(c.validators, func(v int) error {
		if v != want {
			return core.NewFieldError("", v, core.ReasonEqual)
		}
		return nil
	})
	return c
}

// NotEqual validates that the integer does not equal unwanted.
func (c *IntChain) NotEqual(unwanted int) *IntChain {
	c.validators = append(c.validators, func(v int) error {
		if v == unwanted {
			return core.NewFieldError("", v, core.ReasonNotEqual)
		}
		return nil
	})
	return c
}
