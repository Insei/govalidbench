package stringcheck

import validate "github.com/Xwudao/go-validate"

var (
	stringRules  = []validate.Rule[string]{validate.MinLen(3), validate.MaxLen(10)}
	sliceRule    = validate.Each[string](validate.MinLen(2), validate.MaxLen(10))
	singleRules  = []validate.Rule[string]{validate.MinLen(3), validate.MaxLen(10)}
	complexRules = map[string][]validate.Rule[string]{
		"Len":    {validate.Len(10)},
		"Min":    {validate.MinLen(1)},
		"Max":    {validate.MaxLen(10)},
		"MinMax": {validate.MinLen(1), validate.MaxLen(10)},
		"Email":  {validate.Email()},
		"Url":    {validate.URL()},
		"Color":  {validate.OneOf("red", "green")},
	}
	nestedRule = validate.Optional(validate.Func(func(nested Nested) error {
		return validate.Validate(validate.Field("test", nested.Test, validate.MinLen(5), validate.MaxLen(10)))
	}))
	rulesRules = func() []validate.Rule[string] {
		rules := make([]validate.Rule[string], 0, 10)
		for min := 1; min <= 10; min++ {
			rules = append(rules, validate.MinLen(min))
		}
		return rules
	}()
)

func newComplexSpec(v Complex) validate.Spec {
	spec := validate.Spec{
		validate.String("Len", v.Len, validate.MinRunes(10), validate.MaxRunes(10)),
		validate.String("Min", v.Min, validate.NonEmpty()),
		validate.String("Max", v.Max, validate.MaxRunes(10)),
		validate.String("MinMax", v.MinMax, validate.MinRunes(1), validate.MaxRunes(10)),
		validate.String("Email", v.Email, validate.EmailFormat()),
		validate.String("Url", v.Url, validate.Custom(validate.URL())),
		validate.Int("Int", v.Int, validate.MinValue(3), validate.MaxValue(10)),
		validate.String("Color", v.Color, validate.Enum("red", "green")),
	}
	if v.Sub != nil {
		spec = append(spec, validate.String("Sub.Test", v.Sub.Test, validate.MinRunes(5), validate.MaxRunes(10)))
	}
	return append(spec, validate.String("Anonymous.A", v.Anonymous.A, validate.MinRunes(5), validate.MaxRunes(10)))
}

func scenarios(v *Input, parallel bool, run register) {
	run("string", func() bool {
		return validate.Validate(validate.Field("String", v.String, stringRules...)) == nil
	})
	run("slice", func() bool {
		return validate.Validate(validate.Field("Slice", v.Slice, sliceRule)) == nil
	})
	run("single", func() bool {
		return validate.Validate(validate.Field("Field", v.Single.Field, singleRules...)) == nil
	})
	run("simple", func() bool {
		return validate.Validate(
			validate.Field("String", v.Simple.String, validate.MinLen(5), validate.MaxLen(10)),
			validate.Field("Int", v.Simple.Int, validate.Min(5), validate.Max(10)),
		) == nil
	})
	run("complex", func() bool {
		return validate.Validate(
			validate.Field("Len", v.Complex.Len, complexRules["Len"]...),
			validate.Field("Min", v.Complex.Min, complexRules["Min"]...),
			validate.Field("Max", v.Complex.Max, complexRules["Max"]...),
			validate.Field("MinMax", v.Complex.MinMax, complexRules["MinMax"]...),
			validate.Field("Email", v.Complex.Email, complexRules["Email"]...),
			validate.Field("Url", v.Complex.Url, complexRules["Url"]...),
			validate.Field("Int", v.Complex.Int, validate.Min(3), validate.Max(10)),
			validate.Field("Color", v.Complex.Color, complexRules["Color"]...),
			validate.Field("Sub", v.Complex.Sub, nestedRule),
			validate.Field("Anonymous", v.Complex.Anonymous.A, validate.MinLen(5), validate.MaxLen(10)),
		) == nil
	})
	run("create", func() bool { return newComplexSpec(v.Complex).Validate() == nil })
	run("rules", func() bool {
		return validate.Validate(validate.Field("Rules", v.Rules, rulesRules...)) == nil
	})
	if !parallel {
		spec := newFlatSpec(v.Flat)
		run("flat", func() bool { return spec.Validate() == nil })
	}
}
