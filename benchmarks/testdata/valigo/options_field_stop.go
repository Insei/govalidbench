package stringcheck

import "github.com/insei/valigo"

func newValidator() *valigo.Validator {
	return valigo.New(valigo.WithErrorMode(valigo.StopFieldAfterFirstFailure))
}
