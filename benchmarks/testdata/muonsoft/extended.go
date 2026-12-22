package stringcheck

import (
	"github.com/muonsoft/validation"
	"github.com/muonsoft/validation/it"
)

func itemOK(v *item) bool {
	return valid(validationContext,
		validation.StringProperty("SKU", v.SKU, it.IsNotBlank(), it.HasMinLength(3), it.HasMaxLength(12)),
		validation.NumberProperty("Quantity", v.Quantity, it.IsGreaterThanOrEqual(1), it.IsLessThanOrEqual(100)),
	)
}

func collectionOK(v *basket) bool {
	ok := true
	for i := range v.Items {
		ok = itemOK(&v.Items[i]) && ok
	}
	return ok
}

func depthOK(v *node) bool {
	ok := valid(validationContext, validation.StringProperty("Value", v.Value, it.IsNotBlank(), it.HasMinLength(3)))
	if v.Child != nil {
		ok = depthOK(v.Child) && ok
	}
	return ok
}

func optionalProperty(name, value string) validation.Argument {
	return validation.StringProperty(name, value, it.HasMinLength(3)).When(value != "")
}

func optionalOK(v *profile) bool {
	return valid(validationContext,
		optionalProperty("A", v.A), optionalProperty("B", v.B),
		optionalProperty("C", v.C), optionalProperty("D", v.D),
		optionalProperty("E", v.E), optionalProperty("F", v.F),
	)
}

func registrationOK(v *account) bool {
	return valid(validationContext,
		validation.StringProperty("Email", v.Email, it.IsNotBlank(), it.IsEmail()),
		validation.StringProperty("Password", v.Password, it.IsNotBlank(), it.HasMinLength(8)),
		validation.StringProperty("Confirm", v.Confirm, it.IsNotBlank()),
		optionalProperty("Nickname", v.Nickname),
	)
}

func checkoutOK(v *order) bool {
	ok := valid(validationContext,
		validation.StringProperty("Shipping.City", v.Shipping.City, it.IsNotBlank(), it.HasMinLength(2)),
		validation.StringProperty("Shipping.Zip", v.Shipping.Zip, it.IsNotBlank(), it.HasExactLength(5)),
		validation.StringProperty("Coupon", v.Coupon, it.IsOneOf("SAVE10", "SAVE20")).When(v.Coupon != ""),
	)
	for i := range v.Items {
		ok = itemOK(&v.Items[i]) && ok
	}
	return ok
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
