package stringcheck

import (
	"reflect"

	"github.com/gookit/validate"
)

func structCheck(input reflect.Value) (func(), int) {
	v := validate.Struct(input.Addr().Interface())
	v.StopOnError = false
	v.SkipOnEmpty = false
	for i := range input.NumField() {
		name := input.Type().Field(i).Name
		v.AddRule(name, "minLength", 3)
		v.AddRule(name, "maxLength", 10)
	}
	count := len(v.ValidateE())
	return func() {
		v.ResetResult()
		v.Validate()
	}, count
}
