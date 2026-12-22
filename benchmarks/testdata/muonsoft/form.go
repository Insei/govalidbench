package stringcheck

import (
	"github.com/muonsoft/validation"
	"github.com/muonsoft/validation/it"
)

func isbn10(s string) bool {
	if len(s) != 10 {
		return false
	}
	sum := 0
	for i := 0; i < 9; i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
		sum += (i + 1) * int(s[i]-'0')
	}
	last := 0
	switch {
	case s[9] == 'X':
		last = 10
	case s[9] >= '0' && s[9] <= '9':
		last = int(s[9] - '0')
	default:
		return false
	}
	return (sum+10*last)%11 == 0
}

func flatOK(v *Input) bool {
	f := &v.Flat
	return valid(validationContext,
		validation.StringProperty("Id", f.Id, it.IsNotBlank(), it.IsUUID()),
		validation.StringProperty("Name", f.Name, it.IsNotBlank()),
		validation.StringProperty("Email", f.Email, it.IsNotBlank(), it.IsEmail()),
		validation.NumberProperty("Age", f.Age, it.IsGreaterThanOrEqual(18), it.IsLessThanOrEqual(100)),
		validation.StringProperty("Isbn", f.Isbn, it.IsNotBlank()),
		validation.StringProperty("Address", f.Address, it.IsNotBlank()),
		validation.StringProperty("City", f.City, it.IsNotBlank(),
			it.IsOneOf("New York", "Los Angeles", "Chicago", "Houston", "Phoenix")),
		validation.StringProperty("State", f.State, it.IsNotBlank()),
		validation.StringProperty("ZipCode", f.ZipCode, it.IsNotBlank()),
		validation.StringProperty("Country", f.Country, it.IsNotBlank()),
		validation.StringProperty("Website", f.Website, it.IsNotBlank(), it.IsURL()),
		validation.StringProperty("CreatedAt", f.CreatedAt, it.IsNotBlank()),
	) && isbn10(f.Isbn)
}
