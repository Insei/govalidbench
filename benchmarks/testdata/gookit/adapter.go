package stringcheck

import "github.com/gookit/validate"

func init() {
	validate.Config(func(o *validate.GlobalOption) {
		o.ValidateTag = "gookit"
		o.FilterTag = "gookit"
	})
}

func structOK(obj any, configure func(*validate.Validation)) bool {
	v := validate.Struct(obj)
	v.StopOnError = false
	v.SkipOnEmpty = false
	configure(v)
	return v.Validate()
}

func complexOK(v *Input) bool {
	return structOK(&v.Complex, func(c *validate.Validation) {
		c.AddRule("Len", "stringLength", 10)
		c.AddRule("Min", "minLength", 1)
		c.AddRule("Max", "maxLength", 10)
		c.AddRule("MinMax", "minLength", 1)
		c.AddRule("MinMax", "maxLength", 10)
		c.AddRule("Email", "email")
		c.AddRule("Url", "fullURL")
		c.AddRule("Int", "min", 3)
		c.AddRule("Int", "max", 10)
		c.AddRule("Color", "enum", []string{"red", "green"})
		if v.Complex.Sub != nil {
			c.AddRule("Sub.Test", "minLength", 5)
			c.AddRule("Sub.Test", "maxLength", 10)
		}
		c.AddRule("Anonymous.A", "minLength", 5)
		c.AddRule("Anonymous.A", "maxLength", 10)
	})
}

func scenarios(v *Input, parallel bool, run register) {
	run("string", func() bool {
		return validate.MinLength(v.String, 3) && validate.MaxLength(v.String, 10)
	})
	run("slice", func() bool {
		valid := true
		for _, value := range v.Slice {
			valid = validate.MinLength(value, 2) && valid
			valid = validate.MaxLength(value, 10) && valid
		}
		return valid
	})
	run("single", func() bool {
		return structOK(&v.Single, func(c *validate.Validation) {
			c.AddRule("Field", "minLength", 3)
			c.AddRule("Field", "maxLength", 10)
		})
	})
	run("simple", func() bool {
		return structOK(&v.Simple, func(c *validate.Validation) {
			c.AddRule("String", "minLength", 5)
			c.AddRule("String", "maxLength", 10)
			c.AddRule("Int", "min", 5)
			c.AddRule("Int", "max", 10)
		})
	})
	run("complex", func() bool { return complexOK(v) })
	run("create", func() bool { return complexOK(v) })
	run("rules", func() bool {
		valid := true
		for min := 1; min <= 10; min++ {
			valid = validate.MinLength(v.Rules, min) && valid
		}
		return valid
	})
	if !parallel {
		run("flat", func() bool { return flatOK(v) })
	}
}
