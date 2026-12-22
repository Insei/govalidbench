package stringcheck

import "github.com/gookit/validate"

var profileFields = []string{"A", "B", "C", "D", "E", "F"}
var validCoupons = []string{"SAVE10", "SAVE20"}

func itemOK(v *item) bool {
	return structOK(v, func(c *validate.Validation) {
		c.AddRule("SKU", "minLength", 3)
		c.AddRule("SKU", "maxLength", 12)
		c.AddRule("Quantity", "min", 1)
		c.AddRule("Quantity", "max", 100)
	})
}

func collectionOK(v *basket) bool {
	valid := true
	for i := range v.Items {
		valid = itemOK(&v.Items[i]) && valid
	}
	return valid
}

func depthOK(v *node) bool {
	valid := validate.MinLength(v.Value, 3)
	if v.Child != nil {
		valid = depthOK(v.Child) && valid
	}
	return valid
}

func optionalOK(v *profile) bool {
	return structOK(v, func(c *validate.Validation) {
		for _, name := range profileFields {
			c.AddRule(name, "minLength", 3).SetSkipEmpty(true)
		}
	})
}

func registrationOK(v *account) bool {
	return structOK(v, func(c *validate.Validation) {
		c.AddRule("Email", "required")
		c.AddRule("Email", "email")
		c.AddRule("Password", "required")
		c.AddRule("Password", "minLength", 8)
		c.AddRule("Confirm", "required")
		c.AddRule("Nickname", "minLength", 3).SetSkipEmpty(true)
	})
}

func checkoutOK(v *order) bool {
	valid := structOK(v, func(c *validate.Validation) {
		c.AddRule("Shipping.City", "required")
		c.AddRule("Shipping.City", "minLength", 2)
		c.AddRule("Shipping.Zip", "required")
		c.AddRule("Shipping.Zip", "stringLength", 5)
		c.AddRule("Coupon", "enum", validCoupons).SetSkipEmpty(true)
	})
	for i := range v.Items {
		valid = itemOK(&v.Items[i]) && valid
	}
	return valid
}

func extendedChecks(_ int) checks {
	return checks{
		row:        itemOK,
		collection: collectionOK,
		depth:      depthOK,
		optional:   optionalOK,
		register:   registrationOK,
		checkout:   checkoutOK,
	}
}
