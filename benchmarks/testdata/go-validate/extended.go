package stringcheck

import validate "github.com/Xwudao/go-validate"

func itemOK(v *item) bool {
	return validate.Validate(
		validate.Field("SKU", v.SKU, validate.Required(), validate.MinLen(3), validate.MaxLen(12)),
		validate.Field("Quantity", v.Quantity, validate.Min(1), validate.Max(100)),
	) == nil
}

func collectionOK(v *basket) bool {
	ok := true
	for i := range v.Items {
		ok = itemOK(&v.Items[i]) && ok
	}
	return ok
}

func depthOK(v *node) bool {
	ok := validate.Validate(validate.Field("Value", v.Value, validate.Required(), validate.MinLen(3))) == nil
	if v.Child != nil {
		ok = depthOK(v.Child) && ok
	}
	return ok
}

func optionalString(name, value string) validate.SpecField {
	return validate.String(name, value, validate.Conditional(value != "", validate.MinRunes(3)))
}

func optionalOK(v *profile) bool {
	return validate.Spec{
		optionalString("A", v.A), optionalString("B", v.B),
		optionalString("C", v.C), optionalString("D", v.D),
		optionalString("E", v.E), optionalString("F", v.F),
	}.Validate() == nil
}

func registrationOK(v *account) bool {
	return validate.Validate(
		validate.Field("Email", v.Email, validate.Required(), validate.Email()),
		validate.Field("Password", v.Password, validate.Required(), validate.MinLen(8)),
		validate.Field("Confirm", v.Confirm, validate.Required()),
		validate.Field("Nickname", v.Nickname, validate.When(v.Nickname != "", validate.MinLen(3))),
	) == nil
}

func checkoutOK(v *order) bool {
	ok := validate.Validate(
		validate.Field("Shipping.City", v.Shipping.City, validate.Required(), validate.MinLen(2)),
		validate.Field("Shipping.Zip", v.Shipping.Zip, validate.Required(), validate.Len(5)),
		validate.Field("Coupon", v.Coupon, validate.When(v.Coupon != "", validate.OneOf("SAVE10", "SAVE20"))),
	) == nil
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
