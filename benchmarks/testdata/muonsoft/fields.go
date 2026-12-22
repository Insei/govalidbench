package stringcheck

import (
	"errors"
	"reflect"

	"github.com/muonsoft/validation"
	"github.com/muonsoft/validation/it"
	"github.com/muonsoft/validation/validator"
)

func structCheck(input reflect.Value) (func(), int) {
	arguments := make([]validation.Argument, input.NumField())
	for i := range input.NumField() {
		arguments[i] = validation.StringProperty(input.Type().Field(i).Name, input.Field(i).String(),
			it.HasMinLength(3), it.HasMaxLength(10))
	}
	count := 0
	err := validator.Validate(validationContext, arguments...)
	if err != nil {
		var violations *validation.ViolationList
		if !errors.As(err, &violations) {
			panic(err)
		}
		count = violations.Len()
	}
	return func() { validator.Validate(validationContext, arguments...) }, count
}
