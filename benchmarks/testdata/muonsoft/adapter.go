package stringcheck

import (
	"context"

	"github.com/muonsoft/validation"
	"github.com/muonsoft/validation/it"
	"github.com/muonsoft/validation/validator"
)

var validationContext = context.Background()

func valid(ctx context.Context, arguments ...validation.Argument) bool {
	return validator.Validate(ctx, arguments...) == nil
}

func complexOK(v *Complex) bool {
	nested := ""
	if v.Sub != nil {
		nested = v.Sub.Test
	}
	return valid(validationContext,
		validation.StringProperty("Len", v.Len, it.HasExactLength(10)),
		validation.StringProperty("Min", v.Min, it.IsNotBlank(), it.HasMinLength(1)),
		validation.StringProperty("Max", v.Max, it.HasMaxLength(10)),
		validation.StringProperty("MinMax", v.MinMax, it.HasMinLength(1), it.HasMaxLength(10)),
		validation.StringProperty("Email", v.Email, it.IsEmail()),
		validation.StringProperty("Url", v.Url, it.IsURL()),
		validation.NumberProperty("Int", v.Int, it.IsGreaterThanOrEqual(3), it.IsLessThanOrEqual(10)),
		validation.StringProperty("Color", v.Color, it.IsOneOf("red", "green")),
		validation.AtProperty("Sub", validation.StringProperty("test", nested,
			it.HasMinLength(5), it.HasMaxLength(10))).When(v.Sub != nil),
		validation.AtProperty("Anonymous", validation.StringProperty("A", v.Anonymous.A,
			it.HasMinLength(5), it.HasMaxLength(10))),
	)
}

func scenarios(v *Input, parallel bool, run register) {
	run("string", func() bool {
		return valid(validationContext, validation.StringProperty("String", v.String,
			it.HasMinLength(3), it.HasMaxLength(10)))
	})
	run("slice", func() bool {
		return valid(validationContext, validation.EachString(v.Slice, it.HasMinLength(2), it.HasMaxLength(10)))
	})
	run("single", func() bool {
		return valid(validationContext, validation.StringProperty("Field", v.Single.Field,
			it.HasMinLength(3), it.HasMaxLength(10)))
	})
	run("simple", func() bool {
		return valid(validationContext,
			validation.StringProperty("String", v.Simple.String, it.HasMinLength(5), it.HasMaxLength(10)),
			validation.NumberProperty("Int", v.Simple.Int, it.IsGreaterThanOrEqual(5), it.IsLessThanOrEqual(10)),
		)
	})
	run("complex", func() bool { return complexOK(&v.Complex) })
	run("create", func() bool { return complexOK(&v.Complex) })
	run("rules", func() bool {
		constraints := make([]validation.StringConstraint, 0, 10)
		for min := 1; min <= 10; min++ {
			constraints = append(constraints, it.HasMinLength(min))
		}
		return valid(validationContext, validation.StringProperty("Rules", v.Rules, constraints...))
	})
	if !parallel {
		run("flat", func() bool { return flatOK(v) })
	}
}
