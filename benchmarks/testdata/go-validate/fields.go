package stringcheck

import (
	"errors"
	"reflect"

	validate "github.com/Xwudao/go-validate"
)

func structCheck(input reflect.Value) (func(), int) {
	spec := make(validate.Spec, input.NumField())
	for i := range input.NumField() {
		spec[i] = validate.String(input.Type().Field(i).Name, input.Field(i).String(),
			validate.MinRunes(3), validate.MaxRunes(10))
	}
	count := 0
	err := spec.Validate()
	if err != nil {
		var fieldErrors validate.Errors
		if !errors.As(err, &fieldErrors) {
			panic(err)
		}
		count = len(fieldErrors)
	}
	return func() { spec.Validate() }, count
}
